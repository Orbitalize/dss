---
kind: procedure
applies_to: [pool-member-when-joining]
---
# Receive a join request

A USS asks to join the pool. Collect what it sends and the values of your own instance.

1. From the joining USS, receive:
    - its CA (`joiner_ca`): the combined `ca.crt` with CockroachDB, the output of `./dss-certs.sh get-ca` with YugabyteDB and Raftstore;
    - later, the public addresses of its datastore nodes (`joiner_nodes`).
2. Have at hand the values of your own instance, from your deployment (`terraform output` with Terraform).

!!! outputs "You now have"
    - `joiner_ca`
    - `joiner_nodes`
    - `datastore_type`
    - `cluster_context`
    - `kubernetes_namespace`
    - `workspace_location`

Next: [trust the CA of the joining instance](trust-joiner-ca.md).
