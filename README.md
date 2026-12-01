# Apache Polaris Kubernetes Operator

This project is a Kubebuilder-based Go operator for managing Apache Polaris through its Management Service and Catalog Service APIs.

The operator manages `PolarisConnection`, `PolarisCatalog`, `PolarisNamespace`, `PolarisPrincipal`, `PolarisPrincipalRole`, `PolarisPrincipalRoleBinding`, `PolarisCatalogRole`, `PolarisCatalogRoleBinding`, `PolarisCatalogRoleGrant`, `PolarisPolicy`, `PolarisPolicyBinding`, `PolarisTable`, `PolarisView`, and `PolarisGenericTable` resources through Polaris' authenticated APIs.

The operator does not write directly to the Polaris metastore.

## Project status

Connection, catalog, governance, policy, namespace, table, view, and generic-table reconciliation are implemented.
All 14 custom-resource controllers are implemented.
Semantic models and shares are not currently managed by the operator.
PolarisTable, PolarisView, and PolarisGenericTable manage Polaris catalog registrations only; they do not manage underlying data or Iceberg metadata commits.

## Prerequisites

- Use mise 2026.11.15 or newer; the project CI pins 2026.11.15.
- Go 1.26.5, Just 1.42.4, Helm 4.3.2, Kind 0.33.0, kubectl 1.37.0, Kustomize 5.8.1, K9s 0.51.0, uv 0.13.10, and Zensical 0.1.4 are pinned in `mise.toml`.
- Docker Engine or another Docker-compatible container runtime is needed to build images and run the Kind-backed suite.
- A Polaris endpoint is needed only for live acceptance; the Kind E2E suite uses an in-cluster mock Polaris API.

Install the pinned tools with:

```sh
mise install
```

`controller-gen` and `setup-envtest` are Go tools pinned in `tools/go.mod` and invoked through the project recipes.

## Development

Generate Go code and Kubernetes manifests:

```sh
mise exec -C . -- just manifests generate
```

Run formatting, static checks, and tests:

```sh
mise exec -C . -- just fmt lint test
```

Build the operator:

```sh
mise exec -C . -- just build
```

The `just test` recipe downloads the envtest binaries required by controller-runtime.
It enforces a 30% repository-wide statement coverage minimum; `just coverage-check` checks the existing `cover.out` profile, and `just coverage-report` writes `coverage.html` for manual opening.

Run the Kind-backed end-to-end suite:

```sh
mise exec -C . -- just test-e2e
```

The `test-e2e` recipe creates the isolated `polaris-kubernetes-operator-test-e2e` Kind cluster, builds and loads the manager image, smoke-installs the Helm chart, validates examples against the installed CRD schemas using server-side dry run, checks manager metrics, and reconciles connection and catalog resources against an in-cluster mock Polaris API.
It deletes the cluster on exit.

## Documentation

User documentation is in `docs/` and is built with Zensical, pinned in `mise.toml`.
Build the site from the repository root with:

```sh
mise exec -C . -- just docs
```

The generated site is written to `site/`.
Preview it locally with:

```sh
mise exec -C . -- just docs-serve
```

The preview server listens at `http://localhost:8000`.
The `docs-pkgsite` recipe serves Go package documentation separately.

## Releasing

Pull-request CI checks every non-merge commit header against `<type>[optional scope][!]: <description>`.
Use Conventional Commits on the default branch: `feat:` creates a minor release, `fix:` creates a patch release, and a `!` breaking-change marker creates a major release.
Release Please opens or updates a release PR with the version and changelog changes.
Review and merge that PR to create the `vX.Y.Z` tag and GitHub Release; the tag triggers validation and publication of the container image and Helm chart.

The workflow runs automatically on default-branch pushes.
To run it manually with GitHub CLI:

```sh
gh workflow run release-please.yml \
  --ref "$(gh repo view --json defaultBranchRef --jq '.defaultBranchRef.name')"
```

