# PolarisCatalogRoleBinding

`PolarisCatalogRoleBinding` assigns a principal role to a catalog role.
Both role resources must be in the binding's namespace.

## API

- **API version:** `polaris.apache.org/v1alpha1`
- **Kind:** `PolarisCatalogRoleBinding`
- **Scope:** Namespaced

## Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `metadata.name` | `string` | Yes | Kubernetes name for this resource. |
| `metadata.namespace` | `string` | Yes | Namespace containing this binding and both role resources. |
| `spec.principalRoleRef` | `string` | Yes | Name of the same-namespace `PolarisPrincipalRole`. |
| `spec.catalogRoleRef` | `string` | Yes | Name of the same-namespace `PolarisCatalogRole`. |

## Behavior and status

The controller resolves both roles and their catalog and connection references to reconcile the assignment in Polaris.
Status records observed resource references, remote role and catalog names, and the connection used.
`status.conditions` reports assignment state; status also exposes the observed generation and last successful reconciliation time.
The controller revokes the Polaris role assignment when this binding is deleted.
All fields in this status schema are optional.

| Field | Type | Description |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for assignment reconciliation state. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled by the controller. |
| `observedPrincipalRoleRef` | `string` | Kubernetes principal-role reference recorded for the assignment. |
| `observedPrincipalRoleName` | `string` | Polaris principal-role identity recorded for the assignment. |
| `observedCatalogRoleRef` | `string` | Kubernetes catalog-role reference recorded for the assignment. |
| `observedCatalogName` | `string` | Remote catalog identity recorded for the assignment. |
| `observedCatalogRoleName` | `string` | Polaris catalog-role identity recorded for the assignment. |
| `observedConnectionRef` | `string` | Kubernetes connection reference used for the assignment. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful reconciliation. |

## Deletion and finalization

The `polaris.apache.org/catalog-role-binding-cleanup` finalizer revokes the remote catalog-role assignment.
If the resource is deleted before the controller records the assignment identity, it removes the finalizer without a remote revoke because no assignment was created.
A remote `NotFound` response counts as successful cleanup.
Other revoke errors retain the finalizer and keep the resource in `Terminating`.

## Example

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisCatalogRoleBinding
metadata:
  name: analytics-readers-warehouse-role
  namespace: polaris-system
spec:
  principalRoleRef: analytics-readers
  catalogRoleRef: warehouse-readers
```

The [analytics-reader example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/governance/analytics-reader.yaml) shows the principal-role and catalog-role resources used by this binding.
