# PolarisCatalogRole

`PolarisCatalogRole` manages a role scoped to a Polaris catalog.
It identifies the catalog through a same-namespace `PolarisCatalog` reference and uses that catalog's connection.

## API

- **API version:** `polaris.apache.org/v1alpha1`
- **Kind:** `PolarisCatalogRole`
- **Scope:** Namespaced

## Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `metadata.name` | `string` | Yes | Kubernetes name for this resource. |
| `metadata.namespace` | `string` | Yes | Namespace containing this resource and referenced catalog. |
| `spec.catalogRef` | `string` | Yes | Name of the same-namespace `PolarisCatalog`. |
| `spec.catalogRoleName` | `string` | Yes | Polaris role name, 1–256 characters; may differ from the Kubernetes name. |
| `spec.properties` | `map[string]string` | No | Non-secret Polaris role properties. |

## Behavior and status

The controller depends on the referenced catalog to identify the remote catalog and connection for role management.
Status records the observed catalog reference, remote catalog name, connection reference, and role name, alongside entity version, conditions, observed generation, and last successful reconciliation time.
On deletion, the controller deletes the Polaris catalog role before removing its finalizer.
All fields in this status schema are optional.

| Field | Type | Description |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for role reconciliation state. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled by the controller. |
| `entityVersion` | `integer` (`int64`) | Polaris optimistic-concurrency version for the role. |
| `observedCatalogRef` | `string` | Kubernetes `PolarisCatalog` reference recorded for this role's remote catalog scope. |
| `observedCatalogName` | `string` | Remote catalog name used to manage the role. |
| `observedConnectionRef` | `string` | Kubernetes connection reference used to manage the role. |
| `observedRoleName` | `string` | Polaris role name recorded as the role's remote identity. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful reconciliation. |

## Deletion and finalization

The `polaris.apache.org/catalog-role-cleanup` finalizer keeps this resource until the controller deletes the remote catalog role.
A remote `NotFound` response counts as successful cleanup.
Other delete errors retain the finalizer and keep the resource in `Terminating`.
Keep the referenced `PolarisConnection` available until cleanup completes.

## Example

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisCatalogRole
metadata:
  name: warehouse-readers
  namespace: polaris-system
spec:
  catalogRef: warehouse
  catalogRoleName: warehouse-readers
```

The [analytics-reader example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/governance/analytics-reader.yaml) includes role properties and assigns a principal role to this catalog role.
