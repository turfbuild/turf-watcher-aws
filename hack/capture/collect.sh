#!/usr/bin/env bash
# collect.sh <start> <end>
#
# Saves every write event between two times (ISO 8601, UTC) in each of $CAPTURE_REGIONS, as
# $CAPTURE_DIR/raw-<region>.json: an array of CloudTrailEvent strings, exactly as Event history has
# them. These are NOT scrubbed; they stay in $CAPTURE_DIR. Take <start> and <end> from times.log,
# and wait until the last destroy shows up first (wait-for.sh), which takes about three minutes.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
. "$here/env.sh"
[ $# -eq 2 ] || { echo "usage: collect.sh <start> <end>" >&2; exit 2; }
mkdir -p "$CAPTURE_DIR"
for r in $CAPTURE_REGIONS; do
  out=$CAPTURE_DIR/raw-$r.json
  aws cloudtrail lookup-events --region "$r" --lookup-attributes AttributeKey=ReadOnly,AttributeValue=false \
    --start-time "$1" --end-time "$2" --output json --query 'Events[].CloudTrailEvent' > "$out"
  echo "$r $(jq length "$out") events"
done
