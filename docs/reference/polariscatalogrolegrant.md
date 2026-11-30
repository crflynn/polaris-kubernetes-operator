# PolarisCatalogRoleGrant

`PolarisCatalogRoleGrant` grants one privilege on a Polaris securable to a catalog role.
The grant's role reference is namespaced, and the privilege must be supported for the selected securable type and Polaris server version.

## API

- **API version:** `polaris.apache.org/v1alpha1`
- **Kind:** `PolarisCatalogRoleGrant`
- **Scope:** Namespaced

## Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `metadata.name` | `string` | Yes | Kubernetes name for this resource. |
| `metadata.namespace` | `string` | Yes | Namespace containing this resource and referenced role. |
| `spec.catalogRoleRef` | `string` | Yes | Name of the same-namespace `PolarisCatalogRole`. |
| `spec.grant` | `object` | Yes | Structured grant object; its member fields and types follow. |
| `spec.grant.type` | `string` | Yes | Securable type: `catalog`, `namespace`, `table`, `view`, or `policy`. |
| `spec.grant.namespace` | `array` of `string` | No | Ordered namespace path for namespace, table, view, and policy grants; if supplied, contains at least one item. |
| `spec.grant.tableName` | `string` | No | Table name when the type is `table`. |
| `spec.grant.viewName` | `string` | No | View name when the type is `view`. |
| `spec.grant.policyName` | `string` | No | Policy name when the type is `policy`. |
| `spec.grant.privilege` | `string` | Yes | Privilege supported by the selected resource type and server version; 1–128 characters. |
| `spec.cascade` | `boolean` | No | Whether revoking this grant also revokes grants on subresources when this resource is deleted; defaults to `false`. |
On deletion, the controller revokes the recorded grant; `cascade` controls whether that revocation also removes grants on subresources.

The API schema does not enforce type-dependent requirements for `namespace`, `tableName`, `viewName`, or `policyName`.

## Behavior and status

The controller resolves the catalog role and applies its declared privilege grant in Polaris.
The optional `cascade` setting is used only when deleting this resource and controls whether revocation cascades to subresources.
Status records the resolved role, catalog and connection identities, and the grant identity last managed; conditions expose reconciliation state.
All fields in this status schema are optional.

| Field | Type | Description |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for grant reconciliation state. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled by the controller. |
| `observedCatalogRoleRef` | `string` | Kubernetes catalog-role reference recorded for the grant. |
| `observedCatalogName` | `string` | Remote catalog identity recorded for the grant. |
| `observedCatalogRoleName` | `string` | Polaris catalog-role identity recorded for the grant. |
| `observedConnectionRef` | `string` | Kubernetes connection reference used for the grant. |
| `observedGrant` | `object` | Recorded grant identity with the same fields as `spec.grant`: `type`, `namespace`, `tableName`, `viewName`, `policyName`, and `privilege`. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful reconciliation. |

## Deletion and finalization

The `polaris.apache.org/catalog-role-grant-cleanup` finalizer revokes the recorded privilege grant.
If the resource is deleted before the controller records the grant identity, it removes the finalizer without a remote revoke.
With `cascade: false`, a grant that is already absent counts as complete.
With `cascade: true`, the controller asks Polaris to revoke the grant and its cascading grants.
A remote `NotFound` response counts as successful cleanup; other revoke errors retain the finalizer and keep the resource in `Terminating`.

## Example

```yaml
kind: PolarisCatalogRoleGrant
metadata:
  name: warehouse-readers-read-catalog
  namespace: polaris-system
spec:
  catalogRoleRef: warehouse-readers
  grant:
    type: catalog
    privilege: CATALOG_READ_PROPERTIES
```

The [analytics-reader example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/governance/analytics-reader.yaml) shows this catalog privilege grant in context.
