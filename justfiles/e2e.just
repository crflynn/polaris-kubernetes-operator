# Keep commands alphabetized.
e2e-cnpg-chart-version := "0.29.2"
e2e-cnpg-namespace := "cnpg-system"
e2e-kind-cluster := kind-cluster
e2e-namespace := "polaris-e2e"
e2e-polaris-chart-version := env_var_or_default("E2E_POLARIS_VERSION", "1.9.1")
e2e-polaris-namespace := "polaris"
e2e-rustfs-chart-version := "1.0.7"
e2e-rustfs-namespace := "rustfs-system"

# Prepare the shared e2e Kind cluster and register charts for the live Polaris services.
[private]
e2e-cluster:
    @command -v "{{kind}}" >/dev/null 2>&1 || { echo "Kind is not installed. Run mise install."; exit 1; }
    @command -v openssl >/dev/null 2>&1 || { echo "OpenSSL is required to generate local test credentials."; exit 1; }
    @clusters="$("{{kind}}" get clusters)"; \
    case "$clusters" in \
        *"{{e2e-kind-cluster}}"*) \
            echo "Kind cluster '{{e2e-kind-cluster}}' already exists. Reusing it." ;; \
        *) \
            echo "Creating Kind cluster '{{e2e-kind-cluster}}'..."; \
            "{{kind}}" create cluster --name "{{e2e-kind-cluster}}" --wait 60s ;; \
    esac
    "{{kubectl}}" config use-context "kind-{{e2e-kind-cluster}}"
    @for namespace in "{{e2e-namespace}}" "{{e2e-polaris-namespace}}" "{{e2e-rustfs-namespace}}" "{{e2e-cnpg-namespace}}"; do \
        "{{kubectl}}" create namespace "$namespace" --dry-run=client -o yaml | "{{kubectl}}" apply -f -; \
    done
    "{{helm}}" repo add cnpg https://cloudnative-pg.github.io/charts --force-update
    "{{helm}}" repo add polaris https://downloads.apache.org/polaris/helm-chart --force-update
    "{{helm}}" repo add rustfs https://charts.rustfs.com --force-update
    "{{helm}}" repo update

# Install CloudNativePG and prepare the Polaris PostgreSQL database/schema.
[private]
e2e-database:
    "{{helm}}" upgrade --install cnpg-operator cnpg/cloudnative-pg \
        --version "{{e2e-cnpg-chart-version}}" --namespace "{{e2e-cnpg-namespace}}" --create-namespace \
        --wait --timeout=5m
    "{{kubectl}}" wait --for=condition=Established crd/clusters.postgresql.cnpg.io --timeout=2m
    "{{kubectl}}" apply --namespace "{{e2e-polaris-namespace}}" -f test/e2e/config/postgres.yaml
    "{{kubectl}}" wait --for=condition=Ready cluster/polaris-postgres \
        --namespace "{{e2e-polaris-namespace}}" --timeout=5m
    "{{kubectl}}" exec --namespace "{{e2e-polaris-namespace}}" polaris-postgres-1 -- \
        psql -U postgres -d polaris \
        -c 'CREATE SCHEMA IF NOT EXISTS POLARIS_SCHEMA AUTHORIZATION polaris;'
    @set -e; \
    username="$("{{kubectl}}" get secret polaris-postgres-app --namespace "{{e2e-polaris-namespace}}" -o jsonpath='{.data.username}' | openssl base64 -d -A)"; \
    password="$("{{kubectl}}" get secret polaris-postgres-app --namespace "{{e2e-polaris-namespace}}" -o jsonpath='{.data.password}' | openssl base64 -d -A)"; \
    jdbc_uri="$("{{kubectl}}" get secret polaris-postgres-app --namespace "{{e2e-polaris-namespace}}" -o jsonpath='{.data.jdbc-uri}' | openssl base64 -d -A)"; \
    "{{kubectl}}" create secret generic polaris-postgres-app --namespace "{{e2e-namespace}}" \
        --from-literal=username="$username" --from-literal=password="$password" \
        --from-literal=jdbc-uri="$jdbc_uri" --dry-run=client -o yaml | "{{kubectl}}" apply -f -

