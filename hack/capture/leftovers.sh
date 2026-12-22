#!/usr/bin/env bash
# leftovers.sh
#
# Lists what still carries the capture's tag (twa-capture=$CAPTURE_TAG) in each of $CAPTURE_REGIONS.
# The tagging API lags by minutes and misses some kinds, and keeps listing some deleted ones for a
# while: check each service's own list call too, and that a listed ARN really exists.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
. "$here/env.sh"
for r in $CAPTURE_REGIONS; do
  aws resourcegroupstaggingapi get-resources --region "$r" --tag-filters "Key=twa-capture,Values=$CAPTURE_TAG" \
    --query 'ResourceTagMappingList[].ResourceARN' --output text | tr '\t' '\n' | sed "/^$/d; s/^/$r /"
done
