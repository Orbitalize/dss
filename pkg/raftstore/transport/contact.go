package transport

import (
	"context"
	"fmt"
	"sync"
	"time"

	"connectrpc.com/connect"
	dsserr "github.com/interuss/dss/pkg/errors"
	proposalpb "github.com/interuss/dss/pkg/pb/raftpb"
	"github.com/interuss/dss/pkg/pb/raftpb/raftpbconnect"
	"github.com/interuss/stacktrace"
	"go.etcd.io/etcd/client/pkg/v3/types"
)

// probeTimeout bounds each probe of a contact request.
const probeTimeout = 5 * time.Second

// Contact probes the targets of the request, and reports the ones that could not be probed.
func (e *peerEndpoint) Contact(ctx context.Context, req *connect.Request[proposalpb.ContactRequest]) (*connect.Response[proposalpb.ContactResponse], error) {
	return connect.NewResponse(&proposalpb.ContactResponse{Failures: e.probe(ctx, req.Msg.GetTargets())}), nil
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
	if _, err := types.NewURLs([]string{peerURL}); err != nil {
		return nil, stacktrace.NewErrorWithCode(dsserr.BadRequest, "invalid URL %q: %v", peerURL, err)
	}

	// The node needs up to probeTimeout to probe the targets.
	ctx, cancel := context.WithTimeout(ctx, 2*probeTimeout)
	defer cancel()
	resp, err := raftpbconnect.NewPeerServiceClient(e.client, peerURL, e.clusterIDHeader).Contact(ctx, connect.NewRequest(&proposalpb.ContactRequest{Targets: targets}))
	if err != nil {
		return nil, stacktrace.PropagateWithCode(err, dsserr.Unavailable, "failed to reach the node at %s", peerURL)
	}
	return resp.Msg.GetFailures(), nil
}