Then review the Release Please PR and merge it, for example with `gh pr merge <number> --squash`.
No `just` release recipe is needed; Release Please runs in GitHub Actions, and GitHub CLI only dispatches the workflow or merges its PR.

Set the repository Actions secret `RELEASE_PLEASE_TOKEN` to a token with `contents: write`, `issues: write`, and `pull requests: write`.
Release Please uses it to create the PR, tag, and GitHub Release; using a separate token also allows the tag push to start the existing artifact publishing workflow.

## GitHub repository settings

`.github/repository-settings.yml` declares repository settings, the `release` environment, and an active ruleset for `main`.
The ruleset requires pull requests and allows only squash merges.
It requires one approving review and successful tests, lint, E2E, artifact and commit-message checks.
Review threads must be resolved, history must be linear, and branch deletion and force pushes are blocked.
The repository-admin bypass permits administrators to bypass the ruleset through a pull request; it applies to all repository administrators, not only `crflynn`.
The `apply-settings.yml` workflow previews manifest changes on pull requests and applies the trusted default-branch version after a push to `main`.

Renovate is configured in `renovate.json5` to use Conventional Commit type `chore` for all PR titles and commits.
It checks for updates Saturday and Sunday (UTC), pins GitHub Actions to commit SHAs, and automerges minor and patch updates only during the weekend window after required checks pass.
Renovate performs the merge itself rather than using GitHub's native auto-merge.

The Renovate GitHub App (ID 2740) has pull-request-only bypass access to the `main` ruleset.
It can bypass any rule for its PRs, including required reviews and status checks, but it cannot push directly to `main`.
Renovate's configured automerge policy still waits for checks and limits automatic merges to minor and patch updates during the weekend window.
The Dependency Dashboard is enabled.

The configuration has strict CI validation on pull requests and pushes to `main` when `renovate.json5` changes.

Run the strict Renovate config validator locally with `mise exec -C . -- just renovate-config-validate`.

The `labels` section manages declared repository labels and leaves omitted labels unchanged; set `state: absent` to delete a label.
`.github/labeler.yml` maps changed files to documentation, dependency, and project labels.
Its workflow uses `pull_request_target` without checking out or running pull-request code, and grants its token only `contents: read` and `pull-requests: write`.
The repository must have an applicable GitHub Actions event policy that allows `pull_request_target` before GitHub enforces its default blocking policy.
The settings workflow checks out pull-request content only to read the manifest; it does not run pull-request code.
Its fork checkout opts in to `allow-unsafe-pr-checkout` because the checkout is data-only and the pinned settings action runs trusted code from the base revision.
Both workflows require the `pull_request_target` event; do not add pull-request actions or scripts that execute checked-out content.

## Stale pull requests and branches

`.github/workflows/stale.yml` runs every Sunday at 02:17 UTC.
It marks pull requests inactive for 60 days with the managed `stale` label.
It closes them after a further 60 inactive days and deletes their source branches.
The `stale-exempt` label excludes a pull request from this lifecycle; Renovate adds it to its pull requests, and Release Please adds it to newly opened release PRs.
Standalone branches inactive for 60 days appear in the workflow run summary.
The managed branch cleanup action deletes branches inactive for at least 120 days only when they have no open pull request and are not protected.
Manual workflow dispatch runs in dry-run mode.

## Acceptance testing

### Local Kind cluster

Create the local acceptance environment with:

```sh
mise install
mise exec -C . -- just acceptance-up
```

The command creates or reuses the `polaris-kubernetes-operator-acceptance` Kind cluster and selects its kubeconfig context.
It installs the official Apache Polaris Helm chart (1.9.1) in `polaris`, the CloudNativePG operator chart (0.29.2) in `cnpg-system` with one PostgreSQL instance in `polaris`, and the RustFS Helm chart (1.0.7) in `rustfs-system`.
The operator stays in `polaris-system`; acceptance resources and bootstrap Jobs use `polaris-acceptance`.
It creates local credentials, uploads Iceberg metadata fixtures to RustFS, bootstraps the `POLARIS` realm, and waits for every acceptance resource to become Ready.

