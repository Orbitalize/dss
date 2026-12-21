---
kind: procedure
applies_to: [pool-member-when-leaving]
---
# Remove the nodes of the leaving instance

A member of the pool leaves. Every remaining member does this step.

1. From the leaving USS, receive the public addresses of its datastore nodes (`leaver_nodes`) and its CA (`leaver_ca`).
2. Have at hand the values of your own instance, from your deployment (`terraform output` with Terraform).

!!! outputs "You now have"
    - `leaver_nodes`
    - `leaver_ca`
    - `datastore_type`
    - `cluster_context`
    - `kubernetes_namespace`
    - `workspace_location`

3. Once the leaving USS has removed its nodes from the pool:

    === "CockroachDB"
        Remove `leaver_nodes` from `crdb_external_nodes`, the nodes your nodes contact when they start (`cockroach start --join`), then apply the change as described in [modifying a deployment](../operations/modifying-deployment.md).

    === "YugabyteDB"
        Remove the master addresses of `leaver_nodes` from `yugabyte_external_nodes`, then apply the change as described in [modifying a deployment](../operations/modifying-deployment.md).

    === "Raftstore"
        Nothing to do: the membership is shared by the whole pool.

Next: [remove the CA of the leaving instance](remove-leaver-ca.md).
