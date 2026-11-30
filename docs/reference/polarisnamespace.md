# PolarisNamespace

`PolarisNamespace` observes or manages a nested namespace path inside a Polaris catalog.
Its `catalogRef` names a `PolarisCatalog` in the same Kubernetes namespace.

## API

- API version: `polaris.apache.org/v1alpha1`
- Kind: `PolarisNamespace`
- Scope: Namespaced

## Fields

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `spec.catalogRef` | `string` | Yes | Name of the `PolarisCatalog`; must be non-empty and in the same Kubernetes namespace. |
| `spec.namespace` | `array` of `string` | Yes | Ordered namespace path in Polaris; contains 1–32 non-empty strings. |
| `spec.ownershipMode` | `string` | No | Controls creation and property reconciliation. Defaults to `Observe`; valid values are `Observe`, `Adopt`, and `Enforce`. |
| `spec.deletionPolicy` | `string` | No | Remote namespace cleanup; defaults to `Orphan`, and accepts `Orphan` or `Delete`. `Delete` requires `Enforce`. |
| `spec.properties` | `map[string]string` | No | Polaris namespace properties managed by this resource. |

`Observe` reports differences without creating an absent namespace or reconciling property changes.
`Adopt` uses an existing namespace and begins managing the declared properties without creating an absent namespace.
`Enforce` creates an absent namespace and reconciles declared properties.
The controller manages keys present in `properties` or previously recorded as managed; it does not claim other remote property keys.

### Status

The `Ready` condition reports whether the namespace was observed or reconciled successfully.
The `Drifted` condition and `driftedFields` identify differences in managed properties.
Status records the remote catalog and namespace identity, managed property keys, observed generation, and last successful reconciliation time.
All fields in this status schema are optional.

| Field | Type | Description |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; `Ready` reports namespace reconciliation, and `Drifted` reports differences in managed properties. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled by the controller. |
| `remoteCatalogName` | `string` | Immutable Polaris catalog identity recorded for this resource. |
| `remoteNamespace` | `array` of strings | Immutable remote Polaris namespace path. |
| `managedPropertyKeys` | `array` of strings | Property keys owned by this resource. |
| `driftedFields` | `array` of strings | Managed property fields that differ from Polaris. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful remote observation or mutation. |

## Reconciliation behavior and limits

The controller requires a Ready referenced catalog and its Ready connection.
It reads the remote namespace by catalog and ordered path, and creates it only in `Enforce` mode.
After status records the remote identity, changing `catalogRef` or the namespace path is rejected.
In `Observe`, property differences are reported; in `Adopt` and `Enforce`, desired managed properties are added or updated and previously managed keys removed when omitted from the spec.
If Polaris does not report namespace properties, changes to managed properties cannot be reconciled safely.

The default deletion policy is `Orphan`, which leaves the remote namespace in place.
`Delete` is allowed only with `Enforce`; deletion is attempted when the Kubernetes resource is removed.
Polaris may reject deleting a non-empty namespace, in which case the resource remains in deletion handling and reports `NamespaceNotEmpty`.

## Deletion and finalization

The defaults, `ownershipMode: Observe` and `deletionPolicy: Orphan`, leave the remote namespace unchanged when this resource is deleted.
Set `ownershipMode: Enforce` and `deletionPolicy: Delete` to delete the remote namespace.
The `polaris.apache.org/namespace-cleanup` finalizer remains while deletion is pending.
A remote `NotFound` response counts as successful cleanup.
If Polaris reports that the namespace is not empty, the resource remains in `Terminating` with `Ready=False` and reason `NamespaceNotEmpty` until its contents are removed.

## Example

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisNamespace
metadata:
  name: finance-reporting
  namespace: polaris-system
spec:
  catalogRef: warehouse
  namespace:
    - finance
    - reporting
  ownershipMode: Enforce
  properties:
    owner: finance-analytics
```

## Examples

- [Single-level namespace](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/data-plane/namespace.yaml)
- [Nested namespace](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/data-plane/nested-namespace.yaml)
