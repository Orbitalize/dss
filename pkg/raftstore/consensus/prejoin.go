package consensus

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/interuss/dss/pkg/raftstore/consensus/membership"
)

// checkReachability checks that the node nodeID at nodeURL and every member, except the member replaced by it,
// reach each other through their Raft listeners. It returns the failures, empty if all reach each other.
// This node reaching nodeID is already checked by fetching it. Then, concurrently:
//   - nodeID probes every member, this node included;
//   - every other member probes nodeID.
func (c *Consensus) checkReachability(ctx context.Context, nodeID uint64, nodeURL string, members membership.Members, replaces uint64) []string {
	targets := map[uint64]string{}
	for id, mem := range members {
		if id != replaces {
			targets[id] = mem.URL
		}
	}

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		failures []string
	)
	report := func(failure string) {
		mu.Lock()
		failures = append(failures, failure)
		mu.Unlock()
	}

	wg.Go(func() {
		unreached, err := c.transport.Contact(ctx, nodeURL, targets)
		if err != nil {
			report(fmt.Sprintf("failed to ask the node at %s to probe the members: %#s", nodeURL, err))
			return
		}
		for id, reason := range unreached {
			report(fmt.Sprintf("the node at %s cannot reach member %d at %s: %s", nodeURL, id, targets[id], reason))
		}
	})
	for id, memberURL := range targets {
		if id == c.nodeID {
			continue
		}
		wg.Go(func() {
			unreached, err := c.transport.Contact(ctx, memberURL, map[uint64]string{nodeID: nodeURL})
			if err != nil {
				report(fmt.Sprintf("failed to ask member %d at %s to probe the node at %s: %#s", id, memberURL, nodeURL, err))
				return
			}
			if reason, ok := unreached[nodeID]; ok {
				report(fmt.Sprintf("member %d at %s cannot reach the node at %s: %s", id, memberURL, nodeURL, reason))
			}
		})
	}
	wg.Wait()

	slices.Sort(failures)
	return failures
}
