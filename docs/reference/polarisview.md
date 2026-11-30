# PolarisView

`PolarisView` observes or registers an existing Iceberg view's metadata location in Polaris.
It does not create or manage the view's metadata commits.

## API

- API version: `polaris.apache.org/v1alpha1`
- Kind: `PolarisView`
- Scope: Namespaced

## Fields

| Field | Required | Default or constraints | Description |
| --- | --- | --- | --- |
| `spec.catalogRef` | Yes | Non-empty; same Kubernetes namespace | Name of the `PolarisCatalog`. |
| `spec.namespace` | Yes | 1–32 non-empty strings | Ordered Polaris namespace path. |
| `spec.viewName` | Yes | Non-empty | Polaris view identifier. |
| `spec.metadataLocation` | No | Required for `ownershipMode: Enforce` | Existing Iceberg view metadata file location used to register an absent view. |
| `spec.ownershipMode` | No | `Observe`; `Observe`, `Adopt`, or `Enforce` | Controls whether the operator only observes or may register the view. |
| `spec.deletionPolicy` | No | `Orphan`; `Orphan` or `Delete` | Remote cleanup policy; `Delete` requires `Enforce`. |

### Status

The `Ready` condition indicates that the view registration was observed successfully.
The `Drifted` condition and `driftedFields` report a mismatch in `metadataLocation` when one is specified.
Status records the remote catalog, namespace, view name, observed metadata location, observed generation, and last successful observation.
All fields in this status schema are optional.

| Field | Schema type | Meaning |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; `Ready` reports registration observation, and `Drifted` reports a specified `metadataLocation` mismatch. |
| `observedGeneration` | `integer` (`int64`) | Latest resource generation reconciled by the controller. |
| `remoteCatalogName` | `string` | Recorded Polaris catalog identity. |
| `remoteNamespace` | `array` of strings | Recorded Polaris namespace path. |
| `remoteViewName` | `string` | Recorded Polaris view name. |
| `remoteMetadataLocation` | `string` | Observed Iceberg metadata file location in Polaris. |
| `driftedFields` | `array` of strings | Registration fields differing from the desired state, currently `metadataLocation` when specified. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful observation. |

## Reconciliation behavior and limits

The controller requires a Ready referenced catalog and its Ready connection.
`Observe` and `Adopt` read an existing Polaris registration but do not register an absent view; `Enforce` registers an absent view using `metadataLocation`.
Enforce mode registers only a missing view and does not overwrite an existing registration.
After the remote identity is recorded in `Adopt` or `Enforce`, the catalog, namespace, or view identity cannot be changed.
A specified metadata location is checked and reported as drift if Polaris reports a different location; it does not modify an existing registration.

The default deletion policy, `Orphan`, leaves the registration in Polaris.
`Delete` is honored only with `Enforce` and requests remote view deletion.
The view engine remains responsible for the view metadata; this resource manages the Polaris registration, not view contents.

## Deletion and finalization

The defaults, `ownershipMode: Observe` and `deletionPolicy: Orphan`, leave the remote view unchanged when this resource is deleted.
The controller deletes the remote view only with `ownershipMode: Enforce` and `deletionPolicy: Delete`.
The `polaris.apache.org/view-protection` finalizer remains until that remote deletion succeeds.
A remote `NotFound` response counts as successful cleanup; other delete errors retain the finalizer and keep the resource in `Terminating`.

## Example

This example expects the Iceberg view metadata file to already exist at the supplied location.

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisView
metadata:
  name: monthly-revenue
  namespace: polaris-system
spec:
  catalogRef: warehouse
  namespace:
    - finance
    - reporting
  viewName: monthly_revenue
  metadataLocation: s3://example-warehouse/data/finance/monthly-revenue/metadata/v1.metadata.json
  ownershipMode: Enforce
```

## Examples

- [Iceberg view registration](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/data-plane/view.yaml)
