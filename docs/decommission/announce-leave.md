---
kind: procedure
applies_to: [leaving-instance]
---
# Announce that you leave the pool

Before its infrastructure is destroyed, a DSS instance must gracefully leave the pool: otherwise its nodes are considered down permanently, which makes the quorum harder to achieve.

1. Tell the other members of the pool that your instance leaves, and send them `instance_nodes` and `instance_ca` (with CockroachDB, only your own CA: the first certificate of your `ca.crt`, before the CAs you imported). They follow the [pool member checklist](../coordinate/pool-member-when-leaving.md).
2. Have at hand the values of your instance, from your deployment (`terraform output` with Terraform).

??? note "Only with Raftstore"
    A voter cannot be removed if a Raft group would be left with fewer than three voters. If removing your voters would leave fewer than three, the other members must first promote one of their learners or add a node: see [promoting and demoting a node](../reference/raft-membership.md#promoting-and-demoting-a-node).

!!! outputs "You now have"
    - `datastore_type`
    - `infrastructure`
    - `services_tool`
    - `cluster_context`
    - `kubernetes_namespace`
    - `workspace_location`
    - `instance_nodes`
    - `instance_ca`

Next: [remove your nodes from the pool](remove-nodes.md).
