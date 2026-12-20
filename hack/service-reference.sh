#!/usr/bin/env bash
# Copies from AWS's service reference, for each service in watcher/service, the
# names of the calls that write. A test there fails unless each is in a rule or
# in one of the service's lists.
#
#   hack/service-reference.sh                 # refresh every copy there is
#   hack/service-reference.sh monitoring sqs  # fetch these, new ones too
#   hack/service-reference.sh --check         # fail if a copy differs from what AWS has now
#
# A copy is named after the service's event source in CloudTrail, as the rules
# are: monitoring.json for monitoring.amazonaws.com. The reference names a
# service by its prefix in IAM, which is not always the same: see prefix.
#
# It reads public pages and needs no credentials, only curl and jq.
set -euo pipefail

dir=$(cd "$(dirname "$0")/.." && pwd)/watcher/service/testdata/reference
url=https://servicereference.us-east-1.amazonaws.com/v1

# prefix is the IAM prefix of the service with this event source, or the
# prefixes of the services that CloudTrail records under it. One prefix may
# stand for several APIs: apigateway has both versions of API Gateway, and
# elasticloadbalancing both kinds of load balancer. And one event source may
# have several prefixes: CloudTrail records Application Auto Scaling's calls as
# autoscaling.amazonaws.com, with "application-autoscaling" in their
# additionalEventData.
prefix() {
  case $1 in
  monitoring) echo cloudwatch ;;
  autoscaling) echo autoscaling application-autoscaling ;;
  *) echo "$1" ;;
  esac
}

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

check=false
sources=()
for arg in "$@"; do
  case $arg in
  --check) check=true ;;
  -*)
    echo "service-reference: unknown flag $arg" >&2
    exit 2
    ;;
  *) sources+=("$arg") ;;
  esac
done
if [ ${#sources[@]} -eq 0 ]; then
  for f in "$dir"/*.json; do
    name=$(basename "$f" .json)
    [ "$name" = identities ] || sources+=("$name")
  done
fi

status=0
for source in "${sources[@]}"; do
  # The writes of each prefix, as one list.
  new=$(for p in $(prefix "$source"); do curl -fsS --retry 3 "$url/$p/$p.json" | jq "$trim"; done |
    jq -s '{service: (map(.service) | join(" ")), writes: (map(.writes[]) | unique)}')
  if $check; then
    if ! diff -u --label "$source.json, the copy" --label "$source.json, at AWS" "$dir/$source.json" - <<<"$new"; then
      echo "service-reference: $source has changed; run hack/service-reference.sh and map the new calls" >&2
      status=1
    fi
  else
    printf '%s\n' "$new" >"$dir/$source.json"
  fi
done
exit "$status"
