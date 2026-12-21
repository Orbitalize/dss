---
kind: procedure
applies_to: [all]
---
# Verify the instance

Check that the deployed instance works and is fit for purpose. Do not change its configuration during the verification: the verification must apply to the final deployment.

!!! inputs "Before you start"
    - `app_hostname`
    - `authorization`

1. Run the [prober tests](https://github.com/interuss/monitoring/blob/main/monitoring/prober/README.md) against `https://<app_hostname>`, with access tokens accepted by `authorization`.
2. Run the [USS qualifier](https://github.com/interuss/monitoring/tree/main/monitoring/uss_qualifier) with a configuration based on [DSS probing](https://github.com/interuss/monitoring/blob/main/monitoring/uss_qualifier/configurations/dev/dss_probing.yaml).

!!! check "The instance is deployed when"
    - `https://<app_hostname>/healthy` answers `ok`;
    - the prober tests and the USS qualifier DSS probing pass;
    - the cleanup is set up (previous step).

??? note "Only if you are an initial instance"
    Next: [share the pool information](../coordinate/share-pool-info.md) with the USSs that join the pool.

??? note "Only if you are a joining instance"
    Next: [verify the pool](../coordinate/verify-pool.md).

Then prepare the [operations](../operations/index.md): train the operating personnel on the procedures they may need, in particular [modifying the deployment](../operations/modifying-deployment.md).
