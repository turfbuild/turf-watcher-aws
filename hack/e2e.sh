#!/usr/bin/env bash
# jq programs are single-quoted on purpose.
# shellcheck disable=SC2016
# The end-to-end test on a throwaway kind cluster: the chart's watcher between
# fake-signals, an in-memory stand-in for the Turf engine's turf.Signals
# endpoint, and fake-aws, the same for CloudTrail and STS. It calls no real AWS.
#
#   make teste2e            # or hack/e2e.sh
#   KEEP=1 hack/e2e.sh      # keep the cluster afterwards
#
# Needs docker, kind, kubectl, helm and jq. The cluster's kubeconfig stays in
# .e2e/, so the caller's kubeconfig is never touched. The script deletes only the
# cluster that it created.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
work=$root/.e2e
kubeconfig=$work/kubeconfig
cluster=${KIND_CLUSTER_NAME:-turf-watcher-aws-e2e-$(date +%s)}

source_name=aws-e2e
audience=https://signals.e2e.test
provider=hashicorp/aws
role_arn=arn:aws:iam::111122223333:role/turf-watcher
own_provider=arn:aws:iam::111122223333:oidc-provider/turf.e2e.test
watcher_image=turf-watcher-aws:e2e
fakes_image=turf-watcher-aws-fakes:e2e
# renovate: datasource=docker depName=curlimages/curl
curl_image=curlimages/curl:8.23.0

for tool in docker kind kubectl helm jq; do
  command -v "$tool" >/dev/null || { echo "e2e: $tool is not on PATH" >&2; exit 2; }
done
if kind get clusters 2>/dev/null | grep -qx "$cluster"; then
  echo "e2e: kind cluster $cluster already exists; delete it or set KIND_CLUSTER_NAME" >&2
  exit 2
fi
mkdir -p "$work"
rm -f "$kubeconfig"

k() { kubectl --kubeconfig "$kubeconfig" "$@"; }
log() { printf '\n== %s\n' "$*"; }

results=()
failed=0
pass() { results+=("PASS  $1"); echo "PASS  $1"; }
fail() { results+=("FAIL  $1${2:+: $2}"); echo "FAIL  $1${2:+: $2}"; failed=1; }

dump() {
  set +e
  log "diagnostics"
  k get pods -A -o wide
  k -n turf-system describe pods
  echo "--- watcher metrics"; get http://turf-watcher-metrics.turf-system:8080/metrics | grep ^turf_
  echo "--- watcher log"; k -n turf-system logs deploy/turf-watcher --tail=300
  echo "--- fake-signals log"; k -n fakes logs deploy/fakes -c fake-signals --tail=100
  echo "--- fake-aws log"; k -n fakes logs deploy/fakes -c fake-aws --tail=100
  set -e
}

cleanup() {
  local code=$?
  if [ "$failed" = 1 ] || [ "$code" != 0 ]; then dump || true; fi
  if [ "${KEEP:-}" = 1 ]; then
    echo "e2e: kept kind cluster $cluster; kubeconfig $kubeconfig"
  else
    kind delete cluster --name "$cluster" --kubeconfig "$kubeconfig" >/dev/null 2>&1 || true
  fi
  exit "$code"
}

# --- images -----------------------------------------------------------------
log "building images"
docker build -q -t "$watcher_image" --build-arg VERSION=e2e "$root" >/dev/null
docker build -q -t "$fakes_image" -f "$root/hack/fakes.Dockerfile" "$root" >/dev/null
arch=$(docker version -f '{{.Server.Arch}}')
docker pull -q --platform "linux/$arch" "$curl_image" >/dev/null

# --- cluster ----------------------------------------------------------------
log "creating kind cluster $cluster"
created=
for attempt in 1 2 3; do
  if kind create cluster --name "$cluster" --kubeconfig "$kubeconfig" --wait 3m ${KIND_NODE_IMAGE:+--image "$KIND_NODE_IMAGE"}; then
    created=1
    break
  fi
  kind delete cluster --name "$cluster" --kubeconfig "$kubeconfig" >/dev/null 2>&1 || true
  echo "e2e: cluster creation failed (attempt $attempt); retrying in 60s" >&2
  sleep 60
done
[ -n "$created" ] || { echo "e2e: could not create the kind cluster" >&2; exit 1; }
trap cleanup EXIT
# Saved for the node's platform only: kind load docker-image imports every
# platform of a pulled multi-platform image, and Docker's containerd store
# holds just the one it pulled.
for img in "$watcher_image" "$fakes_image" "$curl_image"; do
  docker save --platform "linux/$arch" -o "$work/image.tar" "$img"
  kind load image-archive "$work/image.tar" --name "$cluster" >/dev/null