# Bootstrap the POLARIS realm and install the official Polaris Helm chart.
[private]
e2e-polaris:
    "{{kubectl}}" delete job polaris-bootstrap --namespace "{{e2e-namespace}}" --ignore-not-found=true
    sed 's|apache/polaris-admin-tool:[^[:space:]]*|apache/polaris-admin-tool:{{e2e-polaris-chart-version}}|' \
        test/e2e/config/polaris-bootstrap.yaml | \
        "{{kubectl}}" apply --namespace "{{e2e-namespace}}" -f -
    "{{kubectl}}" wait --for=condition=Complete job/polaris-bootstrap \
        --namespace "{{e2e-namespace}}" --timeout=5m
    "{{helm}}" upgrade --install polaris polaris/polaris \
        --version "{{e2e-polaris-chart-version}}" --namespace "{{e2e-polaris-namespace}}" \
        --set fullnameOverride=polaris --set image.tag="{{e2e-polaris-chart-version}}" \
        --set persistence.type=relational-jdbc \
        --set persistence.relationalJdbc.secret.name=polaris-postgres-app \
        --set persistence.relationalJdbc.secret.username=username \
        --set persistence.relationalJdbc.secret.password=password \
        --set persistence.relationalJdbc.secret.jdbcUrl=jdbc-uri \
        --set persistence.relationalJdbc.additionalProperties.currentSchema=POLARIS_SCHEMA \
        --set storage.secret.name=polaris-storage \
        --set storage.secret.awsAccessKeyId=AWS_ACCESS_KEY_ID \
        --set storage.secret.awsSecretAccessKey=AWS_SECRET_ACCESS_KEY \
        --set 'features.ENABLE_CATALOG_FEDERATION=true' \
        --set serviceMonitor.enabled=false \
        --wait --timeout=10m

# Create the local Polaris and RustFS credentials.
[private]
e2e-secrets:
    @set -e; \
    source_namespace=""; \
    for namespace in "{{e2e-namespace}}" "{{e2e-polaris-namespace}}" "{{e2e-rustfs-namespace}}"; do \
        if "{{kubectl}}" get secret polaris-storage --namespace "$namespace" >/dev/null 2>&1; then source_namespace="$namespace"; break; fi; \
    done; \
    if [ -n "$source_namespace" ]; then \
        access_key="$("{{kubectl}}" get secret polaris-storage --namespace "$source_namespace" -o jsonpath='{.data.RUSTFS_ACCESS_KEY}' | openssl base64 -d -A)"; \
        secret_key="$("{{kubectl}}" get secret polaris-storage --namespace "$source_namespace" -o jsonpath='{.data.RUSTFS_SECRET_KEY}' | openssl base64 -d -A)"; \
    else \
        access_key="$(openssl rand -hex 16)"; secret_key="$(openssl rand -hex 32)"; \
    fi; \
    for namespace in "{{e2e-namespace}}" "{{e2e-polaris-namespace}}" "{{e2e-rustfs-namespace}}"; do \
        "{{kubectl}}" create secret generic polaris-storage --namespace "$namespace" \
            --from-literal=RUSTFS_ACCESS_KEY="$access_key" --from-literal=RUSTFS_SECRET_KEY="$secret_key" \
            --from-literal=AWS_ACCESS_KEY_ID="$access_key" --from-literal=AWS_SECRET_ACCESS_KEY="$secret_key" \
            --dry-run=client -o yaml | "{{kubectl}}" apply -f -; \
    done
    @set -e; \
    if ! "{{kubectl}}" get secret polaris-admin --namespace "{{e2e-namespace}}" >/dev/null 2>&1; then \
        client_secret="$(openssl rand -hex 32)"; \
        "{{kubectl}}" create secret generic polaris-admin --namespace "{{e2e-namespace}}" \
            --from-literal=client-id=e2e-admin \
            --from-literal=client-secret="$client_secret"; \
    fi

# Install RustFS and create the e2e bucket.
[private]
e2e-storage:
    "{{helm}}" upgrade --install rustfs rustfs/rustfs \
        --version "{{e2e-rustfs-chart-version}}" --namespace "{{e2e-rustfs-namespace}}" \
        --set fullnameOverride=rustfs \
        --set image.rustfs.tag="{{e2e-rustfs-chart-version}}" \
        --set mode.standalone.enabled=true --set mode.distributed.enabled=false \
        --set secret.existingSecret=polaris-storage \
        --set storageclass.name=standard \
        --set storageclass.dataStorageSize=1Gi --set storageclass.logStorageSize=256Mi \
        --wait --timeout=5m
    "{{kubectl}}" create configmap polaris-e2e-iceberg-metadata \
        --namespace "{{e2e-namespace}}" \
        --from-file=iceberg-table-metadata.json=test/e2e/config/iceberg-table-metadata.json \
        --from-file=iceberg-view-metadata.json=test/e2e/config/iceberg-view-metadata.json \
        --dry-run=client -o yaml | "{{kubectl}}" apply -f -
    "{{kubectl}}" delete job rustfs-bootstrap --namespace "{{e2e-namespace}}" --ignore-not-found=true
    "{{kubectl}}" apply --namespace "{{e2e-namespace}}" -f test/e2e/config/rustfs-bootstrap.yaml
    "{{kubectl}}" wait --for=condition=Complete job/rustfs-bootstrap \
        --namespace "{{e2e-namespace}}" --timeout=3m

# Provision the real Polaris server and its PostgreSQL/RustFS dependencies for the e2e suite.
setup-e2e-polaris: e2e-cluster e2e-secrets e2e-database e2e-storage e2e-polaris
