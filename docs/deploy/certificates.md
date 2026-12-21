---
kind: procedure
applies_to: [all]
---
# Create the certificates

The datastore nodes of a pool authenticate each other with certificates. Each instance has its own certificate authority (CA); the bundle of the CAs trusted by a node defines the pool it belongs to.

!!! inputs "Before you start"
    - `datastore_type`
    - `cluster_context`
    - `kubernetes_namespace`
    - `db_hostname_suffix`
    - `workspace_location`
    - `existing_pool_cas`

=== "CockroachDB"
    Run these commands from `/build`.

    1. Create the CA and the node certificates. The node address covers every node of this instance:

        ```shell
        ./make-certs.py --cluster-context <cluster_context> --namespace <kubernetes_namespace> --node-address '*.<db_hostname_suffix>'
        ```

        ??? note "Only if you are a joining instance"
            Save `existing_pool_cas` to a file and add `--ca-cert-to-join <that file>` to the command: the generated `ca.crt` then holds the CAs of the pool and yours.

    2. Store the certificates in the cluster:

        ```shell
        ./apply-certs.sh <cluster_context> <kubernetes_namespace>
        ```

    The CA bundle of this instance is `/build/workspace/<cluster_context>/ca_certs_dir/ca.crt` (with `:` and `/` of the context name replaced by `_`).

=== "YugabyteDB"
    Run these commands from `workspace_location`. Run `./get-credentials.sh` once first. Without Terraform, use `./dss-certs.py` with the options described in [dss-certs.py](../reference/dss-certs.md#common-parameters).

    1. Create the CA and the certificates of this instance: `./dss-certs.sh init`.

        ??? note "Only if you are a joining instance"
            Import the CAs of the pool: save `existing_pool_cas` to a file and run `./dss-certs.sh add-pool-ca < <that file>`.

    2. Store the certificates in the cluster: `./dss-certs.sh apply`.

    The CA of this instance is printed by `./dss-certs.sh get-ca`, and the bundle it trusts by `./dss-certs.sh get-pool-ca`.

=== "Raftstore"
    Run these commands from `workspace_location`. Run `./get-credentials.sh` once first. Without Terraform, use `./dss-certs.py` with the options described in [the Raftstore pooling page](../coordinate/raft.md#prerequisites).

    1. Create the CA of this instance: `./dss-certs.sh init`.

        ??? note "Only if you are a joining instance"
            Import the CAs of the pool: save `existing_pool_cas` to a file and run `./dss-certs.sh add-pool-ca < <that file>`.

    2. Create the certificates of the nodes: `./dss-certs.sh generate-raft-nodes`.
    3. Store the certificates in the cluster, as the `dss.raft.certs` secret: `./dss-certs.sh apply`.

    The CA of this instance is printed by `./dss-certs.sh get-ca`, and the bundle it trusts by `./dss-certs.sh get-pool-ca`.

!!! check
    `kubectl --context <cluster_context> --namespace <kubernetes_namespace> get secrets` lists the certificate secrets: `cockroachdb.node` (CockroachDB), `yb-master-yugabyte-tls-cert` (YugabyteDB) or `dss.raft.certs` (Raftstore).

!!! outputs "You now have"
    - `instance_ca`: the CA of this instance, to give to the pool. With CockroachDB, a joining instance gives its whole `ca.crt`; to leave the pool later, only its own CA, the first certificate of that file.
    - `pool_ca_bundle`: the CAs this instance trusts, including its own.

Next: [deploy the services](services.md).

??? note "Only if you are a joining instance"
    Next: [have the pool trust your CA](../coordinate/request-trust.md) instead, before deploying the services.
