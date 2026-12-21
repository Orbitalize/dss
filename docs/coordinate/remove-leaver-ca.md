---
kind: procedure
applies_to: [pool-member-when-leaving]
---
# Remove the CA of the leaving instance

Every remaining member does this step, once the leaving instance has no node left in the pool.

!!! inputs "Before you start"
    - `datastore_type`
    - `leaver_ca`
    - `cluster_context`
    - `kubernetes_namespace`
    - `workspace_location`

=== "CockroachDB"
    No tool removes a CA: `ca.crt` is the concatenation of the CAs of the pool, built by `make-certs.py`.

    1. In `/build/workspace/<cluster_context>/ca_certs_dir/ca.crt`, delete the certificate block (from `-----BEGIN CERTIFICATE-----` to `-----END CERTIFICATE-----`) identical to `leaver_ca`, the own CA of the leaving instance.
    2. Upload it to your cluster, from `/build`: `./apply-certs.sh <cluster_context> <kubernetes_namespace>`.
    3. Restart your CockroachDB pods to load it, as when [trusting a new CA](trust-joiner-ca.md).

=== "YugabyteDB"
    From `workspace_location`: save `leaver_ca` to a file, run `./dss-certs.sh remove-pool-ca < <that file>`, then `./dss-certs.sh apply`. See [`remove-pool-ca`](../reference/dss-certs.md#remove-pool-ca).

=== "Raftstore"
    Follow [removing the CA of the participant](../decommission/depooling-raft.md#removing-the-ca-of-the-participant), including the restart of your nodes.
