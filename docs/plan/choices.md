---
kind: procedure
applies_to: [all]
---
# Make the choices

Four choices shape the rest of the procedure. Write down your answers: later pages ask for them.

## 1. Your role in the pool

| Role | Situation |
| :--- | :--- |
| **Single instance** | Your instance is the only one of its pool. |
| **Initial instance** | Your instance creates a pool that other instances will join later. |
| **Joining instance** | Your instance joins an existing pool. |

Each role has its own checklist. An existing DSS instance cannot be moved to a different pool.

## 2. The datastore

All participants in a DSS pool must use the same datastore.

| Datastore | `datastore_type` |
| :--- | :--- |
| CockroachDB | `cockroachdb` |
| YugabyteDB | `yugabyte` |
| Raftstore (experimental) | `raft` |

The datastore consumes the majority of the resources: review the [CockroachDB recommendations](https://www.cockroachlabs.com/docs/v24.1/recommended-production-settings#cloud-specific-recommendations) and the [YugabyteDB recommendations](https://docs.yugabyte.com/stable/deploy/checklist/#public-clouds). With Raftstore, the DSS node itself holds the data of the pool in memory and on its own persistent volume: InterUSS recommends 16 GB of RAM, 100 GB of disk space and 4 vCPUs per node. Example sizing is described in [sizing](../background/sizing.md).

Latency between the DSS instances of a pool strongly affects its performance: review [latency](../background/latency.md) and choose locations with the other participants of your pool.

## 3. The infrastructure

| Infrastructure | Description |
| :--- | :--- |
| AWS | Terraform provisions EKS and the required resources. |
| Google Cloud | Terraform provisions GKE and the required resources. |
| Existing cluster | You deploy the services into a Kubernetes cluster you already have. |
| Minikube | Local deployment, for development and testing. Only Raftstore is supported. |

## 4. The services tool

This repository provides [Helm charts](https://github.com/interuss/dss/blob/master/deploy/services/helm-charts/dss) and [Tanka](https://github.com/interuss/dss/blob/master/deploy/services/tanka/) files to deploy the services into a Kubernetes cluster. With Terraform, the configuration for both is generated.

| Services tool |
| :--- |
| Helm |
| Tanka |

!!! outputs "You now have"
    - `datastore_type`
    - `infrastructure`
    - `services_tool`

Next: [agree on pool settings](pool-settings.md).
