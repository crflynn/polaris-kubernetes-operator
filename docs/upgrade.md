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
```

Replace `0.2.0` with the target release version.
The upgrade script uses this version for both the chart and image.

The script requires Bash, Helm, and kubectl.
It uses the active Kubernetes context.

## CRD changes between releases

Compared with v0.1.2, v0.2.0 adds three optional fields to `PolarisCatalog.spec.storageConfigInfo`: `endpoint`, `pathStyleAccess`, and `region`.
No CRD fields were removed or changed, so this update does not require migration of existing custom resources.
For other source and target versions, review the CRD diff and release notes before applying the target schemas.

## Apply the target CRDs and upgrade

Helm installs CRDs during an initial install, but it does not upgrade or delete them.
The upgrade script downloads the version-pinned chart's CRDs, displays `kubectl diff`, applies them, waits for them to become established, and then upgrades the existing Helm release.

Run the script without `--yes` to preview the CRD diff without changing the cluster:

```sh
./hack/upgrade.sh "$OWNER" "$VERSION" "$RELEASE" "$NAMESPACE" \
  -- --set-string 'allowedHosts[0]=polaris.example.com'
```

Review the diff and release notes before applying target schemas, especially when a schema change removes or changes fields.
Back up custom resources before applying a CRD change that requires migration or removes fields.
`kubectl diff` status `1` means that it found differences; statuses above `1` stop the script.

After review, repeat the command with `--yes` to apply the CRDs and upgrade the operator:

```sh
./hack/upgrade.sh "$OWNER" "$VERSION" "$RELEASE" "$NAMESPACE" \
  --yes -- --set-string 'allowedHosts[0]=polaris.example.com'
```

Pass Helm upgrade options after `--`, such as `--values path/to/values.yaml`.
Repeat all values and overrides used by the current release so that settings such as namespace scope, watched namespaces, and allowed Polaris hosts remain configured.
The script clears `image.digest` so the version-matched image tag takes effect.
For immutable image pinning, pass the target release digest as a Helm override after `--`, for example `--set-string image.digest=sha256:<digest>`.
The script does not install a new release.
It uses Helm's `--wait` with a five-minute timeout by default; set `HELM_TIMEOUT` to change this value and `CRD_WAIT_TIMEOUT` to change the 60-second CRD establishment timeout.

Do not delete CRDs as part of a routine upgrade.
Deleting a CRD also deletes the custom resources stored under that API.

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
