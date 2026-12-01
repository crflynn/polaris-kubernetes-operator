# PolarisCatalog

`PolarisCatalog` declares an internal Polaris catalog or an external catalog connection.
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
| `spec.deletionPolicy` | `string` | No | Remote catalog deletion behavior. Defaults to `Delete`; valid values are `Delete` and `Orphan`. `Orphan` removes the Kubernetes resource without deleting the Polaris catalog. |
| `spec.externalCatalog` | `object` | Required for `EXTERNAL`; otherwise absent | External catalog protocol, connection properties, and authentication. |
| `spec.externalCatalog.connectionType` | `string` | No | Remote protocol. Defaults to `ICEBERG_REST`; valid values are `ICEBERG_REST`, `HADOOP`, `HIVE`, and `BIGQUERY`. |
| `spec.externalCatalog.uri` | `string` | Required for `ICEBERG_REST`, `HADOOP`, and `HIVE` | Remote catalog URI. Hadoop ignores the value but requires a valid `file`, `http`, or `https` URL; BigQuery may omit it. |
| `spec.externalCatalog.remoteCatalogName` | `string` | No | Optional logical catalog name served by an Iceberg REST endpoint. |
| `spec.externalCatalog.warehouse` | `string` | No | Warehouse path for Hadoop or Hive connections. |
| `spec.externalCatalog.properties` | `map[string]string` | No | Non-secret remote connection properties. BigQuery requires `gcp.bigquery.project-id` and `warehouse`. |
| `spec.externalCatalog.authentication` | `object` | Yes | Authentication configuration. Hadoop, Hive, and BigQuery require `IMPLICIT`; other supported methods apply to Iceberg REST. |
| `spec.externalCatalog.authentication.type` | `string` | Yes | Authentication method: `OAUTH`, `BEARER`, `SIGV4`, `GCP`, or `IMPLICIT`. |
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
| `spec.externalCatalog.authentication.sigV4` | `object` | Required for `SIGV4` | AWS Signature Version 4 parameters. |
| `spec.externalCatalog.authentication.sigV4.roleArn` | `string` | Yes | AWS IAM role ARN; must be non-empty. |
| `spec.externalCatalog.authentication.sigV4.signingRegion` | `string` | Yes | AWS signing region; must be non-empty. |
| `spec.externalCatalog.authentication.sigV4.roleSessionName` | `string` | No | Session name used for the assumed role. |
| `spec.externalCatalog.authentication.sigV4.externalId` | `string` | No | AWS trust-policy external ID. |
| `spec.externalCatalog.authentication.sigV4.signingName` | `string` | No | Overrides the SigV4 service name. |
| `spec.externalCatalog.authentication.sigV4.sessionPolicy` | `string` | No | JSON IAM session policy. |
| `spec.properties` | `map[string]string` | Yes | Polaris catalog properties; must include `default-base-location`. Do not put credentials here. |
| `spec.storageConfigInfo` | `object` | Yes | Common and provider-specific non-secret storage configuration. Provider credentials remain managed by Polaris. |
| `spec.storageConfigInfo.storageType` | `string` | Yes | Backing storage provider: `S3`, `GCS`, `AZURE`, or `FILE`. |
| `spec.storageConfigInfo.allowedLocations` | `array` of `string` | No | Locations usable by the catalog. |
| `spec.storageConfigInfo.storageName` | `string` | No | Server-side storage configuration name. |
| `spec.storageConfigInfo.endpoint` | `string` | No | S3 endpoint visible to clients; must be a URI. |
| `spec.storageConfigInfo.endpointInternal` | `string` | No | S3 endpoint used by Polaris servers; must be a URI. |
| `spec.storageConfigInfo.stsEndpoint` | `string` | No | Endpoint used by Polaris servers for STS requests; must be a URI. |
| `spec.storageConfigInfo.stsUnavailable` | `boolean` | No | Disables Polaris storage credential vending through STS. |
| `spec.storageConfigInfo.kmsUnavailable` | `boolean` | No | Disables Polaris KMS key policy updates. |
| `spec.storageConfigInfo.credentialVendingMechanism` | `string` | No | Selects how Polaris vends scoped storage credentials. |
| `spec.storageConfigInfo.roleArn` | `string` | No | AWS IAM role used to access catalog storage. |
| `spec.storageConfigInfo.externalId` | `string` | No | AWS trust-policy external ID. |
| `spec.storageConfigInfo.userArn` | `string` | No | AWS user ARN used to assume `roleArn`. |
| `spec.storageConfigInfo.encryptionKeys` | `array` of `string` | No | KMS keys Polaris authorizes for encryption and decryption. |
| `spec.storageConfigInfo.decryptionKeys` | `array` of `string` | No | KMS keys Polaris authorizes for decryption. |
| `spec.storageConfigInfo.region` | `string` | No | Storage region. |
| `spec.storageConfigInfo.pathStyleAccess` | `boolean` | No | Enables path-style S3 requests. |
| `spec.storageConfigInfo.tenantId` | `string` | No | Azure storage tenant ID. |
| `spec.storageConfigInfo.multiTenantAppName` | `string` | No | Azure client application name. |
| `spec.storageConfigInfo.consentUrl` | `string` | No | Azure permissions request URL; must be a URI. |
| `spec.storageConfigInfo.hierarchical` | `boolean` | No | Enables Azure hierarchical-namespace credential scoping. |
| `spec.storageConfigInfo.gcsServiceAccount` | `string` | No | Google Cloud Storage service account. |

