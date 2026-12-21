---
kind: procedure
applies_to: [joining-instance]
---
# Verify the pool

Check the whole pool now that your instance is part of it.

!!! inputs "Before you start"
    - `app_hostname`

1. Every member runs the [prober tests](https://github.com/interuss/monitoring/blob/main/monitoring/prober/README.md) on its DSS instance.
2. Run the [DSS interoperability test scenario](https://github.com/interuss/monitoring/blob/main/monitoring/uss_qualifier/scenarios/astm/netrid/v19/dss_interoperability.md) on the full pool, including your instance.

!!! check "Your instance has joined the pool when"
    The prober tests pass on every instance and the interoperability scenario passes on the full pool.

??? note "Only with YugabyteDB"
    Ensure the placement information is how the pool wants it: see [placement](../background/pooling-yugabyte.md#placement).
