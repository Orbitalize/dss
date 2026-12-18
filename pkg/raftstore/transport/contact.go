package transport

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sync"
	"time"

	dsserr "github.com/interuss/dss/pkg/errors"
	proposalpb "github.com/interuss/dss/pkg/pb/raftpb"
	"github.com/interuss/stacktrace"
	"go.etcd.io/etcd/server/v3/etcdserver/api/rafthttp"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
)

// contactPath is the path at which a node probes other nodes of the group on request, before a node is added.
var contactPath = path.Join(rafthttp.RaftPrefix, "contact")

// probeTimeout bounds each probe of a contact request.
const probeTimeout = 5 * time.Second

// maxContactRequestBytes bounds the size of a contact request.
const maxContactRequestBytes = 1 << 20

// serveContact probes the targets of the request, and reports the ones that could not be probed.
func (e *peerEndpoint) serveContact(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxContactRequestBytes))
	if err != nil {
		http.Error(w, "failed to read the contact request", http.StatusBadRequest)
		return
	}
	var req proposalpb.ContactRequest
	if err := proto.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid contact request", http.StatusBadRequest)
		return
	}

	failures := e.probe(r.Context(), req.GetTargets())

	resp, err := proto.Marshal(&proposalpb.ContactResponse{Failures: failures})
	if err != nil {
		http.Error(w, "failed to marshal the contact response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-protobuf")
	if _, err := w.Write(resp); err != nil {
		e.logger.Warn("failed to send the contact response", zap.Error(err))
	}
}

// probe fetches every target concurrently, and returns the reason of every target that could not be reached or
// answered with another ID than expected.
func (e *peerEndpoint) probe(ctx context.Context, targets map[uint64]string) map[uint64]string {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		failures = map[uint64]string{}
	)
	for id, targetURL := range targets {
		wg.Go(func() {
			info, err := e.fetch(ctx, targetURL)
			var reason string
			switch {
			case err != nil:
				reason = fmt.Sprintf("%#s", err)
			case info.ID != id:
				reason = fmt.Sprintf("the node at %s is node %d, not node %d", targetURL, info.ID, id)
			default:
				return
			}
			mu.Lock()
			failures[id] = reason
			mu.Unlock()
		})
	}
	wg.Wait()
	return failures
}

// contact asks the node at peerURL to probe targets, which maps node IDs to URLs, and returns the reason of every
// target it could not probe.
func (e *peerEndpoint) contact(ctx context.Context, peerURL string, targets map[uint64]string) (map[uint64]string, error) {
	contactURL, err := url.JoinPath(peerURL, contactPath)
	if err != nil {
		return nil, stacktrace.NewErrorWithCode(dsserr.BadRequest, "invalid URL %q: %v", peerURL, err)
	}
	body, err := proto.Marshal(&proposalpb.ContactRequest{Targets: targets})
	if err != nil {
		return nil, stacktrace.Propagate(err, "failed to marshal the contact request")
	}

	// The node needs up to probeTimeout to probe the targets.
	ctx, cancel := context.WithTimeout(ctx, 2*probeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, contactURL, bytes.NewReader(body))
	if err != nil {
		return nil, stacktrace.Propagate(err, "failed to create the request to %s", peerURL)
	}
	req.Header.Set("X-Etcd-Cluster-ID", e.clusterID.String())
	req.Header.Set("Content-Type", "application/x-protobuf")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, stacktrace.PropagateWithCode(err, dsserr.Unavailable, "failed to reach the node at %s", peerURL)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, stacktrace.NewErrorWithCode(dsserr.Unavailable, "unexpected status %d from the node at %s", resp.StatusCode, peerURL)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, stacktrace.PropagateWithCode(err, dsserr.Unavailable, "failed to read the response from the node at %s", peerURL)
	}
	var contactResp proposalpb.ContactResponse
	if err := proto.Unmarshal(respBody, &contactResp); err != nil {
		return nil, stacktrace.PropagateWithCode(err, dsserr.Unavailable, "invalid response from the node at %s", peerURL)
	}
	return contactResp.GetFailures(), nil
}
