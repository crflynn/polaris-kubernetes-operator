# Install the operator

The chart installs the operator and its CRDs into a Kubernetes cluster.
It does not install an Apache Polaris server.

Set `OWNER` to the GitHub account that owns the published container image and Helm chart.
Replace `0.1.0` with the release version you want to install.
Set `allowedHosts` to the Polaris API and OAuth token hostnames used by your deployment.

```sh
export OWNER=your-github-owner

helm install polaris-operator "oci://ghcr.io/${OWNER}/charts/polaris-kubernetes-operator" \
  --version 0.1.0 \
  --namespace polaris-system --create-namespace \
  --set image.repository="ghcr.io/${OWNER}/polaris-kubernetes-operator" \
  --set image.tag=0.1.0 \
  --set-string 'allowedHosts[0]=polaris.example.com'
```

Create a `PolarisConnection` resource to configure the operator to connect to your Polaris service.
Create the credentials Secret in the same namespace as the `PolarisConnection` resource.
See the [client credentials example](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/examples/connections/client-credentials.yaml) for the connection resource and the [examples guide](examples.md) for Secret setup.

Helm installs CRDs from the chart but does not upgrade or delete them.
When upgrading the chart, apply updated CRDs separately before upgrading the operator.
Uninstalling the chart leaves the CRDs and custom resources in the cluster.
For chart values and CRD lifecycle details, see the [Helm chart README](https://github.com/crflynn/polaris-kubernetes-operator/blob/main/charts/polaris-kubernetes-operator/README.md).

For an existing release, follow the [upgrade guide](upgrade.md) to update CRDs before the operator.
