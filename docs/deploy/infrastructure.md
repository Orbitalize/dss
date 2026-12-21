---
kind: procedure
applies_to: [all]
---
# Deploy the infrastructure

Create the Kubernetes cluster of your DSS instance, its public addresses and DNS entries.

!!! inputs "Before you start"
    - `infrastructure`
    - `cloud_account`
    - `cluster_name`
    - `node_count`
    - `app_hostname`
    - `db_hostname_suffix`
    - `locality`
    - `kubernetes_namespace`
    - `certificates_organization`
    - `datastore_type`
    - `image`
    - `authorization`
    - `evict_rid_ttl`
    - `evict_scd_ttl`
    - `evict_enable_scd_cron`
    - `raft_cluster_id`
    - `pool_nodes`

!!! tip "Paths"
    Paths starting with `/` are relative to the root of this repository.

=== "AWS"
    1. Create the folder `/deploy/infrastructure/personal/terraform-aws-dss-<cluster_name>`, and copy into it `main.tf`, `output.tf`, `variables.gen.tf` and `terraform.dev.example.tfvars` from `/deploy/infrastructure/modules/terraform-aws-dss`. Rename `terraform.dev.example.tfvars` to `terraform.tfvars`.
    2. Decide who manages the DNS entries:
        - **Terraform**: the zone must be in your AWS account and delegated by its parent domain (see [subdomain delegation](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/CreatingNewSubdomain.html#UpdateDNSParentDomain)). Set `aws_route53_zone_id` to the zone ID.
        - **You**: set `aws_route53_zone_id = ""`; you create the entries in step 6.
    3. In `terraform.tfvars`, set the [common variables](#common-terraform-variables) below, the region from `cloud_account` in `aws_region`, and `idle_timeout = "360s"` (above the 350 s idle timeout of the AWS Network Load Balancer, to avoid sporadic connection errors). The other variables are described in [TFVARS.gen.md](https://github.com/interuss/dss/blob/master/deploy/infrastructure/modules/terraform-aws-dss/TFVARS.gen.md).
    4. Run `terraform init`, then `terraform plan` to check the configuration.
    5. Run `terraform apply`. It takes up to 15 minutes.
    6. If you manage the DNS entries, run `terraform output` and create:
        - an A entry for `gateway_address.expected_dns` and for each `expected_dns` of the datastore node addresses (`crdb_addresses`, `yugabyte_masters_addresses` and `yugabyte_tservers_addresses`, or `raft_addresses`);
        - the certificate validation entries listed in `gateway_address.certificate_validation_dns`.

=== "Google Cloud"
    1. Create the folder `/deploy/infrastructure/personal/terraform-google-dss-<cluster_name>`, and copy into it `main.tf`, `output.tf`, `variables.gen.tf` and `terraform.dev.example.tfvars` from `/deploy/infrastructure/modules/terraform-google-dss`. Rename `terraform.dev.example.tfvars` to `terraform.tfvars`.
    2. Decide who manages the DNS entries:
        - **Terraform**: the zone must be in your Google Cloud project (`gcloud dns managed-zones list`). Set `google_dns_managed_zone_name` to its name.
        - **You**: set `google_dns_managed_zone_name = ""`; you create the entries in step 6.
    3. In `terraform.tfvars`, set the [common variables](#common-terraform-variables) below, the project and zone from `cloud_account` in `google_project_name` and `google_zone`, and `idle_timeout = "620s"` (above the 600 s backend keepalive timeout of the Google Cloud load balancer, to avoid sporadic 502 errors). The other variables are described in [TFVARS.gen.md](https://github.com/interuss/dss/blob/master/deploy/infrastructure/modules/terraform-google-dss/TFVARS.gen.md).
    4. Run `terraform init`, then `terraform plan` to check the configuration.
    5. Run `terraform apply`. It takes up to 15 minutes.
    6. If you manage the DNS entries, run `terraform output` and create an A entry for `gateway_address.expected_dns` and for each `expected_dns` of the datastore node addresses (`crdb_addresses`, `yugabyte_masters_addresses` and `yugabyte_tservers_addresses`, or `raft_addresses`).

=== "Existing cluster"

    Your cluster must provide:

    - Kubernetes 1.28 to 1.36, on AWS (EKS) or Google Cloud (GKE): the chart creates the load balancers and the gateway ingress for the cloud set in `global.cloudProvider` (`aws` or `google`);
    - a storage class for the persistent volumes of the datastore nodes (`storageClass` in the chart values);
    - for each of the `node_count` datastore nodes, a reserved static IP, reachable by the other instances of the pool, with the DNS entry `<n>.<db_hostname_suffix>` (`<n>` from 0). The IPs go in `loadBalancers` (`cockroachdbNodes`, `yugabyteMasterNodes` or `raft`);
    - a reserved static IP for the DSS gateway (`loadBalancers.dssGateway.ip`), with the DNS entry `app_hostname` and a TLS certificate. On AWS, its ARN should be provided in `loadBalancers.dssGateway.certName`.

    Then:

    1. Create the namespace `kubernetes_namespace` if it does not exist.
    2. Note the Kubernetes context of your cluster: it is your `cluster_context`. There is no Terraform workspace: you will write the services configuration yourself.

=== "Minikube"
    !!! warning
        Only Raftstore is supported on Minikube.

    1. Create the cluster: `minikube start -p dss-local-cluster`.
    2. Create the folder `/deploy/infrastructure/personal/terraform-minikube-dss`, and copy into it `main.tf`, `output.tf`, `variables.gen.tf` and `terraform.dev.example.tfvars` from `/deploy/infrastructure/modules/terraform-minikube-dss`. Rename `terraform.dev.example.tfvars` to `terraform.tfvars`.
    3. In `terraform.tfvars`, set the [common variables](#common-terraform-variables) below and the Minikube profile name. The variables are described in [TFVARS.gen.md](https://github.com/interuss/dss/blob/master/deploy/infrastructure/modules/terraform-minikube-dss/TFVARS.gen.md).
    4. Run `terraform init`, `terraform plan`, then `terraform apply`.

    Nothing is exposed outside the cluster: no public address, no DNS entry. You will reach the DSS through a `kubectl port-forward`.

## Common Terraform variables

With Terraform (AWS, Google Cloud, Minikube), set these variables in `terraform.tfvars`:

| Variable | Value |
| :--- | :--- |
| `cluster_name`, `node_count`, `app_hostname`, `db_hostname_suffix`, `locality`, `kubernetes_namespace`, `certificates_organization` | From [instance values](../plan/instance-values.md). |
| `datastore_type`, `image`, `authorization`, `evict_rid_ttl`, `evict_scd_ttl`, `evict_enable_scd_cron`, `raft_cluster_id` | From [choices](../plan/choices.md) and [pool settings](../plan/pool-settings.md). |

Then, depending on your datastore and role:

=== "CockroachDB"
    - `should_init = true` for a single or initial instance, `false` for a joining instance.
    - Joining instance: `crdb_external_nodes = pool_nodes`.

=== "YugabyteDB"
    - Set `yugabyte_region`, chosen in [instance values](../plan/instance-values.md).
    - Joining instance: `yugabyte_external_nodes = pool_nodes` (the master nodes of the other instances).

=== "Raftstore"
    - Single or initial instance: `raft_automatic_bootstrap = true`. The first node forms the Raft groups. Set it back to `false` once your nodes are members of the groups: otherwise a node restarted with an empty disk would form a new pool instead of rejoining this one.
    - Joining instance: keep `raft_automatic_bootstrap = false`; an existing member adds your nodes later.

!!! check
    `kubectl --context <cluster_context> get nodes` lists `node_count` ready nodes. With AWS or Google Cloud, `terraform output` shows `gateway_address` and the datastore node addresses.

!!! outputs "You now have"
    - `cluster_context`: from `terraform output cluster_context`, or your own context with an existing cluster.
    - `workspace_location`: from `terraform output workspace_location` (Terraform only); it holds the generated helpers and service configuration.
    - `gateway_address`: the public address of the DSS gateway (AWS, Google Cloud).
    - `instance_nodes`: the public addresses of your datastore nodes (`expected_dns` of the node address outputs, or the names you created with an existing cluster).

Next: [create the certificates](certificates.md).
