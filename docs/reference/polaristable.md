# PolarisTable

`PolarisTable` observes or registers an existing Iceberg table's metadata location in Polaris.
It does not create or manage the table's data or Iceberg metadata commits.

## API

- API version: `polaris.apache.org/v1alpha1`
- Kind: `PolarisTable`
- Scope: Namespaced

## Fields

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `spec.catalogRef` | `string` | Yes | Name of the `PolarisCatalog`; must be non-empty and in the same Kubernetes namespace. |
| `spec.namespace` | `array` of `string` | Yes | Ordered Polaris namespace path; contains 1–32 non-empty strings. |
| `spec.tableName` | `string` | Yes | Polaris table identifier; must be non-empty. |
| `spec.metadataLocation` | `string` | No | Existing Iceberg metadata file location used to register an absent table. Required when `ownershipMode` is `Enforce`. |
| `spec.ownershipMode` | `string` | No | Controls whether the operator only observes or may register the table. Defaults to `Observe`; valid values are `Observe`, `Adopt`, and `Enforce`. |
| `spec.deletionPolicy` | `string` | No | Remote cleanup policy. Defaults to `Orphan`; valid values are `Orphan`, `Unregister`, and `Delete`. Non-`Orphan` values require `Enforce`. |

`Unregister` removes the catalog registration without deleting table files.
`Delete` requests remote table deletion.

### Status

The `Ready` condition indicates that the table registration was observed successfully.
The `Drifted` condition and `driftedFields` report a mismatch in `metadataLocation` when one is specified.
Status records the remote catalog, namespace, table name, observed metadata location, observed generation, and last successful observation.
All fields in this status schema are optional.

| Field | Type | Description |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; `Ready` reports registration observation, and `Drifted` reports a specified `metadataLocation` mismatch. |
| `observedGeneration` | `integer` (`int64`) | Latest resource generation reconciled by the controller. |
| `remoteCatalogName` | `string` | Recorded Polaris catalog identity. |
| `remoteNamespace` | `array` of strings | Recorded Polaris namespace path. |
| `remoteTableName` | `string` | Recorded Polaris table name. |
| `remoteMetadataLocation` | `string` | Observed Iceberg metadata file location in Polaris. |
| `driftedFields` | `array` of strings | Registration fields differing from the desired state, currently `metadataLocation` when specified. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful observation. |

## Reconciliation behavior and limits

The controller requires a Ready referenced catalog and its Ready connection.
`Observe` and `Adopt` read an existing Polaris registration but do not register an absent table; `Enforce` registers an absent table using `metadataLocation`.
Enforce mode only registers a missing table and never overwrites an existing registration.
After the remote identity is recorded in `Adopt` or `Enforce`, the catalog, namespace, or table identity cannot be changed.
A specified metadata location is checked and reported as drift if Polaris reports a different location; it does not modify an existing registration.

The default deletion policy, `Orphan`, leaves the registration in Polaris.
`Unregister` and `Delete` are honored only in `Enforce` mode.
The Polaris table engine remains responsible for Iceberg metadata commits; this resource manages the Polaris registration, not the table contents.

## Deletion and finalization

The defaults, `ownershipMode: Observe` and `deletionPolicy: Orphan`, leave the remote table registration unchanged when this resource is deleted.
`ownershipMode: Enforce` with `deletionPolicy: Orphan` also leaves the registration unchanged.
With `ownershipMode: Enforce`, set `deletionPolicy: Unregister` to remove the table from Polaris without deleting its data files, or `deletionPolicy: Delete` to ask Polaris to delete the table.
The `polaris.apache.org/table-protection` finalizer is used for `Unregister` and `Delete` so cleanup can complete before Kubernetes removes the resource.
A remote `NotFound` response counts as successful cleanup; other cleanup errors retain the finalizer and keep the resource in `Terminating`.

## Example

This example expects the Iceberg table and metadata file to already exist at the supplied location.

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisTable
metadata:
  name: transactions
  namespace: polaris-system
spec:
  catalogRef: warehouse
  namespace:
    - finance
    - reporting
  tableName: transactions-2025
  metadataLocation: s3://example-warehouse/data/finance/reporting/transactions-2025/metadata/v1.metadata.json
  ownershipMode: Enforce
```

## Examples

- [Iceberg table registration](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/data-plane/table.yaml)
