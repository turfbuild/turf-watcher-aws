#!/usr/bin/env bash
# wait-for.sh <region> <eventName> <since>
#
# Polls Event history until an event of that name since a time shows up, then prints its time and
# when it was first seen. Use it on the last destroy call before collecting.
set -euo pipefail
[ $# -eq 3 ] || { echo "usage: wait-for.sh <region> <eventName> <since>" >&2; exit 2; }
while true; do
  out=$(aws cloudtrail lookup-events --region "$1" --lookup-attributes "AttributeKey=EventName,AttributeValue=$2" \
    --start-time "$3" --query 'Events[].EventTime' --output text || true)
  if [ -n "$out" ]; then
    echo "$1 $2 eventTimes=[$out] firstSeen=$(date -u +%FT%TZ)"
    break
  fi
  sleep 15
done
