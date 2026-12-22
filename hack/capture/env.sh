# shellcheck shell=bash
# Sourced by the capture scripts. Every value can be set in the environment instead.
here=${here:-$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)}
# Where the work directories, logs, raw events and replay output go: one directory a capture, under
# run/ (which git ignores) or outside the repo. Never commit it.
CAPTURE_DIR=${CAPTURE_DIR:-$here/run}
mkdir -p "$CAPTURE_DIR" && CAPTURE_DIR=$(cd "$CAPTURE_DIR" && pwd)
# The region the configs create their resources in.
CAPTURE_REGION=${CAPTURE_REGION:-us-west-2}
# Every region to collect from: the capture's own, and us-east-1 for IAM and the other global services.
CAPTURE_REGIONS=${CAPTURE_REGIONS:-"$CAPTURE_REGION us-east-1"}
# The value of the twa-capture tag on everything the configs create, for the teardown check.
CAPTURE_TAG=${CAPTURE_TAG:-$(date -u +%F)}
# The provider version: the one the rules and identities.json were built from (see the README).
CAPTURE_PROVIDER=${CAPTURE_PROVIDER:-6.75.0}
TERRAFORM=${TERRAFORM:-terraform}
# A shared plugin cache. Run one service at a time: parallel runs that share it have crashed the provider.
TF_PLUGIN_CACHE_DIR=${TF_PLUGIN_CACHE_DIR:-$HOME/.terraform.d/plugin-cache}
export CAPTURE_DIR CAPTURE_REGION CAPTURE_REGIONS CAPTURE_TAG CAPTURE_PROVIDER TERRAFORM TF_PLUGIN_CACHE_DIR
