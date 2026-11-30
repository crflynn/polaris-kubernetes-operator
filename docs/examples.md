# Resource examples

See the [custom resource reference](reference/index.md) for the schema and controller behavior of each resource kind.

The repository includes example manifests for connections, catalogs, namespaces, data-plane resources, governance, and policies.
The examples use the `polaris-system` namespace.
Change the namespace consistently if the operator or referenced Secrets use a different namespace.

Before applying an example, replace endpoint URLs, realm names, storage locations, and catalog details with values accepted by your Polaris deployment.
Do not commit credentials or example Secret objects.

For client-credentials authentication, create the Secret from protected local files:

```sh
kubectl create secret generic polaris-admin -n polaris-system \
  --from-file=client-id=/secure/path/client-id \
  --from-file=client-secret=/secure/path/client-secret
```

Apply the connection and wait for it to become ready before you create dependent resources:

```sh
kubectl apply -f examples/connections/client-credentials.yaml
kubectl wait --for=condition=Ready polarisconnection/polaris \
  -n polaris-system --timeout=5m
```

Use the repository's [examples README](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/README.md) for the full dependency order, additional authentication options, and lifecycle notes.
The [examples directory](https://github.com/crflynn/polaris-kubernetes-operator/tree/main/examples) contains the manifests.
