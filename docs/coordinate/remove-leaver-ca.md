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
    !!! warning "To be confirmed with InterUSS"
        Removing the CA of a leaving instance is not documented yet.

=== "YugabyteDB"
    From `workspace_location`: save `leaver_ca` to a file, run `./dss-certs.sh remove-pool-ca < <that file>`, then `./dss-certs.sh apply`. See [`remove-pool-ca`](../reference/dss-certs.md#remove-pool-ca).

=== "Raftstore"
    Follow [removing the CA of the participant](../decommission/depooling-raft.md#removing-the-ca-of-the-participant), including the restart of your nodes.
