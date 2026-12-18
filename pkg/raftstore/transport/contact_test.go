package transport

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/interuss/dss/pkg/raftstore/consensus/node"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	etcdtransport "go.etcd.io/etcd/client/pkg/v3/transport"
	"go.etcd.io/etcd/client/pkg/v3/types"
	"go.uber.org/zap"
)

// startTestEndpoint serves the peer endpoint of node id at a new URL.
func startTestEndpoint(t *testing.T, id uint64) (*peerEndpoint, string) {
	t.Helper()
	var serverURL string
	e, err := newPeerEndpoint(zap.NewNop(), types.ID(42), etcdtransport.TLSInfo{}, func() (node.Self, error) {
		return node.Self{Info: node.Info{ID: id, URL: serverURL, State: node.Member}}, nil
	})
	require.NoError(t, err)
	server := httptest.NewServer(e.handler(http.NotFoundHandler()))
	t.Cleanup(server.Close)
	serverURL = server.URL
	return e, serverURL
}

func TestContact(t *testing.T) {
	client, _ := startTestEndpoint(t, 1)
	_, proberURL := startTestEndpoint(t, 2)
	_, targetURL := startTestEndpoint(t, 3)
	stopped := httptest.NewServer(http.NotFoundHandler())
	stopped.Close()

	failures, err := client.contact(t.Context(), proberURL, map[uint64]string{
		3: targetURL,
		4: targetURL,
		5: stopped.URL,
	})
	require.NoError(t, err)

	// The target answering with its expected ID is reached, the one answering with another ID and the stopped one are not.
	assert.Len(t, failures, 2)
	assert.NotContains(t, failures, uint64(3))
	assert.Contains(t, failures[4], "is node 3, not node 4")
	assert.Contains(t, failures, uint64(5))

	// A node that cannot be reached cannot probe.
	_, err = client.contact(t.Context(), stopped.URL, map[uint64]string{3: targetURL})
	assert.Error(t, err)
}
