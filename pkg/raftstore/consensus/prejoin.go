package consensus

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/interuss/dss/pkg/raftstore/consensus/membership"
)

// checkReachability checks that the node nodeID at nodeURL and every member of members, except the member replaced by it,
// reach each other through their Raft listeners. It returns the failures, empty if all reach each other.
// This node reaching nodeID is already checked by fetching it. Then, concurrently:
//   - nodeID probes every member, this node included;
//   - every other member probes nodeID.
func (c *Consensus) checkReachability(ctx context.Context, nodeID uint64, nodeURL string, members membership.Members, replaces uint64) []ReachabilityFailure {
	targets := map[uint64]string{}
	for id, mem := range members {
		if id != replaces {
			targets[id] = mem.URL
		}
	}

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		failures []ReachabilityFailure
	)
	report := func(failure ReachabilityFailure) {
		mu.Lock()
		failures = append(failures, failure)
		mu.Unlock()
	}

	wg.Go(func() {
		unreached, err := c.transport.Contact(ctx, nodeURL, targets)
		if err != nil {
			for id, memberURL := range targets {
				report(ReachabilityFailure{FromID: nodeID, FromURL: nodeURL, ToID: id, ToURL: memberURL, Reason: fmt.Sprintf("failed to ask the node to probe: %#s", err)})
			}
			return
		}
		for id, reason := range unreached {
			report(ReachabilityFailure{FromID: nodeID, FromURL: nodeURL, ToID: id, ToURL: targets[id], Reason: reason})
		}
	})
	for id, memberURL := range targets {
		if id == c.nodeID {
			continue
		}
		wg.Go(func() {
			unreached, err := c.transport.Contact(ctx, memberURL, map[uint64]string{nodeID: nodeURL})
			if err != nil {
				report(ReachabilityFailure{FromID: id, FromURL: memberURL, ToID: nodeID, ToURL: nodeURL, Reason: fmt.Sprintf("failed to ask the node to probe: %#s", err)})
				return
			}
			if reason, ok := unreached[nodeID]; ok {
				report(ReachabilityFailure{FromID: id, FromURL: memberURL, ToID: nodeID, ToURL: nodeURL, Reason: reason})
			}
		})
	}
	wg.Wait()

	slices.SortFunc(failures, func(a, b ReachabilityFailure) int {
		return cmp.Or(cmp.Compare(a.FromURL, b.FromURL), cmp.Compare(a.ToURL, b.ToURL))
	})
	return failures
}

// ReachabilityFailure is a node not verified to reach another one, in one direction, by the pre-join check.
type ReachabilityFailure struct {
	FromID  uint64
	FromURL string
	ToID    uint64
	ToURL   string
	Reason  string
}

func (f ReachabilityFailure) String() string {
	return fmt.Sprintf("%s (%d) -> %s (%d): %s", f.FromURL, f.FromID, f.ToURL, f.ToID, f.Reason)
}
