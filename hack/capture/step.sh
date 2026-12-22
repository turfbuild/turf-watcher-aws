#!/usr/bin/env bash
# step.sh <service> <create|change|destroy>
#
# Runs one step of a capture for configs/<service>, in a work directory under $CAPTURE_DIR, and
# appends the step's start and end times to times.log there. create applies with phase=1, change
# with phase=2, destroy destroys. The state after create and change is kept as state1.json and
# state2.json, which watchset.py reads.
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd)
. "$here/env.sh"
[ $# -eq 2 ] || { echo "usage: step.sh <service> <create|change|destroy>" >&2; exit 2; }
svc=$1
[ -f "$here/configs/$svc/main.tf" ] || { echo "no config: configs/$svc" >&2; exit 2; }
dir=$CAPTURE_DIR/$svc
mkdir -p "$dir" "$TF_PLUGIN_CACHE_DIR"
cp "$here/configs/$svc/main.tf" "$dir/main.tf"
sed -e "s/@PROVIDER@/$CAPTURE_PROVIDER/" -e "s/@REGION@/$CAPTURE_REGION/" -e "s/@TAG@/$CAPTURE_TAG/" \
  "$here/provider.tf.tmpl" > "$dir/provider.tf"
cd "$dir" || exit 1
if [ ! -d .terraform ]; then
  "$TERRAFORM" init -input=false -no-color > init.log 2>&1 || { echo "init failed: $dir/init.log" >&2; exit 1; }
fi
start=$(date -u +%FT%TZ)
rc=0
case $2 in
create)
  "$TERRAFORM" apply -auto-approve -input=false -no-color > apply1.log 2>&1 || rc=$?
  "$TERRAFORM" show -json > state1.json ;;
change)
  "$TERRAFORM" apply -auto-approve -input=false -no-color -var phase=2 > apply2.log 2>&1 || rc=$?
  "$TERRAFORM" show -json > state2.json ;;
destroy)
  "$TERRAFORM" destroy -auto-approve -input=false -no-color -var phase=2 > destroy.log 2>&1 || rc=$? ;;
*)
  echo "usage: step.sh <service> <create|change|destroy>" >&2; exit 2 ;;
esac
echo "$svc $2 start=$start end=$(date -u +%FT%TZ) rc=$rc" >> "$CAPTURE_DIR/times.log"
echo "$svc $2 rc=$rc"
exit $rc
