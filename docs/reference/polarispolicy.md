# PolarisPolicy

`PolarisPolicy` manages a policy document in a Polaris namespace.
It uses a same-namespace `PolarisCatalog` to identify the catalog and connection and submits the policy type and content to Polaris for validation.

## API

- **API version:** `polaris.apache.org/v1alpha1`
- **Kind:** `PolarisPolicy`
- **Scope:** Namespaced

## Fields

| Field | Required | Description |
|---|---|---|
| `metadata.name` | Yes | Kubernetes name for this resource. |
| `metadata.namespace` | Yes | Namespace containing this resource and referenced catalog. |
| `spec.catalogRef` | Yes | Same-namespace `PolarisCatalog` reference; minimum length 1. |
| `spec.namespace` | Yes | Ordered Polaris namespace path that stores the policy; at least one item. |
| `spec.policyName` | Yes | Remote policy identifier; maximum 256 characters and matches `^[A-Za-z0-9_-]+$`. |
| `spec.type` | Yes | Policy validator type; 1–256 characters. |
| `spec.description` | No | Policy description. |
| `spec.content` | No | Policy document validated by Polaris. |
| `spec.detachAllOnDelete` | No | Explicitly requests Polaris to remove all mappings when deleting this policy; defaults to `false`. Use only when removing mappings not represented by `PolarisPolicyBinding` resources is intended. |

On deletion, the controller removes the remote policy; `detachAllOnDelete` is passed to Polaris to control removal of all policy mappings.

## Behavior and status

The controller depends on the referenced catalog and reconciles the policy in the specified remote namespace.
The API records remote catalog, namespace path, policy name, and type in status as observed identity; these values describe the remote identity managed by this resource.
`status.conditions` reports reconciliation state, and other status fields include observed generation, policy version, inheritance behavior, catalog and connection references, the observed policy identity, and last successful reconciliation time.
All fields in this status schema are optional.

| Field | Schema type | Meaning |
|---|---|---|
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for policy reconciliation state. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled by the controller. |
| `policyVersion` | `integer` (`int64`) | Observed version of the remote policy. |
| `inheritable` | `boolean` | Whether the observed policy is inheritable. |
| `observedCatalogRef` | `string` | Observed catalog reference. |
| `observedCatalogName` | `string` | Observed catalog name. |
| `observedConnectionRef` | `string` | Observed connection reference. |
| `observedPolicyName` | `string` | Observed policy name. |
| `observedType` | `string` | Observed policy type. |
| `observedNamespace` | `array` of `string` | Observed namespace path. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful reconciliation. |

`detachAllOnDelete` is an explicit opt-in because it can remove mappings beyond those represented by `PolarisPolicyBinding` resources.

## Example

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisPolicy
metadata:
  name: finance-compaction
  namespace: polaris-system
spec:
  catalogRef: warehouse
  namespace:
    - finance
  policyName: finance-compaction
  type: system.data-compaction
  content: '{"version":"2025-02-03","enable":true}'
```

The [finance-retention example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/policies/finance-retention.yaml) demonstrates a policy with structured JSON content and a related namespace policy binding.
