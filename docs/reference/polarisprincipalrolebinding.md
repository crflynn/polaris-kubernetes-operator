# PolarisPrincipalRoleBinding

`PolarisPrincipalRoleBinding` assigns a Polaris principal to a Polaris principal role.
Both referenced resources must be in the binding's namespace.

## API

- **API version:** `polaris.apache.org/v1alpha1`
- **Kind:** `PolarisPrincipalRoleBinding`
- **Scope:** Namespaced

## Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `metadata.name` | `string` | Yes | Kubernetes name for this resource. |
| `metadata.namespace` | `string` | Yes | Namespace containing this binding and both referenced resources. |
| `spec.principalRef` | `string` | Yes | Name of the same-namespace `PolarisPrincipal`. |
| `spec.principalRoleRef` | `string` | Yes | Name of the same-namespace `PolarisPrincipalRole`. |

## Behavior and status

The controller reads the referenced principal, role, and connection to reconcile the assignment in Polaris.
It records the observed Polaris principal and role names and connection reference in status for identity tracking and cleanup.

The controller removes the Polaris assignment when this binding is deleted.
`status.conditions` reports the current assignment state, `status.observedGeneration` records the generation last reconciled, and `status.lastReconciledTime` records the last successful reconciliation.
All fields in this status schema are optional.

| Field | Type | Description |
|---|---|---|
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for assignment state. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled. |
| `observedPrincipalName` | `string` | Polaris principal identity recorded for safe cleanup. |
| `observedPrincipalRoleName` | `string` | Polaris principal-role identity recorded for safe cleanup. |
| `observedConnectionRef` | `string` | Connection reference used for this assignment. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful reconciliation. |

## Deletion and finalization

The `polaris.apache.org/principal-role-binding-cleanup` finalizer revokes the remote principal-role assignment.
If the resource is deleted before the controller records the assignment identity, it removes the finalizer without a remote revoke because no assignment was created.
A remote `NotFound` response counts as successful cleanup.
Other revoke errors retain the finalizer and keep the resource in `Terminating`.

## Example

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisPrincipalRoleBinding
metadata:
  name: analytics-reader-membership
  namespace: polaris-system
spec:
  principalRef: analytics-reader
  principalRoleRef: analytics-readers
```

The [analytics-reader example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/governance/analytics-reader.yaml) shows this binding alongside its principal and role.