The acceptance fixtures cover every operator custom resource kind: `PolarisConnection`, `PolarisCatalog`, `PolarisNamespace`, `PolarisPrincipal`, `PolarisPrincipalRole`, `PolarisPrincipalRoleBinding`, `PolarisCatalogRole`, `PolarisCatalogRoleBinding`, `PolarisCatalogRoleGrant`, `PolarisPolicy`, `PolarisPolicyBinding`, `PolarisGenericTable`, `PolarisTable`, and `PolarisView`.
The connection opts into the beta Generic Table API, and RustFS bootstrap uploads Iceberg table and view metadata fixtures.

For targeted runs, use the phase recipes: `acceptance-cluster`, `acceptance-secrets`, `acceptance-database`, `acceptance-storage`, `acceptance-polaris`, and `acceptance-operator`.
Each runs only its own phase, so its prerequisites must already be ready.
`acceptance-up` runs all phases in order: cluster, secrets, database, storage, Polaris, and operator.

The setup is for local testing only and enables HTTP between cluster services.
`polaris-admin` is in `polaris-acceptance`.
RustFS credentials are copied to `polaris-acceptance`, `polaris`, and `rustfs-system`; the CNPG-generated `polaris-postgres-app` Secret stays in `polaris` and is copied to `polaris-acceptance` for the bootstrap Job.

Inspect operator resources with `kubectl get -f test/acceptance/config/polaris-resources.yaml -n polaris-acceptance -o wide` or inspect the connection and catalog with `kubectl get polarisconnections,polariscatalogs -n polaris-acceptance`.
Polaris APIs use port 8181; port 8182 is for health and metrics.
Run each port-forward command in a separate terminal when you need access from the host:

```sh
mise exec -C . -- kubectl port-forward -n polaris svc/polaris 8181:8181
mise exec -C . -- kubectl port-forward -n polaris svc/polaris-mgmt 8182:8182
mise exec -C . -- kubectl port-forward -n rustfs-system svc/rustfs-svc 9000:9000 9001:9001
```
### Direct Polaris API queries

After `acceptance-up`, run `acceptance-query` to open a temporary port-forward, read the admin credentials from `polaris-acceptance`, and print the authenticated API responses for all acceptance resources:

```sh
mise exec -C . -- just acceptance-query
```

The command uses `http://127.0.0.1:18181` for the temporary port-forward.
Set `ACCEPTANCE_POLARIS_API_PORT` to change the local port.
The `test/acceptance/query` executable itself defaults to the in-cluster URL `http://polaris.polaris.svc.cluster.local:8181`; use `--url` or `POLARIS_URL` when running it directly from the host.

Delete the local cluster and its test credentials with:

```sh
mise exec -C . -- just acceptance-down
```

Set `ACCEPTANCE_KIND_CLUSTER` to use a different cluster name.
Set `ACCEPTANCE_IMAGE`, `ACCEPTANCE_IMAGE_REPOSITORY`, and `ACCEPTANCE_IMAGE_TAG` together to change the local operator image.
Polaris, CloudNativePG, and RustFS chart versions are pinned in `justfiles/acceptance.just`.

### Existing cluster

Confirm `kubectl config current-context` points to the intended cluster before installation.
Install the chart using the instructions below, create the referenced Polaris Secret and a configured `PolarisConnection`, then inspect its status with `kubectl get polarisconnections -A` or run `mise exec -C . -- k9s` to inspect the active cluster.
The k9s context comes from the current kubeconfig.

## Install the operator with Helm

The chart installs the operator and its CRDs; it does not install the Polaris server.
Point the operator at an existing Polaris endpoint by creating a `PolarisConnection`.

Set `OWNER` to the GitHub account that owns the published OCI packages before running the command.

