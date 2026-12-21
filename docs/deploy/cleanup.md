---
kind: procedure
applies_to: [all]
---
# Check the cleanup

Without cleanup, expired entities accumulate and degrade performance over time: a DSS instance is not fully deployed until its cleanup runs. See [database cleanup](../operations/cleanup.md) for how it works.

!!! inputs "Before you start"
    - `datastore_type`
    - `cluster_context`
    - `kubernetes_namespace`
    - `evict_rid_ttl`
    - `evict_scd_ttl`
    - `evict_enable_scd_cron`

=== "CockroachDB"
    Terraform deployed the cleanup jobs with the settings of the pool. Check them:

    ```shell
    kubectl --context <cluster_context> --namespace <kubernetes_namespace> get cronjobs
    ```

    !!! check
        `dss-rid-evict` is listed, and `dss-scd-evict` too if `evict_enable_scd_cron` is `true`.

=== "YugabyteDB"
    Terraform deployed the cleanup jobs with the settings of the pool. Check them:

    ```shell
    kubectl --context <cluster_context> --namespace <kubernetes_namespace> get cronjobs
    ```

    !!! check
        `dss-rid-evict` is listed, and `dss-scd-evict` too if `evict_enable_scd_cron` is `true`.

=== "Raftstore"
    The DSS nodes run the cleanup themselves; its settings are shared by the whole pool and changed with `dssctl` (see [running dssctl](../reference/raft-membership.md#running-dssctl)).

    ??? note "Only if you are a single or initial instance"
        If the pool agreed on other settings than the defaults, set them once for the pool. The interval, TTL and limit (`0` for unlimited) of a group are given together, for instance:

        ```shell
        dssctl raft evict config set --rid_interval 1h --rid_ttl <evict_rid_ttl> --rid_limit 0 --scd_interval 24h --scd_ttl <evict_scd_ttl> --scd_limit 0
        ```

    !!! check
        `dssctl raft evict config get` shows the settings of the pool for `rid` and `scd`.

Next: [verify the instance](verify-instance.md).
