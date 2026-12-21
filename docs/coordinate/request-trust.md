---
kind: procedure
applies_to: [joining-instance]
---
# Have the pool trust your CA

Before your services start, every member of the pool must accept the certificates of your instance.

!!! inputs "Before you start"
    - `datastore_type`
    - `instance_ca`

1. Send `instance_ca` to every member of the pool:

    === "CockroachDB"
        Send the combined `ca.crt` generated with `--ca-cert-to-join`: it holds the CAs of the pool and yours.

    === "YugabyteDB"
        Send the output of `./dss-certs.sh get-ca`.

    === "Raftstore"
        Send the output of `./dss-certs.sh get-ca`.

2. Each member follows the [pool member checklist](pool-member-when-joining.md).

!!! wait "Wait for every member"
    Do not continue until every member of the pool has positively confirmed that its DSS instance accepts your CA.

??? note "Only with YugabyteDB or Raftstore"
    Compare the hash of your pool of CAs, displayed by `./dss-certs.sh list-pool-ca`, with the hash of every member: they must be identical.

Next: [deploy the services](../deploy/services.md).