```sh
helm install polaris-operator ./charts/polaris-kubernetes-operator \
  --namespace polaris-system --create-namespace \
  --set image.repository=ghcr.io/${OWNER}/polaris-kubernetes-operator \
  --set image.tag=0.1.2 \
  --set-string 'allowedHosts[0]=polaris.example.com'
```

The chart and CRD lifecycle, configurable values, and packaging instructions are documented in [`charts/polaris-kubernetes-operator/README.md`](charts/polaris-kubernetes-operator/README.md).

## Resource examples

Connection, catalog, data-plane, governance, and policy manifests are in [`examples/`](examples/README.md).
The examples use Secret references rather than embedding credentials and document their prerequisites and apply order.

## PolarisConnection

`PolarisConnection` is namespaced and references credentials in Secrets in the same namespace.

Client-credential authentication requires:

- `spec.managementURL`.
- `spec.tokenURL`.
- `spec.auth.clientCredentials.secretRef`.
- Secret keys named `client-id` and `client-secret`, unless overridden.

Bearer-token authentication can be used with `spec.auth.bearerTokenSecretRef`.

The optional `spec.catalogURL` enables a second readiness check against `/v1/config`.

`spec.realm` selects the request realm.
`spec.realmHeader` controls the client header name and defaults to `Polaris-Realm`.
The controller sends it on OAuth token and authenticated API requests.
Polaris 1.8's official Helm chart configures the valid realm list and whether the header is required, but does not document a setting to rename it.
A custom name requires a compatible server resolver or proxy.

The controller reads the server's `namespace-separator` from `/v1/config` and reports the decoded value in `status.namespaceSeparator`.

Polaris generic tables are beta and are not advertised in `/v1/config`'s endpoint list.
They are disabled by default; set `spec.enableBetaGenericTables: true` only after confirming that the target Polaris server exposes this API.

Custom CA bundles are supported through `spec.tls.caSecretRef`.

The controller never writes credentials or access tokens into status, logs, events, or Polaris properties.

The Helm chart's `allowedHosts` optionally restricts exact destination authorities that can receive Polaris credentials.
When empty (the default), any HTTPS Polaris endpoint is accepted; configure entries to restrict outbound hosts.
Include the Polaris API host and any separate OAuth token host.
`allowInsecureHTTP` is an explicit opt-in for isolated development environments.
Non-Helm deployments can set `POLARIS_ALLOWED_HOSTS` to restrict destination hosts and should set `POLARIS_ALLOW_INSECURE_HTTP` only when necessary.

Namespace scope is configurable through `namespaceScope`, `watchNamespaces`, and `watchNamespaceSelector` in the Helm chart, or through `NAMESPACE_SCOPE`, `WATCH_NAMESPACE`, and `WATCH_NAMESPACE_SELECTOR` environment variables.
The selector is evaluated at startup; restart the operator after namespace label changes.
For non-Helm installs, scope the manager's RBAC with RoleBindings in only the selected namespaces.
Namespace selectors also require `get` and `list` on Namespace resources.
Namespace scoping limits which namespaces the operator can access.
It does not restrict outbound Polaris hosts unless an endpoint host allowlist is configured or restrict who can create `PolarisConnection` resources.

Example:

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisConnection
metadata:
  name: polaris
  namespace: polaris-system
spec:
  managementURL: https://polaris.example.com/api/management/v1
  catalogURL: https://polaris.example.com/api/catalog
  tokenURL: https://polaris.example.com/api/catalog/v1/oauth/tokens
  realm: POLARIS
  auth:
    clientCredentials:
      secretRef:
        name: polaris-admin
