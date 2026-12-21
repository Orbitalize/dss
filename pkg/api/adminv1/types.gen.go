// This file is auto-generated; do not change as any changes will be overwritten
package adminv1

type ErrorResponse struct {
	// Human-readable message indicating what error occurred and/or why.
	Message *string `json:"message,omitempty"`
}

// Name of a Raft group of a DSS node, one per service (e.g., `aux`, `rid`, `scd`).
type RaftGroupName string

// A DSS node in a Raft group.
type RaftNode struct {
	// Identifier for the node within the Raft group.
	Id string `json:"id"`

	// URL at which the other members of the Raft group send Raft messages to the node. Served by the Raft communication listener. It identifies the DSS node within the cluster and across all Raft groups.
	Url string `json:"url"`

	// State of the node in the Raft group.
	//
	// * `waiting`: Node is not yet a member of the group. It waits to be added to a running group or to create a new one.
	//
	// * `member`: Node is a member of the group.
	//
	// * `removed`: Node was removed from the group. Its ID can never be added to the group again.
	State string `json:"state"`

	// Whether the member is a learner, receiving the log without voting: it serves requests but does not count in the quorum of the group. Otherwise, it is a voter. Specified only when 'state' is 'member'.
	Learner *bool `json:"learner,omitempty"`

	// Whether the learner promotes itself to voter once it has caught up with the leader. Absent for a node that is not a learner.
	AutoPromote *bool `json:"auto_promote,omitempty"`
}

// Whether a member of a Raft group is a learner (`true`) or a voter (`false`).
type RaftNodeLearner struct {
	Learner bool `json:"learner"`
}

// Request to add another DSS node to a Raft group. This request is sent to a member of the group, which reads the ID of the node to add from the node itself, at its URL.
type CreateRaftGroupMemberParameters struct {
	// URL at which the members of the Raft group send Raft messages to the node to add.
	Url string `json:"url"`

	// Whether the node is added as a learner. Otherwise, it is added as a voter.
	Learner *bool `json:"learner,omitempty"`

	// Whether the node, added as a learner, promotes itself to voter once it has caught up with the leader. Requires `learner`.
	AutoPromote *bool `json:"auto_promote,omitempty"`

	// Whether the node replaces the member of the group at the same URL, typically after the node lost its data directory and restarted with a new ID. The node is added with the requested role, and removes the replaced member once the group keeps at least 3 voters without it.
	Replace *bool `json:"replace,omitempty"`

	// Whether the node is added even if it and the members of the group do not all reach each other through their Raft listeners, e.g. while a member is down. The failures are then returned in `check_failures`.
	Force *bool `json:"force,omitempty"`
}

// A DSS node added to a Raft group.
type CreatedRaftGroupMember struct {
	Node RaftNode `json:"node"`

	// The pairs of nodes not verified to reach each other before the node was added, set when the addition was forced. Without `force`, an addition with failures is rejected with a 503 listing them.
	CheckFailures *[]RaftReachabilityFailure `json:"check_failures,omitempty"`
}

// A request rejected because nodes could not reach each other through their Raft listeners. `check_failures` lists every node that could not be verified to reach another one. It is absent when the node to add could not be reached at all, which `message` explains.
type RaftReachabilityError struct {
	// Human-readable message indicating what error occurred and/or why.
	Message string `json:"message"`

	// The pairs of nodes not verified to reach each other.
	CheckFailures *[]RaftReachabilityFailure `json:"check_failures,omitempty"`
}

// A node not verified to reach another one, in one direction, before a node was added.
type RaftReachabilityFailure struct {
	// Identifier within the Raft group of the node that should reach the other one.
	FromId string `json:"from_id"`

	// URL of the node that should reach the other one.
	FromUrl string `json:"from_url"`

	// Identifier within the Raft group of the node that should be reached.
	ToId string `json:"to_id"`

	// URL of the node that should be reached.
	ToUrl string `json:"to_url"`

	// Why the node could not be verified to reach the other one.
	Reason string `json:"reason"`
}

// Request to create a Raft group with this DSS node and the waiting nodes at `peers` as its initial members. Used for bootstrapping a new Raft group.
type CreateRaftGroupParameters struct {
	GroupName RaftGroupName `json:"group_name"`

	// URLs at which the members of the Raft group send Raft messages to the other initial members. Each of these nodes must be waiting.
	Peers *[]string `json:"peers,omitempty"`
}

// A Raft group, as known by this DSS node.
type RaftGroup struct {
	GroupName RaftGroupName `json:"group_name"`

	// Identifier for the Raft group within the cluster. Identical on all the members of the group.
	ClusterId string `json:"cluster_id"`

	// Identifier for the current leader of the Raft group. Empty if unknown.
	LeaderId string `json:"leader_id"`

	// Nodes that are or were members of the Raft group.
	Nodes []RaftNode `json:"nodes"`
}

// Eviction parameters of a Raft group, applied to each of its entity types.
type EvictionParameters struct {
	// Duration, as a Go duration string, after their end at which entities are expired. Must be positive.
	Ttl string `json:"ttl"`

	// Maximum number of entities evicted per entity type by a cleanup job, 0 for unlimited.
	Limit *int64 `json:"limit,omitempty"`
}

// Eviction settings of a Raft group, used by the cleanup jobs scheduled by its leader.
type EvictionConfig struct {
	// Duration, as a Go duration string, after their end at which entities are expired. Must be positive.
	Interval string `json:"interval"`

	Parameters EvictionParameters `json:"parameters"`
}

// Eviction settings of a Raft group and the last run of its cleanup jobs.
type EvictionState struct {
	Config EvictionConfig `json:"config"`

	// Time of the last successful cleanup job of the group, absent if none ran.
	LastRun *string `json:"last_run,omitempty"`

	// Whether the scheduled cleanup jobs are disabled.
	Disabled *bool `json:"disabled,omitempty"`
}

// Whether the scheduled cleanup jobs of a Raft group are disabled. The eviction settings are kept either way.
type EvictionDisabled struct {
	Disabled bool `json:"disabled"`
}

// Parameters of a cleanup job run on demand.
type EvictionRunParameters struct {
	// Eviction parameters of the job. When absent, the parameters of the eviction settings of the group are used.
	Parameters *EvictionParameters `json:"parameters,omitempty"`
}

// Number of entities of an entity type deleted by a cleanup job.
type EntityEvictionCount struct {
	// Entity type, e.g. `isas`.
	Type string `json:"type"`

	// Number of entities deleted.
	Count int64 `json:"count"`
}

// Result of a cleanup job run on demand.
type EvictionRunResult struct {
	// Number of entities deleted per entity type of the group, sorted by entity type.
	Counts []EntityEvictionCount `json:"counts"`
}
