---
kind: procedure
applies_to: [all]
---
# Collect instance values

These values describe your own DSS instance.

!!! inputs "Before you start"
    - `infrastructure`
    - `datastore_type`

| Value | Description |
| :--- | :--- |
| `cloud_account` | AWS: the profile and `aws_region`. Google Cloud: `google_project_name` and `google_zone`. None otherwise. |
| `cluster_name` | Name of the Kubernetes cluster hosting this DSS instance, for instance `dss-che-1`. |
| `node_count` | Number of nodes. Only 1 or 3 are supported. |
| `app_hostname` | Fully-qualified domain name of the DSS API, for instance `dss.example.com`. |
| `db_hostname_suffix` | Domain name suffix shared by the datastore nodes, for instance `db.example.com`. |
| `locality` | Unique name of this DSS instance among the instances of the pool, for instance `zone=<ORG_NAME>_<CLUSTER_NAME>`. |
| `kubernetes_namespace` | Kubernetes namespace of the DSS. Default: `default`. |
| `certificates_organization` | YugabyteDB and Raftstore: name of the organization operating this DSS instance. |

??? note "Only with YugabyteDB"
    Also choose `yugabyte_region`, different from the other USSs of the pool.

The full descriptions are in [TFVARS.gen.md](https://github.com/interuss/dss/blob/master/deploy/infrastructure/modules/terraform-google-dss/TFVARS.gen.md).

!!! outputs "You now have"
    - `cloud_account`
    - `cluster_name`
    - `node_count`
    - `app_hostname`
    - `db_hostname_suffix`
    - `locality`
    - `kubernetes_namespace`
    - `certificates_organization`

Next: continue with [deployment](../deploy/index.md).