```

Create the referenced Secret as described in [Before applying](examples/README.md#before-applying).

## PolarisCatalog

`PolarisCatalog` is namespaced and references a `PolarisConnection` in the same namespace.
It manages internal catalogs and external catalogs using Polaris' experimental connection configuration API.

External connections support `ICEBERG_REST`, `HADOOP`, `HIVE`, and `BIGQUERY`.
For BigQuery, set `externalCatalog.properties` keys `gcp.bigquery.project-id` and `warehouse`.
Iceberg REST, Hadoop, and Hive connections require `uri`; Hadoop ignores its value but requires a valid `file`, `http`, or `https` URL, while Hive uses a Thrift endpoint.
BigQuery can omit `uri`; Polaris defaults it to `https://bigquery.googleapis.com`.
Hadoop, Hive, and BigQuery connections require `IMPLICIT` authentication; other authentication methods apply only to Iceberg REST.

External authentication supports `OAUTH`, `BEARER`, `SIGV4`, `GCP`, and `IMPLICIT`.
OAuth and bearer credentials use same-namespace Secret references; the default OAuth Secret keys are `client-id` and `client-secret`.
SigV4 parameters are declared under `authentication.sigV4`; GCP and implicit authentication use the Polaris server's configured identity or environment.
Polaris does not support updating external catalog connection authentication through `UpdateCatalog`.
Changes to connection configuration or referenced Secret revisions set `Ready=False`; delete and recreate the catalog to apply them.

`spec.properties` must include `default-base-location`.
Do not put credentials or tokens in catalog properties.

`spec.storageConfigInfo` accepts provider configuration for S3, Azure, and GCS as well as common `allowedLocations` and `storageName` values.
S3 fields include endpoints, STS/KMS behavior, role and external IDs, encryption/decryption keys, region, path-style access, and credential-vending mechanism.
Azure fields include tenant and application settings, consent URL, and hierarchical-namespace mode; GCS supports a service-account setting.
Keep storage credentials in Polaris server configuration and do not put keys or tokens in the custom resource.

Deleting a `PolarisCatalog` deletes the remote catalog.
Polaris only allows deletion when the catalog is empty; a failed remote delete keeps the Kubernetes finalizer and reports `Ready=False`.

Samples: `config/samples/polaris_v1alpha1_polariscatalog.yaml` and `config/samples/polaris_v1alpha1_polariscatalog_external.yaml`.

## PolarisNamespace

`PolarisNamespace` models an ordered namespace path under a `PolarisCatalog`, such as `[analytics, curated]`.
It is namespaced and the catalog reference must resolve in the same Kubernetes namespace.

`ownershipMode` defaults to `Observe`.
The controller requires the namespace to exist, reports property drift, and never mutates or deletes it.
`Adopt` also requires the namespace to exist.
The first reconcile records its identity without mutation; later, the controller may reconcile the explicitly managed property keys.
`Enforce` creates a missing namespace and reconciles those properties.

Namespace property updates are key-scoped.
Keys in `spec.properties` are managed; keys previously managed by the resource are removed when omitted later.
Other Polaris-managed or externally set keys are preserved.

Remote deletion is orphaned by default.
Set `ownershipMode: Enforce` and `deletionPolicy: Delete` to request deletion.
Polaris rejects deletion of a non-empty namespace, and the finalizer remains until deletion succeeds.
This does not cascade to child namespaces or catalog content.

The connection controller reads the configured `namespace-separator` from Polaris `/v1/config` and records the decoded value in `PolarisConnection.status.namespaceSeparator`.
The namespace client uses it to encode nested namespace paths.

Sample: `config/samples/polaris_v1alpha1_polarisnamespace.yaml`.

## PolarisTable

`PolarisTable` observes or registers an Iceberg table at an existing namespace path.
It does not create object-store files, write Iceberg metadata, or reconcile table commits; those remain the responsibility of the table engine.

`ownershipMode` defaults to `Observe`.
`Observe` and `Adopt` require the table to exist and never mutate it.
`Enforce` requires `metadataLocation` and registers that existing metadata file only when the table is absent.
It never enables Polaris' registration `overwrite` option.
A later metadata-location difference is reported as drift rather than committed over an engine change.

Deletion is orphaned by default.
With `ownershipMode: Enforce`, `deletionPolicy: Unregister` detaches the registration while preserving metadata and data files.
`deletionPolicy: Delete` drops the Polaris table registration and does not guarantee file cleanup.
Both actions use a finalizer.