done
rm -f "$work/image.tar"

# --- the fakes ---------------------------------------------------------------
log "deploying the fakes"
k create namespace fakes >/dev/null
k apply -f - >/dev/null <<EOF
apiVersion: apps/v1
kind: Deployment
metadata: {name: fakes, namespace: fakes}
spec:
  replicas: 1
  selector: {matchLabels: {app: fakes}}
  template:
    metadata: {labels: {app: fakes}}
    spec:
      containers:
        - name: fake-signals
          image: $fakes_image
          imagePullPolicy: Never
          command: [/fake-signals, --source=$source_name, --providers=$provider, --address=:8090]
          readinessProbe: {tcpSocket: {port: 8090}, periodSeconds: 2}
        - name: fake-aws
          image: $fakes_image
          imagePullPolicy: Never
          command: [/fake-aws, --address=:8091]
          readinessProbe: {tcpSocket: {port: 8091}, periodSeconds: 2}
---
apiVersion: v1
kind: Service
metadata: {name: engine, namespace: fakes}
spec:
  selector: {app: fakes}
  ports: [{port: 8090}]
---
apiVersion: v1
kind: Service
metadata: {name: aws, namespace: fakes}
spec:
  selector: {app: fakes}
  ports: [{port: 8091}]
---
# For the fakes' admin endpoints and the watcher's metrics.
apiVersion: v1
kind: Pod
metadata: {name: toolbox, namespace: fakes}
spec:
  containers:
    - name: curl
      image: $curl_image
      imagePullPolicy: Never
      command: [sleep, infinity]
EOF
k -n fakes rollout status deploy/fakes --timeout=180s >/dev/null
k -n fakes wait pod/toolbox --for=condition=Ready --timeout=180s >/dev/null
# A ready pod is not yet reachable through its Service: wait until both answer.
for url in http://engine:8090/ http://aws:8091/; do
  for i in $(seq 60); do
    k -n fakes exec toolbox -- curl -s -o /dev/null "$url" && break
    [ "$i" -lt 60 ] || { echo "$url does not answer" >&2; exit 1; }
    sleep 1
  done
done

# --- helpers ----------------------------------------------------------------
put_json() { # url json
  printf '%s' "$2" | k -n fakes exec -i toolbox -- curl -sS --fail-with-body -X PUT -H 'Content-Type: application/json' --data-binary @- "$1"
}
get() { k -n fakes exec toolbox -- curl -sS --fail-with-body "$1"; }
engine() { put_json "http://engine:8090$1" "$2" >/dev/null; }
aws_fake() { put_json "http://aws:8091$1" "$2" >/dev/null; }
received() { get http://engine:8090/admin/received >"$work/received.json" && cat "$work/received.json"; }
metric() { # series value
  get http://turf-watcher-metrics.turf-system:8080/metrics | grep -qxF "$1 $2"
}
# await seconds description command...: polls until the command succeeds.
await() {
  local secs=$1 what=$2
  shift 2
  local end=$((SECONDS + secs))
  while [ $SECONDS -lt $end ]; do
    if "$@" >/dev/null 2>&1; then pass "$what"; return 0; fi
    sleep 2
  done
  if "$@" >/dev/null 2>&1; then pass "$what"; return 0; fi
  fail "$what" "not within ${secs}s"
}
pod_field() { k -n turf-system get pod -l app.kubernetes.io/instance=turf-watcher -o jsonpath="{.items[0].$1}"; }
ready() { [ "$(pod_field 'status.conditions[?(@.type=="Ready")].status')" = True ]; }
not_ready() { [ "$(pod_field 'status.conditions[?(@.type=="Ready")].status')" = False ]; }


# The watched objects, as a message names them.
object() { printf '{"resource_type":"%s","identity":%s}' "$1" "$2"; }
id_function=$(object aws_lambda_function '{"function_name":"hello","region":"us-west-2","account_id":"111122223333"}')
id_parameter=$(object aws_ssm_parameter '{"account_id":"111122223333","name":"/app/level","region":"us-west-2"}')
id_role=$(object aws_iam_role '{"account_id":"111122223333","name":"deployer"}')
id_group=$(object aws_cloudwatch_log_group '{"account_id":"111122223333","name":"/aws/lambda/hello","region":"us-west-2"}')
id_foreign=$(object aws_lambda_function '{"account_id":"444455556666","function_name":"hello","region":"us-west-2"}')
# No rule for its type, and the parameter's identity.
id_unmapped=$(object aws_example '{"account_id":"111122223333","name":"/app/level","region":"us-west-2"}')
rv_function='' rv_parameter='' rv_role=''
# The watch set, with the versions that the engine was last told.
watch_set() {
  engine /admin/watch-set "$(jq -n -c --arg provider "$provider" \
    --argjson f "$id_function" --arg rf "$rv_function" --argjson p "$id_parameter" --arg rp "$rv_parameter" --argjson r "$id_role" --arg rr "$rv_role" \
    --argjson g "$id_group" --argjson x "$id_foreign" --argjson u "$id_unmapped" \
    '{provider: $provider, items: [
       $f + {resource_version: $rf}, $p + {resource_version: $rp}, $r + {resource_version: $rr}, $g, $x, $u]}')"
}

