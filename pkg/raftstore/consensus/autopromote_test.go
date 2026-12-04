package consensus

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.etcd.io/raft/v3"
	"go.uber.org/zap"
)

func TestAutoPromote(t *testing.T) {
	const selfID, leaderID = 1, 2
	learner := member{URL: "http://node1:9011", Learner: true, AutoPromote: true}

	tests := []struct {
		name string
		// self is nil if this node is not a member yet.
		self *member
		// addSelf adds self as a learner with AutoPromote after a few intervals.
		addSelf       bool
		lead          uint64
		applied       uint64
		leaderApplied uint64
		// step is added to applied and leaderApplied at every check.
		step         uint64
		fetchErr     error
		promoteErr   error
		wantFetch    bool
		wantPromotes int // minimum number of calls to promote
		wantReturn   bool
	}{
		{name: "caught up", self: &learner, lead: leaderID, applied: 100, leaderApplied: 100, wantFetch: true, wantPromotes: 1, wantReturn: true},
		{name: "behind an idle leader", self: &learner, lead: leaderID, applied: 100, leaderApplied: 101, wantFetch: true},
		{name: "lags by an interval of writes", self: &learner, lead: leaderID, applied: 100, leaderApplied: 110, step: 10, wantFetch: true, wantPromotes: 1, wantReturn: true},
		{name: "lags by more than an interval of writes", self: &learner, lead: leaderID, applied: 100, leaderApplied: 111, step: 10, wantFetch: true},
		{name: "not a member yet", lead: leaderID},
		{name: "added after a while", addSelf: true, lead: leaderID, applied: 100, leaderApplied: 100, wantFetch: true, wantPromotes: 1, wantReturn: true},
		{name: "member without auto promote", self: &member{URL: "http://node1:9011", Learner: true}, lead: leaderID, wantReturn: true},
		{name: "voter", self: &member{URL: "http://node1:9011"}, lead: leaderID, wantReturn: true},
		{name: "no leader", self: &learner, lead: raft.None},
		{name: "leader not a member", self: &learner, lead: 3},
		{name: "fetch fails", self: &learner, lead: leaderID, fetchErr: errors.New("unreachable"), wantFetch: true},
		{name: "promote fails", self: &learner, lead: leaderID, applied: 100, leaderApplied: 100, promoteErr: errors.New("dropped"), wantFetch: true, wantPromotes: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &membership{
				nodeID:  selfID,
				members: memberMap{leaderID: {URL: "http://node2:9011"}},
				removed: memberMap{},
			}
			if tt.self != nil {
				m.members[selfID] = *tt.self
			}

			checks, fetches, promotes := uint64(0), 0, 0
			a := &autoPromoter{
				logger:     zap.NewNop(),
				nodeID:     selfID,
				membership: m,
				status: func() (uint64, uint64) {
					checks++
					return tt.lead, tt.applied + (checks-1)*tt.step
				},
				fetchAppliedIndex: func(ctx context.Context, peerURL string) (uint64, error) {
					fetches++
					require.Equal(t, "http://node2:9011", peerURL)
					return tt.leaderApplied + (checks-1)*tt.step, tt.fetchErr
				},
				promote: func(ctx context.Context) error {
					promotes++
					if tt.promoteErr != nil {
						return tt.promoteErr
					}
					m.setLearner(selfID, false)
					return nil
				},
				interval: time.Millisecond,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			if tt.addSelf {
				go func() {
					time.Sleep(10 * time.Millisecond)
					m.addNode(selfID, learner)
				}()
			}
			a.run(ctx)

			require.Equal(t, tt.wantReturn, ctx.Err() == nil, "returned before ctx was done")
			require.Equal(t, tt.wantFetch, fetches > 0)
			require.GreaterOrEqual(t, promotes, tt.wantPromotes)
			if tt.wantPromotes == 0 {
				require.Zero(t, promotes)
			}
		})
	}
}
