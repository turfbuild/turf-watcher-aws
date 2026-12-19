#!/usr/bin/env bash
# Copies from the AWS provider the attributes of every identity it declares,
# into watcher/service/testdata/reference/identities.json. A test there fails
# unless each type has a rule, a reason not to, or is listed as not mapped yet.
#
#   hack/identities.sh            # the latest version of hashicorp/aws
#   hack/identities.sh 6.75.0     # a given one
#   hack/identities.sh --check    # fail if the copy differs from the latest
#
# It needs tofu (or TOFU=terraform) and jq, and downloads the provider into a
# temporary directory. No credentials.
set -euo pipefail

dir=$(cd "$(dirname "$0")/.." && pwd)/watcher/service/testdata/reference
tofu=${TOFU:-tofu}

check=false
version=
for arg in "$@"; do
  case $arg in
  --check) check=true ;;
  *) version=$arg ;;
  esac
done

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
constraint=
if [ -n "$version" ]; then
  constraint=", version = \"$version\""
fi
cat >"$work/main.tf" <<HCL
terraform {
  required_providers {
    aws = { source = "hashicorp/aws"$constraint }
  }
}
HCL
"$tofu" -chdir="$work" init -input=false -backend=false >/dev/null
"$tofu" -chdir="$work" version -json | jq -r '"identities: hashicorp/aws \(.provider_selections | to_entries[] | select(.key | endswith("hashicorp/aws")) | .value)"' >&2

# One line for each type, its attributes in order.
# shellcheck disable=SC2016 # a jq program
trim='
  [.provider_schemas | to_entries[] | select(.key | endswith("/hashicorp/aws")) | .value.resource_identity_schemas
    | to_entries[] | "  \(.key | tojson): [\(.value.attributes | keys | map(tojson) | join(", "))]"]
  | sort | "{\n" + join(",\n") + "\n}"'
new=$("$tofu" -chdir="$work" providers schema -json | jq -r "$trim")
if [ "$(wc -l <<<"$new")" -lt 100 ]; then
  echo "identities: the provider declares too few identities; is this the right provider?" >&2
  exit 1
fi

if $check; then
  if ! diff -u --label "identities.json, the copy" --label "identities.json, the provider" "$dir/identities.json" - <<<"$new"; then
    echo "identities: the provider has changed; run hack/identities.sh and map or list the new types" >&2
    exit 1
  fi
else
  printf '%s\n' "$new" >"$dir/identities.json"
fi