ada='{"type":"IAMUser","arn":"arn:aws:iam::111122223333:user/ada"}'
turf_run='{"type":"AssumedRole","arn":"arn:aws:sts::111122223333:assumed-role/turf/run-1","sessionContext":{
  "sessionIssuer":{"type":"Role","arn":"arn:aws:iam::111122223333:role/turf"},
  "webIdFederationData":{"federatedProvider":"'$own_provider'"}}}'
# call caller source name region parameters [error code]: records one API call.
# Each has a marker that must never reach the engine or a log.
call() {
  aws_fake /admin/events "$(jq -n -c --argjson who "$1" --arg source "$2.amazonaws.com" --arg name "$3" --arg region "$4" \
    --argjson params "$5" --arg error "${6:-}" \
    '[{userIdentity: $who, eventSource: $source, eventName: $name, awsRegion: $region,
       requestParameters: ($params + {note: "e2e-request-content"})} + (if $error == "" then {} else {errorCode: $error} end)]')"
}

# jq over what the fake engine received. Objects are compared as compact JSON
# text, key order included: they must come back exactly as given.
rq() { received | jq -e "$@"; }
signals='[.posts[].events[] | select(.type == "build.turf.signal") | .data + {at: .time}]'
signal_has() { # object, jq condition on .data
  rq --arg id "$1" "$signals | any(.[]; ({resource_type, identity} | tojson) == \$id and ($2))"
}
no_signal_for() { received | jq -e --arg id "$1" "$signals | all(.[]; ({resource_type, identity} | tojson) != \$id)"; }
uncovered() { # object, jq condition on the item
  rq --arg id "$1" "[.posts[].events[] | select(.type == \"build.turf.resync\") | .data.items[]
    | select(({resource_type, identity} | tojson) == \$id) | select(.uncovered == true and (.absent | not) and ($2))] | length > 0"
}
heartbeats() { received | jq '[.posts[].events[] | select(.type == "build.turf.heartbeat")] | length'; }
real_signals() { received | jq "$signals | map(select(.echo != true)) | length"; }
check() { # description command...
  local what=$1
  shift
  if "$@" >/dev/null 2>&1; then pass "$what"; else fail "$what"; fi
}

# --- the watcher ------------------------------------------------------------
log "installing the chart"
watch_set
cat >"$work/values.yaml" <<EOF
engine: {url: "http://engine.fakes.svc:8090"}
sources: [$source_name]
token: {audience: "$audience"}
ownPrincipals: ["$own_provider"]
aws: {roleArn: "$role_arn"}
image: {repository: turf-watcher-aws, tag: e2e, pullPolicy: Never}
extraArgs: [--heartbeat=5s, --poll=2s, --log-level=debug]
extraEnv:
  - {name: AWS_ENDPOINT_URL_CLOUDTRAIL, value: "http://aws.fakes.svc:8091"}
  - {name: AWS_ENDPOINT_URL_STS, value: "http://aws.fakes.svc:8091"}
EOF
helm --kubeconfig "$kubeconfig" install turf-watcher "$root/charts/turf-watcher-aws" \
  --namespace turf-system --create-namespace -f "$work/values.yaml" >"$work/helm-install.txt"
subject=system:serviceaccount:turf-system:turf-watcher
check "NOTES print the token's subject" grep -q "  $subject" "$work/helm-install.txt"

