# PolarisConnection

`PolarisConnection` stores the endpoint, authentication, and TLS settings used by the operator to contact Polaris.
It is namespaced, and all Secret references are resolved in the same Kubernetes namespace as the connection.

## API

- API version: `polaris.apache.org/v1alpha1`
- Kind: `PolarisConnection`
- Scope: Namespaced

## Fields

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `spec.managementURL` | `string` | Yes | Base URL for the Polaris Management Service API; must be a URI. |
| `spec.catalogURL` | `string` | No | Base URL for the Polaris Catalog Service API, ending before its `/v1` path; must be a URI. |
| `spec.tokenURL` | `string` | No | OAuth token endpoint; must be a URI and is not needed for bearer-token authentication. |
| `spec.realm` | `string` | No | Realm value sent in the configured realm header. |
| `spec.realmHeader` | `string` | No | HTTP header used to send realm context. Defaults to `Polaris-Realm`. |
| `spec.auth` | `object` | Yes | Exactly one authentication choice is required; see its member fields below. |
| `spec.auth.clientCredentials` | `object` | One of two authentication choices | OAuth client credentials; configure this or `bearerTokenSecretRef`, but not both. |
| `spec.auth.clientCredentials.secretRef` | `object` | Yes with `clientCredentials` | Kubernetes Secret reference; contains a required `name` field of type `string`. |
| `spec.auth.clientCredentials.secretRef.name` | `string` | Yes | Name of the Secret containing OAuth credentials. |
| `spec.auth.clientCredentials.clientIDKey` | `string` | No | Secret key containing the OAuth client ID. Defaults to `client-id`. |
| `spec.auth.clientCredentials.clientSecretKey` | `string` | No | Secret key containing the OAuth client secret. Defaults to `client-secret`. |
| `spec.auth.clientCredentials.scopes` | `array` of `string` | No | OAuth scopes sent as a space-delimited value. |
| `spec.auth.bearerTokenSecretRef` | `object` | One of two authentication choices | SecretKeySelector containing a bearer token; has required `name` and `key` fields of type `string`. |
| `spec.auth.bearerTokenSecretRef.name` | `string` | Yes | Name of the Secret containing the bearer token. |
| `spec.auth.bearerTokenSecretRef.key` | `string` | Yes | Secret key containing the bearer token. |
| `spec.tls` | `object` | No | Optional TLS trust configuration; contains `caSecretRef` when set. |
| `spec.tls.caSecretRef` | `object` | Yes when `tls` is set | SecretKeySelector for PEM-encoded CA certificates; has required `name` and `key` fields of type `string`. |
| `spec.tls.caSecretRef.name` | `string` | Yes | Name of the Secret containing the CA bundle. |
| `spec.tls.caSecretRef.key` | `string` | Yes | Secret key containing the PEM-encoded CA bundle. |
| `spec.timeoutSeconds` | `integer` (`int32`) | No | Per-request timeout used by the connection check. Defaults to `10`; valid range is `1`–`300`. |
| `spec.enableBetaGenericTables` | `boolean` | No | Explicit opt-in to the Polaris 1.8 beta Generic Table API. Defaults to `false`. |

`spec.auth.clientCredentials.secretRef.name` is required when using OAuth client credentials.
Optional `clientIDKey` and `clientSecretKey` default to `client-id` and `client-secret` respectively, and `scopes` is sent as a space-delimited OAuth scope value.
`spec.auth.bearerTokenSecretRef` is a Kubernetes Secret key selector and requires both the Secret name and key.
Exactly one of `clientCredentials` and `bearerTokenSecretRef` must be configured.

`spec.tls.caSecretRef` is a Kubernetes Secret key selector for a PEM-encoded CA bundle and requires `name` and `key`.


### Status

The `Ready` condition reports whether management authentication and endpoint checks succeeded.
On success, status records the checked management and catalog URLs, advertised catalog-service capabilities, Polaris's namespace separator, the observed generation, and last check time.
The catalog URL and separator are reported only when obtained by the check.
All fields in this status schema are optional.

| Field | Type | Description |
| --- | --- | --- |
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` to report endpoint-check and authentication state. |
| `observedGeneration` | `integer` (`int64`) | Most recent resource generation observed by the controller. |
| `managementURL` | `string` | Management endpoint successfully checked by the controller. |
| `catalogURL` | `string` | Catalog endpoint successfully checked by the controller. |
| `capabilities` | `array` of `string` | Endpoint paths advertised by the catalog service. |
| `namespaceSeparator` | `string` | URL-decoded separator advertised by Polaris `/v1/config`. |
| `lastCheckedTime` | `string` (`date-time`) | Time the remote endpoints were last checked. |

## Reconciliation behavior

A failed check sets `Ready=False`; the controller retries the check.
Successful checks update status and are repeated periodically.
`enableBetaGenericTables` is an explicit operator-side gate because Polaris `/v1/config` does not advertise this beta API; confirm that the target server supports it before enabling the flag.
Resources that refer to a connection require it to be Ready.

## Deletion and finalization

`PolarisConnection` has no finalizer and does not delete a remote Polaris resource when removed.
Deleting it does not delete its referenced Kubernetes Secrets.
Keep the connection available until dependent resources finish their remote cleanup, because their finalizers may need it.

## Example

This OAuth example assumes the Secret `polaris-admin` contains keys `client-id` and `client-secret`.

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisConnection
metadata:
  name: polaris
  namespace: polaris-system
spec:
  managementURL: https://polaris.example.com/api/management/v1
  catalogURL: https://polaris.example.com/api/catalog
  tokenURL: https://polaris.example.com/api/catalog/v1/oauth/tokens
  realm: POLARIS
  auth:
    clientCredentials:
      secretRef:
        name: polaris-admin
```

## Examples

- [OAuth client credentials](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/connections/client-credentials.yaml)
- [Bearer token with custom CA](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/connections/bearer-token-custom-ca.yaml)
- [Generic Table API opt-in](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/test/acceptance/config/polaris-connection.yaml)
