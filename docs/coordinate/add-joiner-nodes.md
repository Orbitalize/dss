---
kind: procedure
applies_to: [pool-member-when-joining]
---
# Add the nodes of the joining instance

Every member does this step, so that its nodes find the joining instance when they restart.

!!! inputs "Before you start"
    - `datastore_type`
    - `joiner_nodes`

=== "CockroachDB"
    Add `joiner_nodes` to `crdb_external_nodes`, then apply the change as described in [modifying a deployment](../operations/modifying-deployment.md).

=== "YugabyteDB"
    Add `joiner_nodes` to `yugabyte_external_nodes`, then apply the change as described in [modifying a deployment](../operations/modifying-deployment.md).

=== "Raftstore"
    Nothing to do: the membership is shared by the whole pool.

Then run the [prober tests](https://github.com/interuss/monitoring/blob/main/monitoring/prober/README.md) on your instance: the joining USS [verifies the pool](verify-pool.md) with the results of every member.
