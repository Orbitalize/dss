---
kind: procedure
applies_to: [leaving-instance]
---
# Remove your nodes from the pool

!!! inputs "Before you start"
    - `datastore_type`
    - `cluster_context`
    - `kubernetes_namespace`
    - `instance_nodes`

=== "CockroachDB"
    Follow [leaving a CockroachDB pool](depooling-crdb.md) for the nodes of your instance, then come back here.

=== "YugabyteDB"
    Follow [leaving a YugabyteDB pool](depooling-yugabyte.md) for the tserver and master nodes of your instance, then come back here.

=== "Raftstore"
    Follow [removing the nodes of the instance](depooling-raft.md#removing-the-nodes-of-the-instance), then come back here.

!!! check
    The other members no longer see your nodes: `cockroach node status` (CockroachDB), the master and tserver lists (YugabyteDB), or `dssctl raft list` (Raftstore), run on a node of another member.

Tell the other members that your nodes are removed.

Next: [destroy the instance](destroy.md).
