# PolarisPrincipal

`PolarisPrincipal` manages a principal and its credentials in Polaris.
The controller uses the referenced `PolarisConnection` and maintains a Kubernetes Secret containing generated credentials.

## API

- **API version:** `polaris.apache.org/v1alpha1`
- **Kind:** `PolarisPrincipal`
- **Scope:** Namespaced

## Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `metadata.name` | `string` | Yes | Kubernetes name for this resource. |
| `metadata.namespace` | `string` | Yes | Namespace containing this resource, its connection, and credentials Secret. |
| `spec.connectionRef` | `string` | Yes | Name of the same-namespace `PolarisConnection` used to manage the principal. |
| `spec.principalName` | `string` | Yes | Polaris principal name; 1–256 characters and may differ from the Kubernetes name. |
| `spec.properties` | `map[string]string` | No | Non-secret Polaris principal properties. |
| `spec.credentialsSecretName` | `string` | Yes | Name of the same-namespace Secret created and maintained by the controller; minimum length 1. |
| `spec.credentialsSecretTemplate.metadata.labels` | `map[string]string` | No | Labels merged into and reconciled on the credentials Secret. |
| `spec.credentialsSecretTemplate.metadata.annotations` | `map[string]string` | No | Annotations merged into and reconciled on the credentials Secret. |
| `spec.credentialRotationRequestID` | `integer` (`int64`) | No | Positive integer request ID for one explicit credential rotation when greater than the last completed ID. Increase it for each request; removing it does not rotate credentials. |

No field in this resource has a declared non-empty default.

## Behavior and status

The controller requires the referenced connection and creates or maintains the named Secret with generated credentials.
Secret template labels and annotations are managed by this resource.
An explicit rotation is requested by increasing `credentialRotationRequestID`; deleting the field is not a rotation request.
When the resource is deleted, the controller deletes the Polaris principal before removing its finalizer.

`status.conditions` reports readiness and credential state, and `status.observedGeneration` records the generation last reconciled.
Other status fields record the Polaris entity version, credential Secret resource version, last attempted rotation request ID, last successful reconciliation time, and label or annotation keys managed by the template.
All fields in this status schema are optional.

| Field | Type | Description |
|---|---|---|
| `conditions` | `array` of Kubernetes conditions | Condition entries are keyed by `type`; the controller writes `Ready` for principal state and `CredentialsReady` for credential state. |
| `observedGeneration` | `integer` (`int64`) | Generation last reconciled. |
| `entityVersion` | `integer` (`int64`) | Polaris optimistic-concurrency version for the principal. |
| `credentialsSecretResourceVersion` | `string` | Secret revision containing the latest credentials. |
| `lastCredentialRotationRequestID` | `integer` (`int64`) | Last explicit credential rotation request attempted. |
| `lastReconciledTime` | `string` (`date-time`) | Last successful reconciliation time. |
| `credentialsSecretTemplateManagedLabelKeys` | `array` of `string` | Label keys last managed by the Secret template. |
| `credentialsSecretTemplateManagedAnnotationKeys` | `array` of `string` | Annotation keys last managed by the Secret template. |

## Deletion and finalization

The `polaris.apache.org/principal-cleanup` finalizer keeps this resource until the controller deletes the remote principal.
A remote `NotFound` response counts as successful cleanup.
Other delete errors retain the finalizer and keep the resource in `Terminating`.
Keep the referenced `PolarisConnection` available until cleanup completes.
After the principal resource is removed, Kubernetes garbage collection removes the controller-owned credentials Secret.

## Example

```yaml
apiVersion: polaris.apache.org/v1alpha1
kind: PolarisPrincipal
metadata:
  name: analytics-reader
  namespace: polaris-system
spec:
  connectionRef: polaris
  principalName: analytics-reader
  credentialsSecretName: analytics-reader-credentials
```

The [analytics-reader example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/governance/analytics-reader.yaml) includes principal properties and Secret metadata-template settings, as well as related role resources.
