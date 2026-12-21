---
kind: procedure
applies_to: [joining-instance]
---
# Have the pool admit your nodes

Once your services run, the datastore nodes of your instance join the pool.

!!! inputs "Before you start"
    - `datastore_type`
    - `instance_nodes`

1. Send `instance_nodes` to every member of the pool: they add them to the nodes their own nodes contact.

=== "CockroachDB"
    !!! warning "To be confirmed with InterUSS"
        No admission step is documented: your nodes join the pool through `crdb_external_nodes`.

=== "YugabyteDB"
    2. One member adds each of your master nodes to the pool, with `yb-admin ... change_master_config ADD_SERVER`. The tserver nodes join automatically.

=== "Raftstore"
    2. One member adds each of your nodes to the pool, one at a time, with `dssctl raft add --auto-promote`. No other member has to do anything for the membership.

!!! wait "Wait for the member"
    Do not continue until the member has confirmed that every node of your instance is in the pool.

!!! check
    - YugabyteDB: your master nodes are listed by `yb-admin ... list_all_masters`, run by the member.
    - Raftstore: `dssctl raft list` lists each of your nodes as `voter` (or `leader`) in every group, once it has caught up (`learner (auto-promote)` until then).

Next: [check the cleanup](../deploy/cleanup.md).
