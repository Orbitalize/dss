---
kind: procedure
applies_to: [initial-instance]
---
# Share the pool information

Give a USS that wants to join the pool what its deployment asks for.

!!! inputs "Before you start"
    - `datastore_type`
    - `image`
    - `authorization`
    - `evict_rid_ttl`
    - `evict_scd_ttl`
    - `evict_enable_scd_cron`
    - `raft_cluster_id`
    - `pool_ca_bundle`
    - `instance_nodes`

Send to the joining USS:

- the [pool settings](../plan/pool-settings.md): `datastore_type`, `image`, `authorization`, the cleanup settings and, with Raftstore, `raft_cluster_id`;
- `pool_ca_bundle`, which becomes its `existing_pool_cas`;
- `instance_nodes`, which become its `pool_nodes`.

The joining USS then follows the [joining instance checklist](../deploy/joining-instance.md), and you follow the [pool member checklist](pool-member-when-joining.md) when it asks.