`spec.externalCatalog.connectionType` is `ICEBERG_REST` by default and also supports `HADOOP`, `HIVE`, and `BIGQUERY`.
Iceberg REST, Hadoop, and Hive connections require `uri`; Hadoop ignores its value but requires a valid `file`, `http`, or `https` URL, while Hive uses a Thrift endpoint.
BigQuery may omit `uri` and uses Polaris' default BigQuery API URI.
BigQuery connections require `properties` keys `gcp.bigquery.project-id` and `warehouse`.

External authentication `type` supports `OAUTH`, `BEARER`, `SIGV4`, `GCP`, and `IMPLICIT`.
Hadoop, Hive, and BigQuery connections require `IMPLICIT` authentication; OAuth, bearer, SigV4, and GCP apply only to Iceberg REST.
`OAUTH` requires `clientCredentials` with a same-namespace Secret reference and token URL; Secret keys default to `client-id` and `client-secret`.
`BEARER` requires a same-namespace `bearerTokenSecretRef`.
`SIGV4` requires `sigV4.roleArn` and `sigV4.signingRegion`; its other fields are optional.
`GCP` and `IMPLICIT` use the Polaris server's configured environment or service identity.
The external connection configuration API is experimental in Polaris.
Polaris does not support updating external catalog connection configuration through `UpdateCatalog`; changes require deleting and recreating the catalog.
The controller does not write OAuth client secrets or bearer tokens to status, logs, events, or catalog properties.

`spec.storageConfigInfo.storageType` is one of `S3`, `GCS`, `AZURE`, or `FILE`.
Common fields are `allowedLocations` and `storageName`.
S3-specific fields include `endpoint`, `endpointInternal`, `stsEndpoint`, `stsUnavailable`, `kmsUnavailable`, `credentialVendingMechanism`, `roleArn`, `externalId`, `userArn`, `encryptionKeys`, `decryptionKeys`, `region`, and `pathStyleAccess`.
Azure fields include `tenantId`, `multiTenantAppName`, `consentUrl`, and `hierarchical`; GCS supports `gcsServiceAccount`.
Provider credentials remain managed by Polaris and must not be placed in `storageConfigInfo`.

`spec.externalCatalog.uri` and `spec.externalCatalog.authentication` are required for external Iceberg REST catalogs.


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

It adds a finalizer to each catalog resource.
The default `Delete` policy deletes the remote catalog when the Kubernetes resource is deleted; remote `NotFound` counts as successful cleanup.
`Orphan` removes the finalizer without contacting Polaris, so the remote catalog remains and must be managed separately.
For `Delete`, other remote delete errors retain the finalizer and keep the resource in `Terminating`.
If the referenced `PolarisConnection` is removed before cleanup, deletion remains blocked until the connection is restored or the resource's policy is changed to `Orphan`.
The catalog type cannot be changed after the remote catalog exists.
For an external catalog, its connection configuration and authentication Secret reference, revision, or non-secret auth configuration cannot be updated through Polaris; those changes require deleting and recreating the catalog.
External catalog authentication Secret changes therefore do not rotate credentials in place.

## Deletion and finalization

The `polaris.apache.org/catalog-cleanup` finalizer keeps this resource until cleanup completes.
The default `Delete` policy removes the remote catalog; `Orphan` preserves it.
Existing resources with no `deletionPolicy` continue to use `Delete`.
A remote `NotFound` response counts as successful cleanup.
Other delete errors retain the finalizer and keep the resource in `Terminating`.
Keep the referenced `PolarisConnection` available until cleanup completes when using `Delete`.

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