await 180 "the watcher becomes Ready" ready
get http://aws:8091/admin/calls >"$work/calls.json"
check "the pod's token was traded for the role, with the right audience and subject" \
  jq -e --arg role "$role_arn" --arg sub "$subject" \
  '.web_identities | any(.role == $role and (.claims.aud | index("sts.amazonaws.com")) and .claims.sub == $sub)' "$work/calls.json"
check "every request to AWS is signed with the role's credentials" jq -e '.access_keys == ["FAKEFROMWEBIDENTITY"]' "$work/calls.json"
check "the regions read are the watched objects'" jq -e '.lookups | keys == ["us-east-1", "us-west-2"]' "$work/calls.json"
mounts=$(pod_field 'spec.containers[0].volumeMounts[*].mountPath')
if [[ $mounts == *kubernetes.io* ]]; then fail "the pod has no Kubernetes API token" "$mounts"; else pass "the pod has no Kubernetes API token"; fi
await 30 "the engine's token reaches it as a bearer token" \
  rq '[.posts[].headers.Authorization[0]] | length > 0 and all(startswith("Bearer ey"))'
await 30 "heartbeats arrive (at least 2)" rq '[.posts[].events[] | select(.type == "build.turf.heartbeat")] | length >= 2'
await 30 "an object of another account is uncovered, with the reason" uncovered "$id_foreign" '.reason == "another account"'
await 30 "an object whose type has no rule is uncovered, with the reason" uncovered "$id_unmapped" '.reason == "no rule for aws_example"'

log "signals"
call "$ada" lambda UpdateFunctionConfiguration20150331v2 us-west-2 '{"functionName":"hello"}'
await 60 "a function: a signal with the exact identity, the caller and a version" \
  signal_has "$id_function" '.managers == ["arn:aws:iam::111122223333:user/ada"] and (.resource_version | test("^20.*Z/")) and .echo != true and (.kinds // []) == []'
call "$ada" ssm PutParameter us-west-2 '{"name":"/app/level","overwrite":true}'
await 60 "a parameter: a signal" signal_has "$id_parameter" 'true'
check "and none for another type with the same identity" no_signal_for "$id_unmapped"
call "$ada" iam UpdateAssumeRolePolicy us-east-1 '{"roleName":"deployer"}'
await 60 "a role, recorded in us-east-1: a signal" signal_has "$id_role" 'true'
call "$turf_run" lambda UpdateFunctionConfiguration20150331v2 us-west-2 '{"functionName":"hello"}'
await 60 "the same function changed by Turf's own role: an echo with no version" \
  signal_has "$id_function" '.echo == true and (.resource_version // "") == "" and .managers == ["arn:aws:sts::111122223333:assumed-role/turf/run-1"]'

call "$ada" lambda CreateFunctionUrlConfig us-west-2 '{"functionName":"hello"}'
call "$ada" lambda StopDurableExecution us-west-2 '{"functionName":"hello"}'
call "$ada" logs DeleteLogGroup us-west-2 '{"logGroupName":"/aws/lambda/hello"}' AccessDenied
call "$ada" logs CreateLogStream us-west-2 '{"logGroupName":"/aws/lambda/hello","logStreamName":"s"}'
call "$ada" logs ReinventLogGroup us-west-2 '{"logGroupName":"/aws/lambda/hello"}'
real=$(real_signals)
await 60 "a call that writes something no rule covers is counted" metric 'turf_watcher_aws_events_total{outcome="not_mapped",region="us-west-2"}' 1
await 30 "a call that changes nothing a configuration holds is counted" metric 'turf_watcher_aws_events_total{outcome="ignored",region="us-west-2"}' 1
await 30 "a call that the rules miss is counted" metric 'turf_watcher_aws_events_total{outcome="no_rule",region="us-west-2"}' 1
await 30 "a failed call is counted" metric 'turf_watcher_aws_events_total{outcome="failed",region="us-west-2"}' 1
await 30 "a call on something not watched is counted" metric 'turf_watcher_aws_events_total{outcome="unmatched",region="us-west-2"}' 1
sleep 5
check "none of them is signalled for the log group" no_signal_for "$id_group"
if [ "$(real_signals)" = "$real" ]; then pass "nor for the function that one of them names"; else fail "nor for the function that one of them names"; fi
await 15 "nothing stays behind" metric 'turf_watcher_aws_region_behind{region="us-west-2"}' 0

