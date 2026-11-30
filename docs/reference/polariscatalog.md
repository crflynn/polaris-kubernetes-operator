# PolarisCatalog

`PolarisCatalog` declares an internal Polaris catalog or a connection to an external Iceberg REST catalog.
It refers to a `PolarisConnection` in the same Kubernetes namespace.

## API

- API version: `polaris.apache.org/v1alpha1`
- Kind: `PolarisCatalog`
- Scope: Namespaced

## Fields

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `spec.connectionRef` | `string` | Yes | Name of the `PolarisConnection` used to access Polaris. The reference must be in the same namespace. |
| `spec.catalogName` | `string` | Yes | Catalog name used by Polaris; it can differ from the Kubernetes object name. Must contain 1–256 characters. |
| `spec.type` | `string` | No | Catalog kind. Defaults to `INTERNAL`; valid values are `INTERNAL` and `EXTERNAL`. |
| `spec.externalCatalog` | `object` | Required for `EXTERNAL`; otherwise absent | External Iceberg REST endpoint and authentication configuration. |
| `spec.externalCatalog.uri` | `string` | Yes for `EXTERNAL` | Base URL of the remote Iceberg REST catalog; must be a URI. |
| `spec.externalCatalog.remoteCatalogName` | `string` | No | Optional logical catalog name served by the endpoint. |
| `spec.externalCatalog.properties` | `map[string]string` | No | Non-secret remote connection properties. |
| `spec.externalCatalog.authentication` | `object` | Yes for `EXTERNAL` | Selects OAuth client credentials or bearer-token authentication. |
| `spec.externalCatalog.authentication.type` | `string` | Yes | Authentication method: `OAUTH` or `BEARER`. |
| `spec.externalCatalog.authentication.clientCredentials` | `object` | Required for `OAUTH` | Secret-backed OAuth credentials. |
| `spec.externalCatalog.authentication.clientCredentials.secretRef` | `object` | Yes with `clientCredentials` | Kubernetes Secret reference; contains a required `name` field of type `string`. |
| `spec.externalCatalog.authentication.clientCredentials.secretRef.name` | `string` | Yes | Name of the Secret containing OAuth credentials. |
| `spec.externalCatalog.authentication.clientCredentials.tokenURL` | `string` | Yes | OAuth token endpoint; must be a URI. |
| `spec.externalCatalog.authentication.clientCredentials.clientIDKey` | `string` | No | Secret key containing the client ID. Defaults to `client-id`. |
| `spec.externalCatalog.authentication.clientCredentials.clientSecretKey` | `string` | No | Secret key containing the client secret. Defaults to `client-secret`. |
| `spec.externalCatalog.authentication.clientCredentials.scopes` | `array` of `string` | No | OAuth scopes. |
| `spec.externalCatalog.authentication.bearerTokenSecretRef` | `object` | Required for `BEARER` | SecretKeySelector for the bearer token; has required `name` and `key` fields of type `string`. |
| `spec.externalCatalog.authentication.bearerTokenSecretRef.name` | `string` | Yes | Name of the Secret containing the bearer token. |
| `spec.externalCatalog.authentication.bearerTokenSecretRef.key` | `string` | Yes | Secret key containing the bearer token. |
| `spec.properties` | `map[string]string` | Yes | Polaris catalog properties; must include `default-base-location`. Do not put credentials here. |
| `spec.storageConfigInfo` | `object` | Yes | Non-secret storage configuration. Provider credentials must be managed by Polaris. |
| `spec.storageConfigInfo.storageType` | `string` | Yes | Backing storage provider: `S3`, `GCS`, `AZURE`, or `FILE`. |
| `spec.storageConfigInfo.allowedLocations` | `array` of `string` | No | Locations usable by the catalog. |
| `spec.storageConfigInfo.storageName` | `string` | No | Server-side storage configuration name. |
| `spec.storageConfigInfo.endpoint` | `string` | No | S3-compatible storage endpoint; must be a URI. |
| `spec.storageConfigInfo.region` | `string` | No | Storage region. |
| `spec.storageConfigInfo.pathStyleAccess` | `boolean` | No | Enables path-style S3 requests. |

`spec.externalCatalog.uri` and `spec.externalCatalog.authentication` are required for an external catalog.
`remoteCatalogName` and non-secret `properties` are optional.
Authentication `type` is required and is either `OAUTH` or `BEARER`.
`OAUTH` requires `clientCredentials` with a Secret reference and URI `tokenURL`; its client ID and secret keys default to `client-id` and `client-secret`, and `scopes` is optional.
`BEARER` requires `bearerTokenSecretRef`, a Secret key selector.
The OAuth and bearer settings are Secret-backed; do not place credentials in catalog properties.

`spec.storageConfigInfo.storageType` is required and is one of `S3`, `GCS`, `AZURE`, or `FILE`.
Optional fields are `allowedLocations`, `storageName`, URI `endpoint`, `region`, and `pathStyleAccess`.
Provider credentials are managed by Polaris and must not be placed in `storageConfigInfo`.


### Status

The `Ready` condition indicates that Polaris returned a matching catalog state.
Status also records observed generation, Polaris entity version, and last successful reconciliation time.
For external catalogs, status records the authentication Secret name and resource version plus a hash of the non-secret authentication configuration.
All fields in this status schema are optional.

| Field | Type | Description |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for catalog reconciliation state. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled by the controller. |
| `entityVersion` | `integer` (`int64`) | Polaris optimistic-concurrency entity version. |
| `authenticationSecretResourceVersion` | `string` | Resource version of the Secret used to create an external catalog. |
| `authenticationSecretName` | `string` | Name of the Secret used for external catalog creation. |
| `authenticationConfigurationHash` | `string` | Fingerprint of the non-secret external authentication configuration. |
| `lastReconciledTime` | `string` (`date-time`) | Time of the last successful remote reconciliation. |

## Reconciliation behavior and limits

It adds a finalizer and deletes the remote catalog when the Kubernetes resource is deleted; a remote `NotFound` response is treated as already deleted.
The catalog type cannot be changed after the remote catalog exists.
For an external catalog, its connection configuration and authentication Secret reference, revision, or non-secret auth configuration cannot be updated through Polaris; those changes require deleting and recreating the catalog.
External catalog authentication Secret changes therefore do not rotate credentials in place.

## Deletion and finalization

The `polaris.apache.org/catalog-cleanup` finalizer keeps this resource until the controller deletes the remote catalog.
A remote `NotFound` response counts as successful cleanup.
Other delete errors retain the finalizer and keep the resource in `Terminating`.
Keep the referenced `PolarisConnection` available until cleanup completes.

## Example

This internal S3 catalog uses the server-side storage configuration named `warehouse-storage`.

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisCatalog
metadata:
  name: warehouse
  namespace: polaris-system
spec:
  connectionRef: polaris
  catalogName: warehouse
  properties:
    default-base-location: s3://example-warehouse/data/
  storageConfigInfo:
    storageType: S3
    storageName: warehouse-storage
    allowedLocations:
      - s3://example-warehouse/data/
```

## Examples

- [Internal S3 catalog](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/catalogs/internal-s3.yaml)
- [External catalog with bearer authentication](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/catalogs/external-bearer.yaml)
- [External catalog with OAuth client credentials](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/catalogs/external-oauth.yaml)
