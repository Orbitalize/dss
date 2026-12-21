---
kind: procedure
applies_to: [pool-member-when-joining]
---
# Trust the CA of the joining instance

Every member does this step, before the joining instance starts its services.

!!! inputs "Before you start"
    - `datastore_type`
    - `joiner_ca`
    - `cluster_context`
    - `kubernetes_namespace`
    - `workspace_location`

=== "CockroachDB"
    1. Overwrite your `ca.crt` with `joiner_ca`, the combined `ca.crt` of the joining instance.
    2. Upload it to your cluster, from `/build`: `./apply-certs.sh <cluster_context> <kubernetes_namespace>`.
    3. Restart your CockroachDB pods to load it:

        ```shell
        kubectl --context <cluster_context> rollout restart statefulset/cockroachdb --namespace <kubernetes_namespace>
        ```

        With the Helm chart, the statefulset is named `dss-cockroachdb`. The restart typically takes around 10 minutes.

=== "YugabyteDB"
    From `workspace_location`:

    1. Import the CA: save `joiner_ca` to a file and run `./dss-certs.sh add-pool-ca < <that file>`.
    2. Upload the certificates to your cluster: `./dss-certs.sh apply`.
    3. Restart the YugabyteDB master pods, then the tserver pods, to load them. Each statefulset restarts its pods one at a time. Wait for the masters before restarting the tservers:

        ```shell
        kubectl --context <cluster_context> --namespace <kubernetes_namespace> rollout restart statefulset/yb-master
        kubectl --context <cluster_context> --namespace <kubernetes_namespace> rollout status statefulset/yb-master
        kubectl --context <cluster_context> --namespace <kubernetes_namespace> rollout restart statefulset/yb-tserver
        ```

        !!! warning
            Do not restart the master pods of the pool all at once, for instance with all the members restarting at the same time: the masters of the pool form one group, which breaks quorum if more than half of them are down. Coordinate the restarts with the other members.

=== "Raftstore"
    From `workspace_location`:

    1. Import the CA: save `joiner_ca` to a file and run `./dss-certs.sh add-pool-ca < <that file>`.
    2. Upload the certificates to your cluster: `./dss-certs.sh apply`.
    3. Restart your nodes to load them. The statefulset restarts them one at a time:

        ```shell
        kubectl --context <cluster_context> rollout restart statefulset/core-service --namespace <kubernetes_namespace>
        ```

        With the Helm chart, the statefulset is named `dss-core-service`.

        !!! warning
            Do not restart the nodes of the pool all at once, for instance with all the members restarting at the same time: a group that loses the majority of its voters stops serving reads and writes. Coordinate the restarts with the other members.

??? note "Only with YugabyteDB or Raftstore"
    Compare the hash of your pool of CAs, displayed by `./dss-certs.sh list-pool-ca`, with the hash of the joining instance and of the other members.

!!! check
    Your datastore pods are running again: `kubectl --context <cluster_context> get pods --namespace <kubernetes_namespace>`.

Then confirm to the joining USS that your instance accepts its CA.

Next: [admit the nodes of the joining instance](admit-joiner-nodes.md).
