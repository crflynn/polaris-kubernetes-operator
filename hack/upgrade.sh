#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat >&2 <<'EOF'
Usage: hack/upgrade.sh OWNER VERSION RELEASE NAMESPACE [--yes] [-- HELM_UPGRADE_ARGS...]

Without --yes, fetch and diff the target CRDs without changing the cluster.
With --yes, apply and wait for the CRDs, then upgrade the existing Helm release.
EOF
}

if [[ $# -lt 4 || -z "$1" || -z "$2" || -z "$3" || -z "$4" ]]; then
  usage
  exit 2
fi

owner=$1
version=$2
release=$3
namespace=$4
shift 4

confirm=false
if [[ ${1:-} == "--yes" ]]; then
  confirm=true
  shift
fi
if [[ ${1:-} == "--" ]]; then
  shift
fi

helm=${HELM:-helm}
kubectl=${KUBECTL:-kubectl}
chart="oci://ghcr.io/${owner}/charts/polaris-kubernetes-operator"
image="ghcr.io/${owner}/polaris-kubernetes-operator"
crds_file=$(mktemp "${TMPDIR:-/tmp}/polaris-kubernetes-operator-crds.XXXXXX")
trap 'rm -f "$crds_file"' EXIT

"$helm" show crds "$chart" --version "$version" > "$crds_file"
if ! grep -q '^kind: CustomResourceDefinition$' "$crds_file"; then
  echo "No CustomResourceDefinitions found in chart ${version}; refusing to upgrade." >&2
  exit 1
fi

# kubectl diff uses exit status 1 to report differences; statuses above 1 are errors.
if "$kubectl" diff -f "$crds_file"; then
  :
else
  diff_status=$?
  if [[ $diff_status -ne 1 ]]; then
    exit "$diff_status"
  fi
fi

if [[ $confirm != true ]]; then
  echo "CRD diff complete. Review release notes and this diff, then rerun with --yes to apply CRDs and upgrade ${release}."
  exit 0
fi

"$kubectl" apply -f "$crds_file"
"$kubectl" wait --for=condition=Established --timeout="${CRD_WAIT_TIMEOUT:-60s}" -f "$crds_file"
"$helm" upgrade "$release" "$chart" \
  --version "$version" \
  --namespace "$namespace" \
  --wait \
  --timeout "${HELM_TIMEOUT:-5m}" \
  --set "image.repository=${image}" \
  --set "image.tag=${version}" \
  --set "image.digest=" \
  "$@"
