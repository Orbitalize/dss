# Deployment of a DSS instance

An operational DSS deployment requires a specific architecture to be compliant with [standards requirements](https://github.com/interuss/dss?tab=readme-ov-file#standards-and-regulations) and meet performance expectations as described in [architecture background](../background/architecture.md).
This section describes the deployment procedures recommended by InterUSS to achieve this compliance and meet these expectations.

The deployment of a DSS instance involves four stages:

1. Provisioning the required cloud resources, in particular a Kubernetes cluster: [**Infrastructure**](./infrastructure.md).

1. Coordinating with other pool members (if any):  [**Pooling**](../coordinate/index.md).

1. Deploying the DSS applications under the form of Kubernetes resources: [**Services**](./services/index.md).

1. Verifying the deployment was completed successfully and is fit for purpose: [**Verification**](./verification/index.md).

```mermaid
flowchart
    Start --> Infrastructure --> Services --> Verification --> DeployedInstance
    Start --> Pooling --> Services

    Start(Start)
    Infrastructure["<b>Infrastructure</b><br>(VMs, Kubernetes cluster, IP addresses, DNS resolution, etc)"]
    Pooling["<b>Pooling</b><br>(Coordinating with other DSS instances in the pool)"]
    Services["<b>Services</b><br>(Deployment of jobs to Kubernetes cluster)"]
    Verification["<b>Verification</b><br>(Verifying deployment was successful)"]
    DeployedInstance["Deployed DSS instance"]

    click Infrastructure "./infrastructure" "Go to infrastructure overview"
    click Pooling "../coordinate" "Go to pooling overview"
    click Services "./services" "Go to services overview"
    click Verification "./verification" "Go to verification overview"
```

## Deployment Checklist

This checklist outlines the major decisions and steps required to deploy a non-local (e.g. production, qualification) DSS instance.

### Preparation

* [ ] [Plan the DSS instance](../plan/index.md): make the choices, agree on pool settings and collect the instance values.

### Deployment

* [ ] Deploy the [infrastructure](./infrastructure.md) by following the guides based on your previous infrastructure choice.
* [ ] Create the [certificates](./certificates.md) of your instance.
* [ ] Define the [pool](../coordinate/index.md) in which your DSS will operate.
* [ ] Deploy the [services](./services/index.md) by following the guides based on your previous services choice.
* [ ] [Verify](./verification/index.md) the DSS instance was deployed successfully and is fit for purpose.

### Operations

Once a DSS instance is deployed, its owner will need to [operate it](../operations/index.md) appropriately to meet requirements.

* [ ] Identify [operational procedures](../operations/index.md) that may be needed while operating the DSS instance.
* [ ] Ensure operating personnel are trained on all applicable operational procedures that may be needed.
* [ ] Ensure operating personnel know how to [modify the deployment](../operations/modifying-deployment.md).
