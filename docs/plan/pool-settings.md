---
kind: procedure
applies_to: [all]
---
# Agree on pool settings

These settings are shared by the DSS instances of the pool.

!!! inputs "Before you start"
    - `datastore_type`

??? note "Only if you are a joining instance"
    Get these settings from a member of the existing pool.

| Setting | Description |
| :--- | :--- |
| `image` | URL of the DSS Docker image, for instance `docker.io/interuss/dss:v0.25.0`. See [upgrades](../operations/upgrades.md) for the versions that can coexist in a pool, and [Docker images](../reference/docker-images.md) to build your own. |
| `authorization` | Public key (`public_key_pem_path`) or JWKS endpoint (`jwks`) used to validate access tokens. See [authentication](../background/authentication.md). |
| `evict_rid_ttl`, `evict_scd_ttl`, `evict_enable_scd_cron` | Cleanup settings, defined per DSS pool. See [database cleanup](../operations/cleanup.md). |
| `raft_cluster_id` | Raftstore only. Must be identical on all nodes of the pool. Default: `1`. |
| `pool_nodes` | Joining instance only: addresses of the datastore nodes of the existing pool. Empty otherwise. |
| `existing_pool_cas` | Joining instance only: CA certificates of the existing pool, in a single file. Empty otherwise. |

!!! outputs "You now have"
    - `image`
    - `authorization`
    - `evict_rid_ttl`
    - `evict_scd_ttl`
    - `evict_enable_scd_cron`
    - `raft_cluster_id`
    - `pool_nodes`
    - `existing_pool_cas`

Next: [collect instance values](instance-values.md).