Sample: `config/samples/polaris_v1alpha1_polaristable.yaml`.
The referenced metadata file must already exist and be readable by Polaris.

## PolarisView

`PolarisView` follows the same observe/adopt/register contract as `PolarisTable`.
`Enforce` registers a supplied existing `metadataLocation` only when absent.
No mode rewrites view metadata or reconciles view-engine commits.
Metadata-location drift is reported without mutation.

View deletion is orphaned by default.
`deletionPolicy: Delete` with `ownershipMode: Enforce` explicitly drops the Polaris view registration through a finalizer.
The reviewed Polaris API has no view-unregister operation.

Sample: `config/samples/polaris_v1alpha1_polarisview.yaml`.

## PolarisGenericTable

Polaris 1.8 marks Generic Tables beta.
`PolarisConnection.spec.enableBetaGenericTables` is an explicit opt-in because the API is not advertised in `/v1/config`.
The operator does not infer server support from an endpoint probe.

`PolarisGenericTable` observes or creates a Polaris-native generic table.
`Observe` and `Adopt` require an existing object and never mutate it.
`Enforce` creates an absent object, but cannot update an existing one: Polaris exposes no update operation.
Field differences are reported as drift rather than repaired by drop-and-create.

Deletion is orphaned by default.
`deletionPolicy: Delete` with `ownershipMode: Enforce` explicitly removes the Polaris catalog entry through a finalizer.
Polaris does not guarantee that this deletes backing files.

Sample: `config/samples/polaris_v1alpha1_polarisgenerictable.yaml`.

## Principals

`PolarisPrincipal` creates and manages a Polaris principal through the management API.
It writes the one-time client ID and secret returned by Polaris to a controller-owned, same-namespace Kubernetes Secret using the `client-id` and `client-secret` keys.
Credential values are not stored in the custom resource status.

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisPrincipal
metadata:
  name: analytics-reader
  namespace: default
spec:
  connectionRef: polaris
  principalName: analytics-reader
  properties:
    description: Read-only analytics identity
  credentialsSecretName: analytics-reader-credentials
  credentialsSecretTemplate:
    metadata:
      annotations:
        reflector.v1.k8s.emberstack.com/reflection-allowed: "true"
        reflector.v1.k8s.emberstack.com/reflection-allowed-namespaces: analytics
