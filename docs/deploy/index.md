# Deploy a DSS instance

An operational DSS deployment requires a specific architecture to be compliant with [standards requirements](https://github.com/interuss/dss?tab=readme-ov-file#standards-and-regulations) and meet performance expectations as described in [architecture background](../background/architecture.md). These pages describe the deployment recommended by InterUSS.

1. If you have not done it yet, [plan the DSS instance](../plan/index.md): the deployment asks for the values collected there.
2. Follow the checklist of your role. The order of the steps depends on it:

    | Role | Checklist |
    | :--- | :--- |
    | Single instance | [Single instance](single-instance.md) |
    | Initial instance of a new pool | [Initial instance](initial-instance.md) |
    | Instance joining an existing pool | [Joining instance](joining-instance.md) |

Once the instance is verified, it is deployed: see [operations](../operations/index.md) to run it.
