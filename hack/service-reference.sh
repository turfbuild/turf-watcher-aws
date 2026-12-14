#!/usr/bin/env bash
# Copies from AWS's service reference, for each service in watcher/service, the
# names of the calls that write. A test there fails unless each is in a rule or
# in one of the service's lists.
#
#   hack/service-reference.sh           # refresh the copies
#   hack/service-reference.sh --check   # fail if one differs from what AWS has now
#
# It reads public pages and needs no credentials, only curl and jq.
set -euo pipefail

dir=$(cd "$(dirname "$0")/.." && pwd)/watcher/service/testdata/reference
url=https://servicereference.us-east-1.amazonaws.com/v1

# An action is a permission, and an operation is a call, which is what
# CloudTrail records. So: every operation that a writing action of the service
# allows, and every writing action that allows no operation.
# shellcheck disable=SC2016 # a jq program
trim='
  .Name as $service
  | ([.Actions[] | select(.Annotations.Properties | .IsWrite or .IsPermissionManagement or .IsTaggingOnly) | .Name]) as $writes
  | ([.Operations[] | {name: .Name, by: [.AuthorizedActions[]? | select(.Service == $service) | .Name | select(IN($writes[]))]}
      | select(.by != [])]) as $operations
  | {service: $service, writes: ([$operations[].name] + ($writes - [$operations[].by[]]) | unique)}'

status=0
for service in lambda iam ssm s3 logs ec2 kms; do
  new=$(curl -fsS --retry 3 "$url/$service/$service.json" | jq "$trim")
  if [ "${1:-}" = --check ]; then
    if ! diff -u --label "$service.json, the copy" --label "$service.json, at AWS" "$dir/$service.json" - <<<"$new"; then
      echo "service-reference: $service has changed; run hack/service-reference.sh and map the new calls" >&2
      status=1
    fi
  else
    printf '%s\n' "$new" >"$dir/$service.json"
  fi
done
exit "$status"
