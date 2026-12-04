package consensus

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// autoPromoter promotes this node to voter once it has applied the leader's applied index of the previous check, i.e.
// it lags the leader by less than an interval of writes whatever the write rate, if it is a learner added with
// AutoPromote.
type autoPromoter struct {
	logger     *zap.Logger
	nodeID     uint64
	membership *membership
	// status returns the ID of the leader, raft.None if unknown, and the applied index of this node.
	status            func() (leaderID, applied uint64)
	fetchAppliedIndex func(ctx context.Context, peerURL string) (uint64, error)
	promote           func(ctx context.Context) error
	interval          time.Duration
}

// run checks every interval whether this node can be promoted.
// It returns once this node is a member without AutoPromote, or when ctx is done.
func (a *autoPromoter) run(ctx context.Context) {
	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()
	// target is the applied index of the leader at the previous check, valid if hasTarget is set.
	var target uint64
	hasTarget := false
	for {
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}

		self, isMember := a.membership.member(a.nodeID)
		if !isMember {
			continue
		}
		if !self.AutoPromote {
			return
		}

		leaderID, applied := a.status()
		leader, ok := a.membership.member(leaderID)
		if !ok {
			hasTarget = false
			continue
		}
		leaderApplied, err := a.fetchAppliedIndex(ctx, leader.URL)
		if err != nil {
			a.logger.Warn("failed to fetch the applied index of the leader", zap.Uint64("leaderID", leaderID), zap.Error(err))
			hasTarget = false
			continue
		}
		caughtUp := hasTarget && applied >= target
		target, hasTarget = leaderApplied, true
		if !caughtUp {
			continue
		}

		promoteCtx, cancel := context.WithTimeout(ctx, a.interval)
		err = a.promote(promoteCtx)
		cancel()
		if err != nil {
			a.logger.Warn("failed to promote this node to voter", zap.Error(err))
			continue
		}
		a.logger.Info("promoted this node to voter")
	}
}

// autoPromote runs the autoPromoter of this node until the raft updates consumer stops.
func (c *Consensus) autoPromote() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-c.consumer.stopC:
		case <-c.consumer.doneC:
		case <-ctx.Done():
		}
		cancel()
	}()

	a := &autoPromoter{
		logger:     c.logger,
		nodeID:     c.nodeID,
		membership: c.membership,
		status: func() (uint64, uint64) {
			status := c.node.RaftNode().Status()
			return status.Lead, status.Applied
		},
		fetchAppliedIndex: func(ctx context.Context, peerURL string) (uint64, error) {
			peer, err := c.transport.FetchPeer(ctx, peerURL)
			return peer.AppliedIndex, err
		},
		promote:  func(ctx context.Context) error { return c.Promote(ctx, c.nodeID) },
		interval: time.Duration(c.config.ElectionTick) * c.tickInterval,
	}
	a.run(ctx)
}
