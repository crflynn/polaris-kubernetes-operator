# Keep commands alphabetized.
kind := env_var_or_default("KIND", "kind")
kind-cluster := env_var_or_default("KIND_CLUSTER", "polaris-kubernetes-operator-test-e2e")

# Run the complete live-Polaris E2E suite and remove its isolated Kind cluster afterward.
test-e2e: manifests generate fmt vet
    set -e; \
    command -v "{{kind}}" >/dev/null 2>&1 || { echo "Kind is not installed. Run mise install."; exit 1; }; \
    if "{{kind}}" get clusters | grep -Fxq "{{kind-cluster}}"; then \
        echo "Kind cluster '{{kind-cluster}}' already exists; delete it or set KIND_CLUSTER to an unused name." >&2; \
        exit 1; \
    fi; \
    trap '"{{kind}}" delete cluster --name "{{kind-cluster}}" --quiet || true' EXIT; \
    "{{kind}}" create cluster --name "{{kind-cluster}}" --wait 60s; \
    "{{kubectl}}" cluster-info --context "kind-{{kind-cluster}}" >/dev/null; \
    KIND="{{kind}}" KIND_CLUSTER="{{kind-cluster}}" mise exec -C . -- just setup-e2e-polaris; \
    KIND="{{kind}}" KIND_CLUSTER="{{kind-cluster}}" CERT_MANAGER_INSTALL_SKIP=true go test -tags=e2e ./test/e2e/ -v -ginkgo.v

# Validate checked-in examples against the installed CRD schemas without persisting resources.
validate-examples: install
    "{{kubectl}}" wait --for=condition=Established --timeout=2m crd --all
    "{{kubectl}}" apply --dry-run=server --validate=strict --recursive -f examples/
