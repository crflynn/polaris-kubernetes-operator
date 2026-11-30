# PolarisPolicyBinding

`PolarisPolicyBinding` maps a Polaris policy to a catalog, namespace, or table-like target.
Polaris represents both tables and views as `table-like` targets.

## API

- **API version:** `polaris.apache.org/v1alpha1`
- **Kind:** `PolarisPolicyBinding`
- **Scope:** Namespaced

## Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `metadata.name` | `string` | Yes | Kubernetes name for this resource. |
| `metadata.namespace` | `string` | Yes | Namespace containing this binding and referenced policy. |
| `spec.policyRef` | `string` | Yes | Name of the same-namespace `PolarisPolicy`; minimum length 1. |
| `spec.targetType` | `string` | Yes | Target type: `catalog`, `namespace`, or `table-like`. |
| `spec.namespace` | `array` of `string` | No | Ordered path for namespace and table-like targets; must be empty for a catalog target. |
| `spec.targetName` | `string` | No | Table or view name for a table-like target. |
| `spec.parameters` | `map[string]string` | No | Polaris mapping parameters. |
No field has a declared non-empty default.

The controller detaches the mapping when this binding is deleted.

## Behavior and status

The controller resolves the referenced policy and catalog and reconciles a mapping at the selected target using Polaris parameters.
The binding records the observed policy, catalog, connection, policy namespace and name, and target identity in status.
`status.conditions` reports mapping state; status also includes the observed generation and last successful reconciliation time.
All fields in this status schema are optional.

| Field | Type | Description |
|---|---|---|
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for mapping state. |
| `observedGeneration` | `integer` (`int64`) | Generation of the binding observed by the controller. |
| `observedPolicyRef` | `string` | Observed policy reference. |
| `observedCatalogRef` | `string` | Observed catalog reference. |
| `observedCatalogName` | `string` | Observed catalog name. |
| `observedConnectionRef` | `string` | Observed connection reference. |
| `observedPolicyName` | `string` | Observed policy name. |
| `observedTargetType` | `string` | Observed target type. |
| `observedTargetName` | `string` | Observed target name. |
| `observedNamespace` | `array` of `string` | Observed namespace path. |
| `observedTargetNamespace` | `array` of `string` | Observed target namespace path. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful reconciliation. |

## Deletion and finalization

The `polaris.apache.org/policy-binding-cleanup` finalizer detaches the recorded policy mapping from its target.
If the resource is deleted before the controller records the mapping identity, it removes the finalizer without detaching because no mapping was created.
A remote `NotFound` response counts as successful cleanup.
Other detach errors retain the finalizer and keep the resource in `Terminating`.

## Example

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisPolicyBinding
metadata:
  name: finance-compaction-binding
  namespace: polaris-system
spec:
  policyRef: finance-compaction
  targetType: namespace
  namespace:
    - finance
```

The [finance-retention example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/policies/finance-retention.yaml) shows the policy and its namespace mapping together.
