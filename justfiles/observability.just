# Keep commands alphabetized.
observability-container-tool := env_var_or_default("CONTAINER_TOOL", "docker")
observability-image := "polaris-kubernetes-operator:observability"
observability-image-repository := "polaris-kubernetes-operator"
observability-image-tag := "observability"
observability-kind-cluster := env_var_or_default("OBSERVABILITY_KIND_CLUSTER", "polaris-kubernetes-operator-observability")
observability-namespace := "polaris-system"
observability-release := "polaris-operator"

# Delete only the dedicated local observability Kind cluster and its ephemeral data.
observability-down:
    "{{kind}}" delete cluster --name "{{observability-kind-cluster}}"

# Forward Grafana to localhost; open http://localhost:3000 in a browser.
observability-grafana:
    @echo "Grafana: http://localhost:3000"
    "{{kubectl}}" --context "kind-{{observability-kind-cluster}}" port-forward \
        --address 127.0.0.1 --namespace "{{observability-namespace}}" service/lgtm 3000:3000

# Build a persistent local Kind environment with Polaris, the operator, and LGTM telemetry.
observability-up:
    @command -v "{{kind}}" >/dev/null 2>&1 || { echo "Kind is not installed. Run mise install."; exit 1; }
    KIND_CLUSTER="{{observability-kind-cluster}}" mise exec -C . -- just setup-e2e-polaris
    CONTAINER_TOOL="{{observability-container-tool}}" IMG="{{observability-image}}" mise exec -C . -- just docker-build
    "{{kind}}" load docker-image "{{observability-image}}" --name "{{observability-kind-cluster}}"
    "{{helm}}" upgrade --install "{{observability-release}}" charts/polaris-kubernetes-operator \
        --namespace "{{observability-namespace}}" --create-namespace \
        --set image.repository="{{observability-image-repository}}" \
        --set image.tag="{{observability-image-tag}}" --set image.pullPolicy=IfNotPresent \
        --set fullnameOverride="{{observability-release}}" \
        --set allowInsecureHTTP=true \
        --set-string 'allowedHosts[0]=polaris.polaris.svc.cluster.local:8181' \
        --set-string tracing.endpoint=http://lgtm.polaris-system.svc.cluster.local:4317 \
        --set grafanaDashboard.enabled=true \
        --set manager.resources.requests.memory=128Mi \
        --set manager.resources.limits.memory=512Mi \
        --wait --timeout=5m
    "{{kubectl}}" apply -k test/observability
    "{{kubectl}}" rollout status deployment/lgtm --namespace "{{observability-namespace}}" --timeout=5m
    "{{kubectl}}" rollout status deployment/polaris-log-collector --namespace "{{observability-namespace}}" --timeout=2m
    "{{kubectl}}" apply --namespace polaris-e2e -f test/e2e/config/polaris-connection.yaml
    "{{kubectl}}" wait --for=condition=Ready polarisconnection/polaris --namespace polaris-e2e --timeout=5m
    "{{kubectl}}" apply --namespace polaris-e2e -f test/e2e/config/polaris-catalog.yaml
    "{{kubectl}}" wait --for=condition=Ready polariscatalog/e2e-warehouse --namespace polaris-e2e --timeout=5m
    "{{kubectl}}" wait --for=condition=Ready polariscatalog/e2e-external --namespace polaris-e2e --timeout=5m
    "{{kubectl}}" patch polarisconnection/polaris --namespace polaris-e2e --type=merge \
        --patch '{"spec":{"catalogURL":"http://polaris.polaris.svc.cluster.local:8181/api/catalog?warehouse=e2e-warehouse"}}'
    @set -e; \
    generation="$("{{kubectl}}" get polarisconnection/polaris --namespace polaris-e2e -o jsonpath='{.metadata.generation}')"; \
    "{{kubectl}}" wait --for="jsonpath={.status.observedGeneration}=${generation}" \
        polarisconnection/polaris --namespace polaris-e2e --timeout=5m; \
    "{{kubectl}}" wait --for=condition=Ready polarisconnection/polaris \
        --namespace polaris-e2e --timeout=5m
    "{{kubectl}}" apply --namespace polaris-e2e -f test/e2e/config/polaris-resources.yaml
    "{{kubectl}}" wait --for=condition=Ready --namespace polaris-e2e --timeout=5m -f test/e2e/config/polaris-resources.yaml
