# Observability

The operator exposes Prometheus metrics and can export OpenTelemetry traces.
The Helm chart can also install a Grafana dashboard ConfigMap.
These features use existing Prometheus and OpenTelemetry infrastructure; the chart does not install a collector, Prometheus, or Grafana.

## Metrics

The chart enables the metrics endpoint by default with `metrics.enabled: true`.
The endpoint is served over HTTPS on port `8443` and requires Kubernetes authentication and authorization.
The chart creates the operator's metrics authentication roles, but your Prometheus service account also needs permission to `get` the `/metrics` non-resource URL.
Create a ClusterRoleBinding for the chart's metrics-reader ClusterRole, or grant equivalent access through your platform's existing policy.

The endpoint exposes controller-runtime reconciliation and work-queue metrics, plus Go runtime and process metrics.
When using Helm, set `serviceMonitor.enabled: true` to create a Prometheus Operator `ServiceMonitor`.
The Prometheus Operator CRD must already be installed.
The chart does not create a Prometheus scrape job when the ServiceMonitor feature is disabled.
The ServiceMonitor uses the Prometheus pod's ServiceAccount token file; bind that ServiceAccount to the chart's metrics-reader ClusterRole so it can read `/metrics`.
The ServiceMonitor is labeled with the chart labels; set `serviceMonitor.additionalLabels` to match your Prometheus resource's `serviceMonitorSelector`.
The metrics Service name uses the chart fullname with `-metrics` appended; `nameOverride` and `fullnameOverride` can change it.

```yaml
serviceMonitor:
  enabled: true
  additionalLabels:
    release: kube-prometheus-stack
  interval: 30s
  scrapeTimeout: 10s
```

The default `serviceMonitor.tlsConfig.insecureSkipVerify: true` disables certificate validation to support the generated self-signed metrics certificate.
For a trusted metrics serving certificate, set `serviceMonitor.tlsConfig.insecureSkipVerify: false` and provide its CA Secret in the ServiceMonitor namespace.

```yaml
serviceMonitor:
  tlsConfig:
    insecureSkipVerify: false
    ca:
      secret:
        name: metrics-server-ca
        key: ca.crt
```

The bundled dashboard uses reconciliation rate, reconcile errors, reconcile duration, work-queue depth, process memory, and goroutine count.
It requires a Prometheus data source that scrapes the operator metrics Service.

## Traces

The operator exports traces over OTLP gRPC when `OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` is set.
The chart value `tracing.endpoint` sets `OTEL_EXPORTER_OTLP_ENDPOINT`.
Leave it empty to disable trace export.

```yaml
tracing:
  endpoint: otel-collector.observability.svc.cluster.local:4317
```

The operator instruments outbound HTTP requests to Polaris.
The operator propagates W3C Trace Context and baggage headers on outbound requests.
Trace data includes HTTP client spans; it does not include custom spans for every reconciliation step.
Set `OTEL_SERVICE_NAME` and other supported OpenTelemetry environment variables as needed for your collector configuration.
The service name defaults to `polaris-kubernetes-operator` in the Helm deployment.

The exporter uses the standard OTLP gRPC environment configuration.
For secure collectors, configure TLS and authentication according to the collector and exporter environment-variable requirements.
Do not put credentials in a public ConfigMap or commit them to values files.

## Grafana dashboard

Set `grafanaDashboard.enabled: true` to install the dashboard ConfigMap.
The ConfigMap has the label `grafana_dashboard: "1"`, which is commonly used by Grafana dashboard sidecars.

```yaml
grafanaDashboard:
  enabled: true
```

The dashboard sidecar must watch ConfigMaps with that label in the operator release namespace.
Grafana must have a Prometheus data source configured.
The chart does not create a `GrafanaDashboard` custom resource or require Grafana Operator.

## Metric extensions

The current dashboard shows the generic metrics provided by controller-runtime and Go.
It does not currently expose Polaris API request metrics or per-resource readiness metrics.
Potential additions include request count and latency by API operation and response class, plus counts of managed resources by kind and readiness condition.

Metric labels must stay low-cardinality.
Do not use resource names, namespaces, URLs, tokens, or error text as metric labels.
These values can create unbounded time series or expose sensitive data.
