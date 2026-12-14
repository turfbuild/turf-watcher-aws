#!/usr/bin/env bash
# Checks that the chart's schema refuses values it must, and that what it renders
# gives the pod no access to the Kubernetes API.
set -euo pipefail

chart=${1:-charts/turf-watcher-aws}
failed=0
ok=(--set engine.url=https://engine.example.com --set 'sources={prod}')

refuse() {
  if helm template x "$chart" "$@" >/dev/null 2>&1; then
    echo "FAIL  the chart accepted: $*"
    failed=1
  else
    echo "PASS  refused: $*"
  fi
}

refuse --set 'sources={prod}'
refuse --set engine.url=https://engine.example.com
refuse --set engine.url=https://engine.example.com --set 'sources={}'
refuse --set engine.url=https://engine.example.com --set 'sources={Prod_East}'
refuse --set engine.url=https://engine.example.com --set 'sources={prod,-prod}'
refuse --set engine.url=https://engine.example.com --set 'sources={prod,prod}'
refuse --set engine.url=https://engine.example.com --set 'sources={a-name-that-is-longer-than-thirty-six-chars}'
refuse --set engine.url=engine.example.com --set 'sources={prod}'
refuse "${ok[@]}" --set token.expirationSeconds=60
refuse "${ok[@]}" --set aws.tokenExpirationSeconds=60
refuse "${ok[@]}" --set aws.roleArn=turf-watcher
refuse "${ok[@]}" --set-string aws.account=1234
refuse "${ok[@]}" --set 'ownPrincipals={turf}'
refuse "${ok[@]}" --set rbac.create=true

if helm template x "$chart" "${ok[@]}" >/dev/null; then
  echo "PASS  accepted: the two required values"
else
  echo "FAIL  the chart refused the two required values"
  failed=1
fi

for values in "$chart"/ci/*.yaml; do
  out=$(helm template x "$chart" -f "$values")
  if grep -qE '^kind: .*(Role|RoleBinding)$' <<<"$out"; then
    echo "FAIL  ${values##*/} renders RBAC"
    failed=1
  elif [ "$(grep -c '^ *automountServiceAccountToken: false$' <<<"$out")" != 2 ]; then
    echo "FAIL  ${values##*/} mounts a token for the Kubernetes API"
    failed=1
  else
    echo "PASS  ${values##*/}: no RBAC, no Kubernetes API token"
  fi
done
exit "$failed"
