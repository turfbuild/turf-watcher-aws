#!/usr/bin/env bash
# replay.sh <lookback>
#
# Replays the capture through the real watcher. It builds fake-signals from a turf-watcher-go
# checkout ($TURF_WATCHER_GO, default ../turf-watcher-go) and turf-watcher-aws from this repo, serves
# $CAPTURE_DIR/watch-set.json (from watchset.py) as the engine would, runs the watcher with a lookback
# that reaches back past the capture's first step (such as 3h), and stops both once the watcher has
# sent its startup resync. What the engine would have received goes to received.json, and the logs
# to fake-signals.log and watcher.log. Then run check.py.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
. "$here/env.sh"
[ $# -eq 1 ] || { echo "usage: replay.sh <lookback>" >&2; exit 2; }
repo=$(cd "$here/../.." && pwd)
go_lib=${TURF_WATCHER_GO:-$repo/../turf-watcher-go}
[ -f "$CAPTURE_DIR/watch-set.json" ] || { echo "run watchset.py first" >&2; exit 2; }
bin=$CAPTURE_DIR/bin
mkdir -p "$bin"
(cd "$go_lib" && go build -o "$bin/fake-signals" ./cmd/fake-signals)
(cd "$repo" && go build -o "$bin/turf-watcher-aws" ./cmd/turf-watcher-aws)

port=${REPLAY_PORT:-18090}
source=aws-capture
"$bin/fake-signals" -address "127.0.0.1:$port" -source "$source" -watch-set "$CAPTURE_DIR/watch-set.json" \
  > "$CAPTURE_DIR/fake-signals.log" 2>&1 &
fake=$!
trap 'kill $fake ${watcher:-} 2>/dev/null || true' EXIT
sleep 1
AWS_REGION=$CAPTURE_REGION "$bin/turf-watcher-aws" --engine-url "http://127.0.0.1:$port" --source "$source" \
  --lookback "$1" --probe-address 127.0.0.1:18081 --metrics-address 127.0.0.1:18080 \
  --log-format text --log-level debug > "$CAPTURE_DIR/watcher.log" 2>&1 &
watcher=$!
for _ in $(seq 1 300); do
  grep -q 'msg="resync sent"' "$CAPTURE_DIR/watcher.log" && break
  kill -0 $watcher 2>/dev/null || { echo "the watcher stopped; see $CAPTURE_DIR/watcher.log" >&2; exit 1; }
  sleep 1
done
grep -q 'msg="resync sent"' "$CAPTURE_DIR/watcher.log" || { echo "no resync after 5 minutes; see $CAPTURE_DIR/watcher.log" >&2; exit 1; }
curl -fsS "http://127.0.0.1:$port/admin/received" > "$CAPTURE_DIR/received.json"
grep -E 'level=(WARN|ERROR)' "$CAPTURE_DIR/watcher.log" | cut -c1-240 || true
echo "received: $(jq '[.posts[].events[]] | length' "$CAPTURE_DIR/received.json") signals; now run check.py"
