# PolarisPrincipalRole

`PolarisPrincipalRole` manages a named principal role in Polaris.
It uses a `PolarisConnection` to reconcile the role and its non-secret properties.

## API

- **API version:** `polaris.apache.org/v1alpha1`
- **Kind:** `PolarisPrincipalRole`
- **Scope:** Namespaced

## Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `metadata.name` | `string` | Yes | Kubernetes name for this resource. |
| `metadata.namespace` | `string` | Yes | Namespace containing this resource and referenced connection. |
| `spec.connectionRef` | `string` | Yes | Name of the same-namespace `PolarisConnection`. |
| `spec.roleName` | `string` | Yes | Polaris role name, 1–256 characters; may differ from the Kubernetes name. |
| `spec.federated` | `boolean` | No | Whether the principal role is managed by an external identity provider; omitted defaults to `false`. Polaris does not support changing this value after creation. |
| `spec.properties` | `map[string]string` | No | Non-secret Polaris role properties. |

## Behavior and status

The controller reconciles the role using the referenced connection.
On deletion, the controller deletes the Polaris role before removing its finalizer.
The API explicitly notes that Polaris does not support changing `federated` after creation.

`status.conditions` reports current state, and `status.observedGeneration` records the generation last reconciled.
The status also records Polaris' entity version and the last successful reconciliation time.
All fields in this status schema are optional.

| Field | Type | Description |
|---|---|---|
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for principal-role state. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled. |
| `entityVersion` | `integer` (`int64`) | Polaris entity version observed by the controller. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful reconciliation. |

## Deletion and finalization

The `polaris.apache.org/principal-role-cleanup` finalizer keeps this resource until the controller deletes the remote principal role.
A remote `NotFound` response counts as successful cleanup.
Other delete errors retain the finalizer and keep the resource in `Terminating`.
Keep the referenced `PolarisConnection` available until cleanup completes.

## Example

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisPrincipalRole
metadata:
  name: analytics-readers
  namespace: polaris-system
spec:
  connectionRef: polaris
  roleName: analytics-readers
```

The [analytics-reader example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/governance/analytics-reader.yaml) additionally configures properties and shows a principal-role binding.
