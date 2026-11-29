# Keep commands alphabetized.
acceptance-cnpg-chart-version := "0.29.2"
acceptance-cnpg-namespace := "cnpg-system"
acceptance-container-tool := env_var_or_default("CONTAINER_TOOL", "docker")
acceptance-image := env_var_or_default("ACCEPTANCE_IMAGE", "polaris-kubernetes-operator:acceptance")
acceptance-image-repository := env_var_or_default("ACCEPTANCE_IMAGE_REPOSITORY", "polaris-kubernetes-operator")
acceptance-image-tag := env_var_or_default("ACCEPTANCE_IMAGE_TAG", "acceptance")
acceptance-kind-cluster := env_var_or_default("ACCEPTANCE_KIND_CLUSTER", "polaris-kubernetes-operator-acceptance")
acceptance-namespace := "polaris-acceptance"
acceptance-operator-namespace := "polaris-system"
acceptance-operator-release := env_var_or_default("ACCEPTANCE_RELEASE", "polaris-operator")
acceptance-polaris-api-port := env_var_or_default("ACCEPTANCE_POLARIS_API_PORT", "18181")
acceptance-polaris-chart-version := "1.9.1"
acceptance-polaris-namespace := "polaris"
acceptance-polaris-version := acceptance-polaris-chart-version
acceptance-rustfs-chart-version := "1.0.7"
acceptance-rustfs-namespace := "rustfs-system"

# Create the Kind cluster, prepare the namespace, build/load the operator image, and add chart repos.
acceptance-cluster:
    @command -v "{{kind}}" >/dev/null 2>&1 || { echo "Kind is not installed. Run mise install."; exit 1; }
    @command -v openssl >/dev/null 2>&1 || { echo "OpenSSL is required to generate local test credentials."; exit 1; }
    @clusters="$("{{kind}}" get clusters)"; \
    case "$clusters" in \
        *"{{acceptance-kind-cluster}}"*) \
            echo "Kind cluster '{{acceptance-kind-cluster}}' already exists. Reusing it." ;; \
        *) \
            echo "Creating Kind cluster '{{acceptance-kind-cluster}}'..."; \
            "{{kind}}" create cluster --name "{{acceptance-kind-cluster}}" --wait 60s ;; \
    esac
    "{{kubectl}}" config use-context "kind-{{acceptance-kind-cluster}}"
    @command -v "{{acceptance-container-tool}}" >/dev/null 2>&1 || { echo "Docker is required to build and load the local operator image."; exit 1; }
    CONTAINER_TOOL="{{acceptance-container-tool}}" IMG="{{acceptance-image}}" mise exec -C . -- just docker-build
    "{{kind}}" load docker-image "{{acceptance-image}}" --name "{{acceptance-kind-cluster}}"
    mise exec -C . -- just install
    @for namespace in "{{acceptance-namespace}}" "{{acceptance-operator-namespace}}" "{{acceptance-polaris-namespace}}" "{{acceptance-rustfs-namespace}}" "{{acceptance-cnpg-namespace}}"; do \
        "{{kubectl}}" create namespace "$namespace" --dry-run=client -o yaml | "{{kubectl}}" apply -f -; \
    done
    "{{helm}}" repo add cnpg https://cloudnative-pg.github.io/charts --force-update
    "{{helm}}" repo add polaris https://downloads.apache.org/polaris/helm-chart --force-update
    "{{helm}}" repo add rustfs https://charts.rustfs.com --force-update
    "{{helm}}" repo update

# Install CloudNativePG and prepare the Polaris PostgreSQL database/schema.
acceptance-database:
    "{{helm}}" upgrade --install cnpg-operator cnpg/cloudnative-pg \
        --version "{{acceptance-cnpg-chart-version}}" --namespace "{{acceptance-cnpg-namespace}}" --create-namespace \
        --wait --timeout=5m
    "{{kubectl}}" wait --for=condition=Established crd/clusters.postgresql.cnpg.io --timeout=2m
    "{{kubectl}}" apply --namespace "{{acceptance-polaris-namespace}}" -f test/acceptance/config/postgres.yaml
    "{{kubectl}}" wait --for=condition=Ready cluster/polaris-postgres \
        --namespace "{{acceptance-polaris-namespace}}" --timeout=5m
    "{{kubectl}}" exec --namespace "{{acceptance-polaris-namespace}}" polaris-postgres-1 -- \
        psql -U postgres -d polaris \
        -c 'CREATE SCHEMA IF NOT EXISTS POLARIS_SCHEMA AUTHORIZATION polaris;'
    @set -e; \
    username="$("{{kubectl}}" get secret polaris-postgres-app --namespace "{{acceptance-polaris-namespace}}" -o jsonpath='{.data.username}' | openssl base64 -d -A)"; \
    password="$("{{kubectl}}" get secret polaris-postgres-app --namespace "{{acceptance-polaris-namespace}}" -o jsonpath='{.data.password}' | openssl base64 -d -A)"; \
    jdbc_uri="$("{{kubectl}}" get secret polaris-postgres-app --namespace "{{acceptance-polaris-namespace}}" -o jsonpath='{.data.jdbc-uri}' | openssl base64 -d -A)"; \
    "{{kubectl}}" create secret generic polaris-postgres-app --namespace "{{acceptance-namespace}}" \
        --from-literal=username="$username" --from-literal=password="$password" \
        --from-literal=jdbc-uri="$jdbc_uri" --dry-run=client -o yaml | "{{kubectl}}" apply -f -

