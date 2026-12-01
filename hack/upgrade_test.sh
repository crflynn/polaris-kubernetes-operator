#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT
export UPGRADE_TEST_LOG="$tmp_dir/commands.log"
export FAIL_APPLY=false
mkdir -p "$tmp_dir/bin"

cat > "$tmp_dir/bin/helm" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
if [[ $1 == show && $2 == crds ]]; then
  printf 'apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nmetadata:\n  name: example.test\n'
else
  printf 'helm %s\n' "$*" >> "$UPGRADE_TEST_LOG"
fi
MOCK

cat > "$tmp_dir/bin/kubectl" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
printf 'kubectl %s\n' "$*" >> "$UPGRADE_TEST_LOG"
if [[ $1 == diff ]]; then
  exit 1
fi
if [[ $1 == apply && $FAIL_APPLY == true ]]; then
  exit 7
fi
MOCK
chmod +x "$tmp_dir/bin/helm" "$tmp_dir/bin/kubectl"
export PATH="$tmp_dir/bin:$PATH"
export HELM=helm
export KUBECTL=kubectl

fail() {
  echo "$*" >&2
  exit 1
}

: > "$UPGRADE_TEST_LOG"
"$script_dir/upgrade.sh" owner 1.2.3 release polaris-system > "$tmp_dir/preview.log"
[[ $(wc -l < "$UPGRADE_TEST_LOG") -eq 1 ]] || fail "preview must only diff CRDs"
grep -q '^kubectl diff -f ' "$UPGRADE_TEST_LOG" || fail "preview did not diff CRDs"
grep -q 'rerun with --yes' "$tmp_dir/preview.log" || fail "preview did not explain confirmation"

: > "$UPGRADE_TEST_LOG"
"$script_dir/upgrade.sh" owner 1.2.3 release polaris-system --yes -- --values values.yaml > /dev/null
[[ $(wc -l < "$UPGRADE_TEST_LOG") -eq 4 ]] || fail "confirmed upgrade did not run four ordered operations"
[[ $(sed -n '1p' "$UPGRADE_TEST_LOG") == kubectl\ diff\ -f\ * ]] || fail "CRD diff was not first"
[[ $(sed -n '2p' "$UPGRADE_TEST_LOG") == kubectl\ apply\ -f\ * ]] || fail "CRDs were not applied second"
[[ $(sed -n '3p' "$UPGRADE_TEST_LOG") == kubectl\ wait\ --for=condition=Established\ --timeout=60s\ -f\ * ]] || fail "CRDs were not awaited third"
grep -Fq 'helm upgrade release oci://ghcr.io/owner/charts/polaris-kubernetes-operator --version 1.2.3 --namespace polaris-system --wait --timeout 5m --set image.repository=ghcr.io/owner/polaris-kubernetes-operator --set image.tag=1.2.3 --set image.digest= --values values.yaml' "$UPGRADE_TEST_LOG" || fail "Helm upgrade arguments were not preserved"

: > "$UPGRADE_TEST_LOG"
export FAIL_APPLY=true
if "$script_dir/upgrade.sh" owner 1.2.3 release polaris-system --yes > /dev/null 2>&1; then
  fail "failed CRD apply unexpectedly succeeded"
fi
if grep -q '^helm upgrade ' "$UPGRADE_TEST_LOG"; then
  fail "Helm upgrade ran after CRD apply failed"
fi

echo "upgrade script tests passed"
