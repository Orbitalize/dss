---
kind: procedure
applies_to: [pool-member-when-joining]
---
# Admit the nodes of the joining instance

**One member only** does this step, after the joining instance has started its services. Agree on which one with the other members.

!!! inputs "Before you start"
    - `datastore_type`
    - `joiner_nodes`
    - `cluster_context`
    - `kubernetes_namespace`

=== "CockroachDB"
    !!! warning "To be confirmed with InterUSS"
        No admission step is documented: the nodes of the joining instance join the pool through their `crdb_external_nodes`.

=== "YugabyteDB"
    For each master node of the joining instance, on one master node of an instance that includes the master leader:

    1. Connect to a master node: `kubectl --context <cluster_context> --namespace <kubernetes_namespace> exec -it yb-master-0 -- sh`.
    2. Add the master node:

        ```shell
        yb-admin -certs_dir_name /opt/certs/yugabyte/ -client_node_name=`hostname -f` -master_addresses yb-master-0.yb-masters.default.svc.cluster.local:7100,yb-master-1.yb-masters.default.svc.cluster.local:7100,yb-master-2.yb-masters.default.svc.cluster.local:7100 change_master_config ADD_SERVER <PUBLIC HOSTNAME> 7100
        ```

        `-master_addresses` must include the master leader: run the commands in the instance that holds the leader, or list all public addresses. Leave a short delay between two additions; if you get `Leader is not ready for Config Change, can try again`, try again.

    The tserver nodes join automatically.

    !!! check
        Replace `change_master_config ADD_SERVER <PUBLIC HOSTNAME> 7100` by `list_all_masters` in the command: every master node is listed. `list_all_tablet_servers` lists the tserver nodes.

=== "Raftstore"
    For each node of the joining instance, one at a time, from any node of the pool (see [running dssctl](../reference/raft-membership.md#running-dssctl)):

    ```shell
    dssctl raft add --url https://<ENDPOINT> --auto-promote
    ```

    `<ENDPOINT>` is the `host:port` of the Raft listener of the node, from `joiner_nodes`. Once a node is added, every member knows it: no other member has to do anything for the membership.

    !!! check
        `dssctl raft list` lists the node as `learner (auto-promote)`, then as `voter` (or `leader`) in every group once it has caught up.

Then tell the joining USS that its nodes are in the pool.

Next: [add the nodes of the joining instance](add-joiner-nodes.md).