# --- a restart ---------------------------------------------------------------
log "a restart"
# The engine answers the last version it was told for each object.
rv() { received | jq -r --arg id "$1" "$signals | map(select(({resource_type, identity} | tojson) == \$id and (.resource_version // \"\") != \"\")) | last.resource_version"; }
rv_function=$(rv "$id_function") rv_parameter=$(rv "$id_parameter") rv_role=$(rv "$id_role")
watch_set
sleep 3
before=$(real_signals)
old_uid=$(pod_field metadata.uid)
k -n turf-system rollout restart deploy/turf-watcher >/dev/null
k -n turf-system rollout status deploy/turf-watcher --timeout=180s >/dev/null
if [ "$(pod_field metadata.uid)" != "$old_uid" ]; then pass "the watcher restarted and is Ready"; else fail "the watcher restarted and is Ready"; fi
await 60 "the last hour is read again" metric 'turf_watcher_aws_events_total{outcome="known",region="us-west-2"}' 2
sleep 10
after=$(real_signals)
if [ "$after" = "$before" ]; then pass "no signal is repeated"; else fail "no signal is repeated" "$before before, $after after"; fi
call "$ada" lambda UpdateFunctionCode20150331v2 us-west-2 '{"functionName":"hello"}'
await 60 "a change after the restart is signalled" \
  rq --arg id "$id_function" --arg rv "$rv_function" "$signals | any(.[]; ({resource_type, identity} | tojson) == \$id and (.resource_version // \"\") > \$rv)"

# --- a denied region -----------------------------------------------------------
log "a denied region"
newer() { # object, version: a signal with a later one
  rq --arg id "$1" --arg rv "$2" "$signals | any(.[]; ({resource_type, identity} | tojson) == \$id and (.resource_version // \"\") > \$rv)"
}
# Two numbers of heartbeats, 15 seconds apart.
beats() { heartbeats; sleep 15; heartbeats; }
pod_uid=$(pod_field metadata.uid)
aws_fake /admin/denied '["us-east-1"]'
await 60 "the role is uncovered, with the region" uncovered "$id_role" '.reason | contains("us-east-1")'
await 120 "the watcher is not Ready" not_ready
{ read -r before; read -r after; } < <(beats)
if [ "$after" -gt "$before" ]; then pass "heartbeats go on for the other region"; else fail "heartbeats go on for the other region" "$before, then $after"; fi
call "$ada" ssm DeleteParameter us-west-2 '{"name":"/app/level"}'
await 60 "the other region is still signalled" newer "$id_parameter" "$rv_parameter"

aws_fake /admin/denied '["us-east-1", "us-west-2"]'
await 60 "with every region denied, the function is uncovered too" uncovered "$id_function" '.reason | contains("us-west-2")'
sleep 6
{ read -r before; read -r after; } < <(beats)
if [ "$after" = "$before" ]; then pass "heartbeats stop"; else fail "heartbeats stop" "$before, then $after"; fi

call "$ada" iam DeleteRole us-east-1 '{"roleName":"deployer"}'
aws_fake /admin/denied '[]'
await 120 "allowed again: the watcher is Ready" ready
await 60 "what happened meanwhile is signalled" newer "$id_role" "$rv_role"
await 60 "the role is reported in sight again, at a version" \
  rq --arg id "$id_role" '[.posts[].events[] | select(.type == "build.turf.resync") | .data.items[] | select(({resource_type, identity} | tojson) == $id)]
    | last | (.uncovered | not) and (.absent | not) and (.resource_version // "") != ""'
before=$(heartbeats)
await 30 "heartbeats resume" rq --argjson n "$before" '[.posts[].events[] | select(.type == "build.turf.heartbeat")] | length > $n'
if [ "$(pod_field metadata.uid)" = "$pod_uid" ] && [ "$(pod_field 'status.containerStatuses[0].restartCount')" = 0 ]; then
  pass "the same pod throughout, no restart"
else
  fail "the same pod throughout, no restart"
fi

# --- what left ------------------------------------------------------------------
received >/dev/null
check "no protocol violations recorded by the fake" jq -e '.violations == []' "$work/received.json"
k -n turf-system logs deploy/turf-watcher >"$work/watcher.log"
if grep -q e2e-request-content "$work/received.json" "$work/watcher.log"; then
  fail "no request content reaches the engine or the log"
else
  pass "no request content reaches the engine or the log"
fi

# --- summary ----------------------------------------------------------------
log "summary"
printf '%s\n' "${results[@]}"
if [ "$failed" = 0 ]; then
  echo "e2e: PASS (${#results[@]} checks)"
else
  echo "e2e: FAIL" >&2
  exit 1
fi