```

Routine reconciliation never rotates credentials.
To rotate them explicitly, set `spec.credentialRotationRequestID` to a positive integer greater than the last attempted request ID, for example `1`, then increase it for every subsequent rotation.
The ID is recorded before the non-idempotent Polaris rotation request.
If the request or Secret write fails, use a new higher ID to retry.
Deleting the credentials Secret does not trigger rotation; restore it from a secure backup or request an explicit rotation.

`spec.credentialsSecretTemplate.metadata` optionally supplies labels and annotations for that Secret.
The controller reconciles keys specified by the template, removes previously managed keys when they are omitted, and preserves other Secret metadata.
The Secret name, namespace, data, and owner reference remain controller-managed.

For EmberStack Reflector, set `reflection-allowed` and an explicit `reflection-allowed-namespaces` annotation in the template.
The source Secret is copied only if Reflector automatic mirroring is configured; otherwise, create mirror Secrets with Reflector's `reflects` annotation.
Treat reflection permissions as permission to distribute the credentials to those namespaces.
An empty allowed-namespace value permits all namespaces.

Deleting a `PolarisPrincipal` deletes the remote Polaris principal.
Treat this resource as destructive and protect it with the same controls used for other identity resources.

## Principal roles

`PolarisPrincipalRole` manages a Polaris role definition and its non-secret properties.
`PolarisPrincipalRoleBinding` assigns a principal to that role.
It does not manage role definitions.

The optional `spec.federated` field is set at creation.
Polaris does not support changing it later, so a mismatch against an existing role is reported as `Ready=False` rather than silently changing its identity configuration.
Deleting this resource deletes the remote role.
Remove principal assignments first if Polaris rejects deleting an assigned role.

Sample: `config/samples/polaris_v1alpha1_polarisprincipalrole.yaml`.

## Catalog roles

`PolarisCatalogRole` manages role properties within a referenced `PolarisCatalog`.
The controller records the remote catalog, connection, and role names in status before creating the role so later identity changes cannot silently orphan it.
Deleting a catalog role deletes its associated grants in Polaris.
Remove role assignments first if Polaris rejects deleting an assigned role.

The role must be deleted before its catalog.
If the referenced catalog changes its Polaris name or connection, reconciliation reports `Ready=False`; restore the recorded identity to continue managing or deleting the role.

Sample: `config/samples/polaris_v1alpha1_polariscatalogrole.yaml`.

## Principal role bindings

`PolarisPrincipalRoleBinding` manages one principal-to-principal-role assignment.
Both references must resolve in the same namespace and use the same `PolarisConnection`.
The controller checks Polaris membership before assigning, so routine resync does not issue duplicate PUTs.
Deleting the binding revokes the remote assignment; the principal and role resources are not deleted.

The binding records the remote principal, role, and connection identities in status before changing membership.
Restore those referenced identities if they change after the assignment is recorded.

Sample: `config/samples/polaris_v1alpha1_polarisprincipalrolebinding.yaml`.

## Catalog role bindings

`PolarisCatalogRoleBinding` assigns one catalog role to one principal role.
Both role resources must be Ready and use the same `PolarisConnection`.
Reconciliation checks the Polaris assignment set before issuing a PUT; deleting the binding revokes only that assignment.

The binding records the referenced role names, catalog name, and connection in status before changing Polaris.
Restore those identities if a referenced role changes.
Delete bindings before deleting the role resources.

Sample: `config/samples/polaris_v1alpha1_polariscatalogrolebinding.yaml`.

## Catalog role grants

`PolarisCatalogRoleGrant` manages one privilege on a catalog, namespace, table, view, or policy.
Its referenced `PolarisCatalogRole` must be Ready.
Privilege names are passed through to Polaris, which validates support for the target resource and server version.
Semantic-model grants remain unavailable until their beta API can be version-gated.

Namespace targets use an ordered `namespace` array, for example `[database, schema]`.
Table, view, and policy grants also require their matching name field.
A grant's identity is immutable; delete and recreate the resource to target a different securable or privilege.

Deleting a grant revokes only that grant by default.
Set `spec.cascade: true` only when Polaris should also revoke grants on subresources.
This is an explicit destructive choice and applies when this resource is deleted.

Sample: `config/samples/polaris_v1alpha1_polariscatalogrolegrant.yaml`.

## Policies

`PolarisPolicy` manages a policy stored under an existing Polaris catalog namespace.
Its referenced `PolarisCatalog` must be Ready, and its `PolarisConnection` must configure `catalogURL` with a Polaris server that supports the policy API.
Polaris validates `spec.content` according to the selected `spec.type`.
The type and remote identity are immutable; description and content updates use Polaris' `current-policy-version` optimistic-concurrency contract.
The current remote version is reported in `status.policyVersion`.

`PolarisPolicyBinding` manages one policy attachment.
`targetType` is `catalog`, `namespace`, or `table-like`; table and view attachments both use `table-like` with the target name appended to the ordered `namespace` path.
Updating `parameters` replaces the mapping parameters.
Binding identity is immutable, and deleting a binding detaches only that mapping.

Delete all `PolarisPolicyBinding` resources before deleting their policy.
`spec.detachAllOnDelete: true` explicitly asks Polaris to remove any remaining remote mappings, including mappings not represented by Kubernetes resources.

Samples: `config/samples/polaris_v1alpha1_polarispolicy.yaml` and `config/samples/polaris_v1alpha1_polarispolicybinding.yaml`.