# Delete the persistent local acceptance Kind cluster.
acceptance-down:
    "{{kind}}" delete cluster --name "{{acceptance-kind-cluster}}"

# Deploy the operator from this checkout and wait for its Polaris resources.
acceptance-operator:
    "{{helm}}" upgrade --install "{{acceptance-operator-release}}" charts/polaris-kubernetes-operator \
        --namespace "{{acceptance-operator-namespace}}" \
        --set image.repository="{{acceptance-image-repository}}" \
        --set image.tag="{{acceptance-image-tag}}" --set image.pullPolicy=IfNotPresent \
        --set allowInsecureHTTP=true \
        --set-string 'allowedHosts[0]=polaris.{{acceptance-polaris-namespace}}.svc.cluster.local:8181' \
        --wait --timeout=3m
    "{{kubectl}}" rollout restart deployment --namespace "{{acceptance-operator-namespace}}" \
        --selector "app.kubernetes.io/instance={{acceptance-operator-release}}"
    "{{kubectl}}" rollout status deployment --namespace "{{acceptance-operator-namespace}}" \
        --selector "app.kubernetes.io/instance={{acceptance-operator-release}}" --timeout=3m
    "{{kubectl}}" apply --namespace "{{acceptance-namespace}}" -f test/acceptance/config/polaris-connection.yaml
    "{{kubectl}}" apply --namespace "{{acceptance-namespace}}" -f test/acceptance/config/polaris-catalog.yaml
    "{{kubectl}}" wait --for=condition=Ready polarisconnection/polaris \
        --namespace "{{acceptance-namespace}}" --timeout=5m
    "{{kubectl}}" wait --for=condition=Ready polariscatalog/acceptance-warehouse \
        --namespace "{{acceptance-namespace}}" --timeout=5m
    "{{kubectl}}" apply --namespace "{{acceptance-namespace}}" -f test/acceptance/config/polaris-resources.yaml
    "{{kubectl}}" wait --for=condition=Ready --namespace "{{acceptance-namespace}}" \
        --timeout=5m -f test/acceptance/config/polaris-resources.yaml

# Bootstrap the POLARIS realm and install the official Polaris Helm chart.
acceptance-polaris:
    "{{kubectl}}" delete job polaris-bootstrap --namespace "{{acceptance-namespace}}" --ignore-not-found=true
    "{{kubectl}}" apply --namespace "{{acceptance-namespace}}" -f test/acceptance/config/polaris-bootstrap.yaml
    "{{kubectl}}" wait --for=condition=Complete job/polaris-bootstrap \
        --namespace "{{acceptance-namespace}}" --timeout=5m
    "{{helm}}" upgrade --install polaris polaris/polaris \
        --version "{{acceptance-polaris-chart-version}}" --namespace "{{acceptance-polaris-namespace}}" \
        --set fullnameOverride=polaris --set image.tag="{{acceptance-polaris-version}}" \
        --set persistence.type=relational-jdbc \
        --set persistence.relationalJdbc.secret.name=polaris-postgres-app \
        --set persistence.relationalJdbc.secret.username=username \
        --set persistence.relationalJdbc.secret.password=password \
        --set persistence.relationalJdbc.secret.jdbcUrl=jdbc-uri \
        --set persistence.relationalJdbc.additionalProperties.currentSchema=POLARIS_SCHEMA \
        --set storage.secret.name=polaris-storage \
        --set storage.secret.awsAccessKeyId=AWS_ACCESS_KEY_ID \
        --set storage.secret.awsSecretAccessKey=AWS_SECRET_ACCESS_KEY \
        --set serviceMonitor.enabled=false \
        --wait --timeout=10m

