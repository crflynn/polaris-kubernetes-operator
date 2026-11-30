# PolarisGenericTable

`PolarisGenericTable` observes or creates a Polaris Generic Table, a Polaris 1.8 beta resource for non-Iceberg table formats.
Use it only when the Polaris server supports the beta Generic Table API and the referenced connection explicitly enables it.

## API

- API version: `polaris.apache.org/v1alpha1`
- Kind: `PolarisGenericTable`
- Scope: Namespaced

## Fields

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `spec.catalogRef` | `string` | Yes | Name of the `PolarisCatalog`; must be non-empty and in the same Kubernetes namespace. |
| `spec.namespace` | `array` of `string` | Yes | Ordered Polaris namespace path; contains 1–32 non-empty strings. |
| `spec.tableName` | `string` | Yes | Polaris Generic Table name; must be non-empty. |
| `spec.format` | `string` | Yes | Generic table format identifier, such as `delta` or `csv`; must be non-empty. |
| `spec.baseLocation` | `string` | No | Optional backing data location. |
| `spec.doc` | `string` | No | Optional table description. |
| `spec.properties` | `map[string]string` | No | Optional user-defined properties. |
| `spec.ownershipMode` | `string` | No | Controls whether the operator only observes or may create the table. Defaults to `Observe`; valid values are `Observe`, `Adopt`, and `Enforce`. |
| `spec.deletionPolicy` | `string` | No | Remote cleanup policy; defaults to `Orphan`, and accepts `Orphan` or `Delete`. `Delete` requires `Enforce`. |

### Status

The `Ready` condition reports a successful observation or creation.
Status records the remote catalog, namespace, table name, format, base location, observed generation, and last successful reconciliation time.
The `Drifted` condition and `driftedFields` list differences in requested format, non-empty base location or description, or provided properties.
All fields in this status schema are optional.

| Field | Type | Description |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; `Ready` reports the reconciliation outcome, and `Drifted` reports differences in requested fields. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled by the controller. |
| `remoteCatalogName` | `string` | Resolved Polaris catalog identity. |
| `remoteNamespace` | `array` of strings | Resolved Polaris namespace path. |
| `remoteTableName` | `string` | Observed Polaris Generic Table name. |
| `remoteFormat` | `string` | Format reported by Polaris. |
| `remoteBaseLocation` | `string` | Optional backing location reported by Polaris. |
| `driftedFields` | `array` of strings | Requested fields differing from Polaris, including format, non-empty base location or description, or provided properties. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful remote observation or mutation. |

## Reconciliation behavior and limits

The controller requires a Ready referenced catalog and connection, `spec.enableBetaGenericTables: true` on the referenced connection, and a reported catalog service URL.
Polaris does not advertise this beta API through `/v1/config`, and the controller does not enable the API automatically; confirm server support yourself.
`Observe` and `Adopt` read an existing remote generic table but do not create an absent one; `Enforce` creates it when absent.
Existing remote fields are observed and drift is reported, but the controller does not update existing generic-table fields.
After status records the remote identity in `Adopt` or `Enforce`, changing the catalog, namespace, or table identity is rejected.

The default deletion policy, `Orphan`, leaves the remote table in place.
`Delete` is honored only in `Enforce` mode and calls the Polaris Generic Table delete API when removing the Kubernetes resource.

## Deletion and finalization

The defaults, `ownershipMode: Observe` and `deletionPolicy: Orphan`, leave the remote generic table unchanged when this resource is deleted.
The controller deletes the remote generic table only with `ownershipMode: Enforce` and `deletionPolicy: Delete`.
The `polaris.apache.org/generic-table-cleanup` finalizer remains until that remote deletion succeeds.
A remote `NotFound` response counts as successful cleanup; other delete errors retain the finalizer and keep the resource in `Terminating`.
Deletion requires the Polaris Generic Table API.
If Polaris does not support that API, the finalizer remains and deletion cannot complete until support is enabled.
Other connection failures also retain the finalizer and are retried.

## Example

The connection referenced by catalog `warehouse` must set `enableBetaGenericTables: true`, and the server must support the beta API.

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisGenericTable
metadata:
  name: reference-codes
  namespace: polaris-system
spec:
  catalogRef: warehouse
  namespace:
    - finance
    - reporting
  tableName: reference-codes
  format: csv
  baseLocation: s3://example-warehouse/data/finance/reporting/reference-codes/
  doc: Reference codes shared by finance datasets.
  ownershipMode: Enforce
```

## Examples

- [Generic Table resource](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/data-plane/generic-table.yaml)
- [Acceptance connection enabling the beta API](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/test/acceptance/config/polaris-connection.yaml)
