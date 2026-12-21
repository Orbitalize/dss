---
kind: procedure
applies_to: [all]
---
# Destroy the instance

!!! danger
    These operations cannot be reverted: all the data of the instance is lost.

!!! inputs "Before you start"
    - `infrastructure`
    - `services_tool`
    - `cluster_context`
    - `kubernetes_namespace`

1. Delete the services:

    === "Helm"
        `helm uninstall --kube-context=<cluster_context> --namespace=<kubernetes_namespace> dss`

    === "Tanka"
        `tk delete .` in the Tanka workspace folder.

2. Delete the infrastructure:

    === "AWS"
        1. Make sure that all [load balancers](https://eu-west-1.console.aws.amazon.com/ec2/home#LoadBalancers:) and [target groups](https://eu-west-1.console.aws.amazon.com/ec2/home#TargetGroups:) have been deleted from the AWS region.
        2. Run `terraform destroy` in your infrastructure folder.
        3. On the [EBS page](https://eu-west-1.console.aws.amazon.com/ec2/home#Volumes:), in the region of the instance, delete the persistent storage.

    === "Google Cloud"
        1. If `google_delete_protection` is `true` (default), set it to `false` in your `terraform.tfvars` and run `terraform apply` in your infrastructure folder, otherwise `terraform destroy` fails. This protection is stored in the Terraform state only and cannot be changed from the Google Cloud console.
        2. Run `terraform destroy` in your infrastructure folder.
        3. [Delete the persistent storage](https://console.cloud.google.com/compute/disks).

    === "Existing cluster"
        Nothing more: the cluster is yours.

    === "Minikube"
        Run `minikube delete -p dss-local-cluster`.