# Query Polaris directly and print responses for the acceptance resources.
acceptance-query:
    @set -e; \
    command -v curl >/dev/null 2>&1 || { echo "curl is required for the local Polaris API port-forward."; exit 1; }; \
    command -v openssl >/dev/null 2>&1 || { echo "OpenSSL is required to read the local acceptance credentials."; exit 1; }; \
    client_id="$("{{kubectl}}" get secret polaris-admin --namespace "{{acceptance-namespace}}" -o jsonpath='{.data.client-id}' | openssl base64 -d -A)"; \
    client_secret="$("{{kubectl}}" get secret polaris-admin --namespace "{{acceptance-namespace}}" -o jsonpath='{.data.client-secret}' | openssl base64 -d -A)"; \
    if [ -z "$client_id" ] || [ -z "$client_secret" ]; then echo "Acceptance admin credentials are missing."; exit 1; fi; \
    "{{kubectl}}" wait --for=condition=Available deployment/polaris \
        --namespace "{{acceptance-polaris-namespace}}" --timeout=2m; \
    "{{kubectl}}" port-forward --address 127.0.0.1 \
        --namespace "{{acceptance-polaris-namespace}}" service/polaris \
        "{{acceptance-polaris-api-port}}:8181" >/dev/null 2>&1 & \
    port_forward_pid=$!; \
    trap 'kill "$port_forward_pid" >/dev/null 2>&1 || true; wait "$port_forward_pid" 2>/dev/null || true' EXIT; \
    for attempt in {1..50}; do \
        if curl --silent --output /dev/null --max-time 1 \
            "http://127.0.0.1:{{acceptance-polaris-api-port}}/api/catalog/v1/config"; then break; fi; \
        if ! kill -0 "$port_forward_pid" >/dev/null 2>&1; then echo "Polaris port-forward stopped before the API became available."; exit 1; fi; \
        if [ "$attempt" -eq 50 ]; then echo "Timed out waiting for the Polaris API port-forward."; exit 1; fi; \
        sleep 0.2; \
    done; \
    POLARIS_CLIENT_ID="$client_id" POLARIS_CLIENT_SECRET="$client_secret" \
        mise exec -C . -- go run ./test/acceptance/query \
            --url "http://127.0.0.1:{{acceptance-polaris-api-port}}"

# Create the local Polaris and RustFS credentials.
acceptance-secrets:
    @set -e; \
    source_namespace=""; \
    for namespace in "{{acceptance-namespace}}" "{{acceptance-polaris-namespace}}" "{{acceptance-rustfs-namespace}}"; do \
        if "{{kubectl}}" get secret polaris-storage --namespace "$namespace" >/dev/null 2>&1; then source_namespace="$namespace"; break; fi; \
    done; \
    if [ -n "$source_namespace" ]; then \
        access_key="$("{{kubectl}}" get secret polaris-storage --namespace "$source_namespace" -o jsonpath='{.data.RUSTFS_ACCESS_KEY}' | openssl base64 -d -A)"; \
        secret_key="$("{{kubectl}}" get secret polaris-storage --namespace "$source_namespace" -o jsonpath='{.data.RUSTFS_SECRET_KEY}' | openssl base64 -d -A)"; \
    else \
        access_key="$(openssl rand -hex 16)"; secret_key="$(openssl rand -hex 32)"; \
    fi; \
    for namespace in "{{acceptance-namespace}}" "{{acceptance-polaris-namespace}}" "{{acceptance-rustfs-namespace}}"; do \
        "{{kubectl}}" create secret generic polaris-storage --namespace "$namespace" \
            --from-literal=RUSTFS_ACCESS_KEY="$access_key" --from-literal=RUSTFS_SECRET_KEY="$secret_key" \
            --from-literal=AWS_ACCESS_KEY_ID="$access_key" --from-literal=AWS_SECRET_ACCESS_KEY="$secret_key" \
            --dry-run=client -o yaml | "{{kubectl}}" apply -f -; \
    done
    @set -e; \
    if ! "{{kubectl}}" get secret polaris-admin --namespace "{{acceptance-namespace}}" >/dev/null 2>&1; then \
        client_secret="$(openssl rand -hex 32)"; \
        "{{kubectl}}" create secret generic polaris-admin --namespace "{{acceptance-namespace}}" \
            --from-literal=client-id=acceptance-admin \
            --from-literal=client-secret="$client_secret"; \
    fi

# Install RustFS and create the acceptance bucket.
acceptance-storage:
    "{{helm}}" upgrade --install rustfs rustfs/rustfs \
        --version "{{acceptance-rustfs-chart-version}}" --namespace "{{acceptance-rustfs-namespace}}" \
        --set fullnameOverride=rustfs \
        --set image.rustfs.tag="{{acceptance-rustfs-chart-version}}" \
        --set mode.standalone.enabled=true --set mode.distributed.enabled=false \
        --set secret.existingSecret=polaris-storage \
        --set storageclass.name=standard \
        --set storageclass.dataStorageSize=1Gi --set storageclass.logStorageSize=256Mi \
        --wait --timeout=5m
    "{{kubectl}}" create configmap polaris-acceptance-iceberg-metadata \
        --namespace "{{acceptance-namespace}}" \
        --from-file=iceberg-table-metadata.json=test/acceptance/config/iceberg-table-metadata.json \
        --from-file=iceberg-view-metadata.json=test/acceptance/config/iceberg-view-metadata.json \
        --dry-run=client -o yaml | "{{kubectl}}" apply -f -
    "{{kubectl}}" delete job rustfs-bootstrap --namespace "{{acceptance-namespace}}" --ignore-not-found=true
    "{{kubectl}}" apply --namespace "{{acceptance-namespace}}" -f test/acceptance/config/rustfs-bootstrap.yaml
    "{{kubectl}}" wait --for=condition=Complete job/rustfs-bootstrap \
        --namespace "{{acceptance-namespace}}" --timeout=3m

# Build and deploy the complete local acceptance stack.
acceptance-up: acceptance-cluster acceptance-secrets acceptance-database acceptance-storage acceptance-polaris acceptance-operator
