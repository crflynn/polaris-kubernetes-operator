# Upgrade the operator

This guide upgrades an existing Helm release of the operator.
The operator release does not upgrade the Apache Polaris server.

## Before you upgrade

Review the target release notes and the [project changelog](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/CHANGELOG.md) for API or behavior changes.
Back up custom resources before applying a CRD change that requires migration or removes fields.

The release workflow publishes the Helm chart and container image from the same `vX.Y.Z` Git tag.
Use the matching `X.Y.Z` version for the chart and image.

Set the release name and namespace to the values used by your installation.
Set `OWNER` to the GitHub account that owns the published chart and image.

```sh
export OWNER=your-github-owner
export VERSION=0.2.0
export RELEASE=polaris-operator
export NAMESPACE=polaris-system

CHART="oci://ghcr.io/${OWNER}/charts/polaris-kubernetes-operator"
CRDS_FILE="${TMPDIR:-/tmp}/polaris-kubernetes-operator-crds-${VERSION}.yaml"
```

Replace `0.2.0` with the target release version.

## CRD changes between releases

Compared with v0.1.2, v0.2.0 adds three optional fields to `PolarisCatalog.spec.storageConfigInfo`: `endpoint`, `pathStyleAccess`, and `region`.
No CRD fields were removed or changed, so this update does not require migration of existing custom resources.
For other source and target versions, review the CRD diff and release notes before applying the target schemas.

## Apply the target CRDs

The chart installs CRDs during an initial install, but Helm does not upgrade or delete CRDs.
Apply the target release's CRDs before upgrading the operator deployment.

Download the CRDs from the version-pinned chart and review the changes:

```sh
helm show crds "$CHART" --version "$VERSION" > "$CRDS_FILE"
kubectl diff -f "$CRDS_FILE"
```

`kubectl diff` exits with status `1` when it finds differences.
Review the diff and the release notes before continuing, especially when a schema change removes or changes fields.

Apply the CRDs and wait for them to become established before upgrading the operator:

```sh
kubectl apply -f "$CRDS_FILE"
kubectl wait --for=condition=Established --timeout=60s -f "$CRDS_FILE"
```

Do not delete CRDs as part of a routine upgrade.
Deleting a CRD also deletes the custom resources stored under that API.

## Upgrade the Helm release

Use the same release name and namespace as the existing installation.
Reapply the values file and command-line overrides used by the existing release so the upgrade preserves settings such as namespace scope, watched namespaces, and allowed Polaris hosts.

This example matches the published image version to the chart version and repeats the host setting from the [installation guide](install.md):

```sh
helm upgrade "$RELEASE" "$CHART" \
  --version "$VERSION" \
  --namespace "$NAMESPACE" \
  --set "image.repository=ghcr.io/${OWNER}/polaris-kubernetes-operator" \
  --set "image.tag=${VERSION}" \
  --set-string 'allowedHosts[0]=polaris.example.com'
```

If the installation uses a values file, pass that file with `--values path/to/values.yaml` and retain its current configuration.
The command above does not install a new release if `RELEASE` is not already installed.

## Verify the upgrade

Check the Helm release and wait for the operator deployment to become ready:

```sh
helm status "$RELEASE" --namespace "$NAMESPACE"
kubectl rollout status deployment \
  --namespace "$NAMESPACE" \
  --selector "app.kubernetes.io/instance=$RELEASE" \
  --timeout=5m
```

Check the operator pods:

```sh
kubectl get pods --namespace "$NAMESPACE"
```

Check that existing connection and catalog resources still reconcile:

```sh
kubectl get polarisconnections,polariscatalogs --all-namespaces
```

## CRD and rollback notes

Helm does not roll back CRDs when rolling back a chart release.
A chart rollback can therefore leave the cluster with CRDs from the newer release.
Check the release notes and schema compatibility before rolling back the operator.

Uninstalling the Helm release leaves CRDs and custom resources in the cluster.
Keep the CRDs unless you intend to remove the API and all custom resources that use it.
