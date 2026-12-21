---
kind: procedure
applies_to: [all]
---
# Install the tools

Install on your workstation the tools the next steps use, and check each one.

!!! inputs "Before you start"
    - `infrastructure`
    - `services_tool`
    - `datastore_type`

## Kubernetes and Terraform

1. Install [kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl/).

    !!! check
        `kubectl version --client` prints a version.

2. Install the tools of your infrastructure:

    === "AWS"
        1. Install [Terraform](https://developer.hashicorp.com/terraform/downloads).
        2. Install and initialize the [AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html#getting-started-install-instructions).
        3. Create a profile for Terraform, for instance `aws configure --profile aws-interuss-dss`. Before running `terraform`, run once in your shell: `export AWS_PROFILE=aws-interuss-dss`. Other methods are described in the [AWS provider documentation](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#authentication-and-configuration).

        !!! check
            `terraform version` and `aws --version` print a version.

    === "Google Cloud"
        1. Install [Terraform](https://developer.hashicorp.com/terraform/downloads).
        2. Install and initialize the [Google Cloud CLI](https://cloud.google.com/sdk/docs/install-sdk), and select the project: `gcloud config set project <google_project_name>`.
        3. Enable the APIs: `gcloud services enable compute.googleapis.com container.googleapis.com`, and `gcloud services enable dns.googleapis.com` if Terraform will manage the DNS entries.
        4. Install the Kubernetes authentication plugin: `gcloud components install gke-gcloud-auth-plugin`.
        5. Create the credentials Terraform uses: `gcloud auth application-default login`. If the browser shows a 404, stop any local dummy-oauth instance listening on port 8085 and retry.

        !!! check
            `terraform version` prints a version, and `gcloud config list project` shows your project.

    === "Existing cluster"
        Nothing more: you use your own tools to manage the cluster.

        !!! check
            `kubectl --context <your context> get nodes` lists the nodes of your cluster.

    === "Minikube"
        1. Install [Terraform](https://developer.hashicorp.com/terraform/downloads).
        2. Install [Minikube](https://minikube.sigs.k8s.io/docs/start/).

        !!! check
            `terraform version` and `minikube version` print a version.

## Services tool

=== "Helm"
    Install [Helm](https://helm.sh/docs/intro/install/) 3.11.3 or later.

    !!! check
        `helm version` prints a version.

=== "Tanka"
    Install [Tanka](https://tanka.dev/install). On Linux, run `sudo chmod +x /usr/local/bin/tk` after downloading the binary.

    !!! check
        `tk --version` prints a version.

## Certificate tools

=== "CockroachDB"
    Install [CockroachDB 24.1](https://www.cockroachlabs.com/docs/v24.1/install-cockroachdb-linux), used to generate the certificates. You may need `sudo chmod +x /usr/local/bin/cockroach` after the installation.

    !!! check
        `cockroach version` prints a version.

=== "YugabyteDB"
    Install Python 3 and [OpenSSL](https://www.openssl.org/), used by `dss-certs.py`.

    !!! check
        `python3 --version` and `openssl version` print a version.

=== "Raftstore"
    Install Python 3 and [OpenSSL](https://www.openssl.org/), used by `dss-certs.py`.

    !!! check
        `python3 --version` and `openssl version` print a version.

Next: [deploy the infrastructure](infrastructure.md).
