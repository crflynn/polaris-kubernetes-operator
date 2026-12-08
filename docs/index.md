# Apache Polaris Kubernetes Operator

The Apache Polaris Kubernetes Operator manages Polaris resources through Polaris' Management Service and Catalog Service APIs.
It does not access or modify the Polaris metastore directly.

Use the operator to manage connections, catalogs, namespaces, principals, roles, role bindings, catalog-role grants, policies, and Polaris table, view, and generic-table registrations.

The Helm chart installs the operator and its CustomResourceDefinitions (CRDs).
It does not install an Apache Polaris server.

## Start here

- [Install the operator](install.md) with the published Helm chart.
- [Configure metrics, traces, and the Grafana dashboard](observability.md).
- [Upgrade an existing release](upgrade.md), including its CRDs and container image.
- [Apply resource examples](examples.md) after configuring a Polaris endpoint.
- Read [Concepts](concepts.md) for reconciliation, ownership, and responsibility boundaries.
- [Polaris compatibility matrix](compatibility.md) for tested Polaris releases and API capabilities.
- Browse the [custom resource reference](reference/index.md) for every supported resource kind.
- Read the [developer guide](development.md) for repository structure, code generation, and validation workflows.
- Review the [Helm chart README](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/charts/polaris-kubernetes-operator/README.md) for configuration values and CRD lifecycle details.
