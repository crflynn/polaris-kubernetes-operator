# Polaris compatibility

The E2E workflow tests the operator against these exact Apache Polaris releases:

| Polaris version | Management and Catalog APIs | External ICEBERG_REST catalogs | Generic Tables |
| --- | --- | --- | --- |
| 1.8.0 | Tested | Registration and reconciliation tested | Beta; tested with opt-in |
| 1.9.1 | Tested | Registration and reconciliation tested | Beta; tested with opt-in |

The matrix runs the real-server end-to-end suite for each version on pull requests and pushes to `main`.
It does not imply compatibility with untested patch releases.

Generic Tables are beta in both tested releases and require `spec.enableBetaGenericTables: true` on `PolarisConnection`.
The external-catalog test checks registration and reconciliation of an OAuth-authenticated ICEBERG_REST catalog.
It does not test table operations through the federated catalog, every external provider, or every authentication mode.

Run the complete E2E suite against one version locally:

```sh
E2E_POLARIS_VERSION=1.8.0 mise exec -C . -- just test-e2e
```

Set `E2E_POLARIS_VERSION` to `1.9.1` to test the other matrix entry.
The recipe creates and deletes an isolated Kind cluster.
