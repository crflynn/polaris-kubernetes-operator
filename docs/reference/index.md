# Custom resources

All custom resources in this operator use API version `polaris.apache.org/v1alpha1` and are namespaced.
Each page describes the resource fields and the operator behavior implemented for that resource.

## Connections and catalogs

- [PolarisConnection](polarisconnection.md) configures credentials and endpoint URLs for one Polaris service.
- [PolarisCatalog](polariscatalog.md) manages a Polaris catalog through a connection.

## Namespaces and data-plane resources

- [PolarisNamespace](polarisnamespace.md) manages a Polaris namespace path.
- [PolarisTable](polaristable.md) registers an existing Iceberg table.
- [PolarisView](polarisview.md) registers an existing Iceberg view.
- [PolarisGenericTable](polarisgenerictable.md) manages a non-Iceberg Polaris generic table.

## Principals and roles

- [PolarisPrincipal](polarisprincipal.md) manages a Polaris principal and its generated credentials.
- [PolarisPrincipalRole](polarisprincipalrole.md) manages a principal role.
- [PolarisPrincipalRoleBinding](polarisprincipalrolebinding.md) binds a principal to a principal role.
- [PolarisCatalogRole](polariscatalogrole.md) manages a catalog role.
- [PolarisCatalogRoleBinding](polariscatalogrolebinding.md) binds a principal role to a catalog role.
- [PolarisCatalogRoleGrant](polariscatalogrolegrant.md) grants a privilege to a catalog role on a Polaris securable.

## Policies

- [PolarisPolicy](polarispolicy.md) manages a policy definition.
- [PolarisPolicyBinding](polarispolicybinding.md) binds a policy to a catalog resource.
