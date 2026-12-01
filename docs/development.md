# Developer guide

This guide describes the source layout, generated files, and local validation commands for the operator.
Use the project-pinned tools from the repository root.

## Set up the toolchain

Install the versions pinned by mise:

```sh
mise install
```

Run project commands through mise so the selected tool versions are on `PATH`:

```sh
mise exec -C . -- just help
```

The End-to-End test and Kind-based acceptance environment require a Docker-compatible container runtime.
The unit and controller tests use `setup-envtest`, which the project recipes download when needed.

## Source layout

| Path | Purpose |
| --- | --- |
| `api/v1alpha1/` | Versioned Kubernetes API types and Kubebuilder markers for the custom resources. |
| `internal/controller/` | Controllers that reconcile the custom resources. |
| `internal/polaris/` | Polaris API client and endpoint handling used by controllers. |
| `cmd/operator/` | Manager startup, scheme registration, controller setup, and process flags. |
| `config/crd/bases/` | Generated CustomResourceDefinition manifests. |
| `config/rbac/` | Generated manager RBAC policy. |
| `charts/polaris-kubernetes-operator/crds/` | CRDs packaged with the Helm chart. |
| `config/samples/` | Kubebuilder sample manifests. |
| `examples/` | User-oriented resource examples and application order. |
| `justfiles/` | Build, generation, test, deployment, and documentation recipes. |

## Change an API type

Edit the relevant type and Kubebuilder markers in `api/v1alpha1/`.
Do not edit generated CRD YAML or `zz_generated.deepcopy.go` directly.

Run the generators and sync the chart CRDs:

```sh
mise exec -C . -- just generate
mise exec -C . -- just sync-chart-crds
```

`just generate` regenerates deep-copy methods.
`just sync-chart-crds` runs `controller-gen` and copies generated CRDs from `config/crd/bases/` into the Helm chart.
The generated RBAC manifests are written under `config/rbac/`.

Update affected examples and the corresponding [custom resource reference](reference/index.md).
Run the focused controller test while developing, then run the full project test command before submitting the change.

## Build, test, and lint

Build the manager binary with:

```sh
mise exec -C . -- just build
```

Run the unit and envtest-backed controller suite with:

```sh
mise exec -C . -- just test
```

This recipe regenerates manifests and code, formats Go files, runs `go vet`, tests the CRD upgrade script, installs the envtest Kubernetes assets, runs `go test ./...`, and enforces the 30% repository-wide statement-coverage minimum.
The first run downloads the envtest assets when they are not already present.
Run only the CRD upgrade script tests with `mise exec -C . -- just test-upgrade-script`.

Run static analysis with:

```sh
mise exec -C . -- just lint
```

Run the Kubernetes end-to-end suite with:

```sh
mise exec -C . -- just test-e2e
```

The E2E recipe uses the isolated `polaris-kubernetes-operator-test-e2e` Kind cluster and deletes it when the test process exits.
A Docker-compatible container runtime is required.

Validate the chart with:

```sh
mise exec -C . -- just helm-lint
mise exec -C . -- just helm-template
```

`just validate-examples` applies CRDs to the current Kubernetes context and then uses server-side dry run to validate the example manifests.
Check `kubectl config current-context` before running it; use a disposable cluster when you do not intend to modify an existing cluster.

## Local acceptance environment

The acceptance environment deploys Apache Polaris, PostgreSQL, CloudNativePG, RustFS, and the operator to a persistent Kind cluster.
It exercises the operator against a live Polaris API rather than the in-cluster API mock used by the E2E suite.

Create and prepare the acceptance cluster with:

```sh
mise exec -C . -- just acceptance-up
```

Remove it when finished:

```sh
mise exec -C . -- just acceptance-down
```

The cluster is not automatically deleted after acceptance commands.
Run `mise exec -C . -- just --list` to see the available acceptance recipes.

## Build and preview documentation

Build the Zensical site with:

```sh
mise exec -C . -- just docs
```

Preview the site with:

```sh
mise exec -C . -- just docs-serve
```

The preview server listens at `http://localhost:8000`.
The `docs-pkgsite` recipe serves Go package documentation separately.
