# Concepts

The operator translates Kubernetes resources into desired state for Apache Polaris and reconciles that state through the Polaris Management Service and Catalog Service APIs.
It does not write directly to the Polaris metastore.

## Kubernetes and Polaris identities

Kubernetes identifies each resource by its Kubernetes namespace and object name.
For catalog-scoped resources, Polaris identity is the remote catalog name, an optional namespace path, and a resource-specific name.
A `catalogRef` points to a Kubernetes `PolarisCatalog`, whose `catalogName` supplies the Polaris catalog identity; namespace paths and remote resource names come from the resource spec.
These identifiers can differ from Kubernetes object names.

For several resources, the controller records the resolved Polaris identity after adoption or reconciliation and rejects later changes to that identity.
The exact identity and change rules vary by kind; see the [custom resource reference](reference/index.md).

## Observation, adoption, and enforcement

Some resources support `Observe`, `Adopt`, and `Enforce` ownership modes, but these modes do not have identical effects for every kind.
`Observe` reads remote state and reports relevant differences without creating or correcting the remote resource.

`Adopt` refers to an existing Polaris identity, but it does not always mean that the operator takes over every remote field.
For example, `PolarisNamespace` can reconcile the namespace properties it manages after adoption, while `PolarisTable` and `PolarisView` only observe an existing registration.
An existing resource with a matching remote identifier is not by itself a takeover request.

`Enforce` permits creation or reconciliation where that resource kind implements it.
For example, namespace properties can be reconciled, while table and view registrations are created only when absent and existing registrations are not overwritten.
See the [PolarisNamespace](reference/polarisnamespace.md), [PolarisTable](reference/polaristable.md), [PolarisView](reference/polarisview.md), and [PolarisGenericTable](reference/polarisgenerictable.md) references for kind-specific behavior.

## Drift and managed fields

Drift reports differences between selected desired values and Polaris; a drift report does not guarantee that the controller will correct them.
Whether the controller changes remote state depends on the resource kind, ownership mode, and which fields that controller manages.

Management can be limited to specific fields or keys rather than the entire remote object.
For example, a namespace manages declared or previously managed property keys, table and view metadata-location differences are reported rather than written, and existing generic-table fields are observed without being updated.
Changes outside a resource's managed fields are not necessarily reconciled.

## Deletion and cleanup

A Kubernetes deletion can also request cleanup in Polaris, but the `deletionPolicy` options and requirements vary by resource kind.
`Orphan` leaves the remote resource in Polaris; `Delete` requests a Polaris deletion where supported; `Unregister` removes a table registration without deleting its data files.
Some cleanup policies require `Enforce`.

Finalizers keep a Kubernetes resource in deletion handling while required remote cleanup is pending.
A Polaris error or constraint can prevent cleanup, such as Polaris refusing to delete a non-empty namespace.
Check each resource reference for its supported policy, finalizer behavior, and remote constraints before deleting resources.

## Relationships and readiness

Resources refer to other Kubernetes resources to identify the connection and catalog they use.
For example, a catalog depends on a `PolarisConnection`, and namespace or table resources depend on a `PolarisCatalog`.
Controllers wait for referenced resources to be Ready before using them, so a missing or unready dependency prevents dependent reconciliation.

Controllers reconcile resources independently; references and readiness checks do not promise a global creation order.
Use dependency references and Ready conditions to understand whether a particular resource can reconcile.

## Responsibility boundaries

The operator manages Polaris state, not every system represented by that state.
`PolarisTable` and `PolarisView` manage Polaris registrations for existing Iceberg objects; they do not create or manage data files, metadata files, metadata commits, or table-engine operations.
A `PolarisGenericTable` manages the corresponding Polaris resource, not the external system that stores or processes its data.

A `PolarisConnection` supplies the endpoint and authentication configuration used by the operator to contact Polaris.
Kubernetes Secrets referenced for authentication remain Kubernetes resources.
Catalog storage configuration describes settings Polaris uses, while storage-provider credentials remain managed by Polaris.
See the [PolarisConnection](reference/polarisconnection.md), [PolarisCatalog](reference/polariscatalog.md), [PolarisTable](reference/polaristable.md), and [PolarisView](reference/polarisview.md) references for details.
