#!/usr/bin/env bash
# oob.sh <service>
#
# Changes a service's objects out of band, with the AWS CLI, between step.sh create and change: tags,
# and an update call the rules cover. The watcher has to tell these from Terraform's own calls, so
# every service that is captured gets some. Each call is logged; a failed one is reported and the
# rest go on. The start and end are appended to times.log.
#
# The services here are those of batch B. Batch A's out-of-band calls were made by hand.
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd)
. "$here/env.sh"
[ $# -eq 1 ] || { echo "usage: oob.sh <service>" >&2; exit 2; }
[ -f "$CAPTURE_DIR/$1/state1.json" ] || { echo "run step.sh $1 create first" >&2; exit 2; }
export AWS_REGION=$CAPTURE_REGION AWS_PAGER=""
oob() { echo "$1 oob $2=$(date -u +%FT%TZ)" >> "$CAPTURE_DIR/times.log"; }
# v <service> <type> <attribute>: an attribute of the first resource of a type in the state after create.
v() { jq -r --arg t "$2" --arg a "$3" '[.values.root_module.resources[] | select(.type==$t) | .values[$a]][0]' "$CAPTURE_DIR/$1/state1.json"; }
x() { echo "+ $*"; "$@" > /dev/null || echo "FAILED: $*"; }
oob "$1" start
case $1 in
appautoscaling)
  x aws application-autoscaling register-scalable-target --service-namespace dynamodb --resource-id table/twa-cap-aas \
    --scalable-dimension dynamodb:table:ReadCapacityUnits --min-capacity 1 --max-capacity 4
  arn=$(v appautoscaling aws_appautoscaling_target arn)
  x aws application-autoscaling tag-resource --resource-arn "$arn" --tags oob=1 ;;
efs)
  fs=$(v efs aws_efs_file_system id); ap=$(v efs aws_efs_access_point id); fsarn=$(v efs aws_efs_file_system arn)
  x aws efs tag-resource --resource-id "$fs" --tags Key=oob,Value=1
  x aws efs untag-resource --resource-id "$fsarn" --tag-keys oob
  x aws efs tag-resource --resource-id "$ap" --tags Key=oob,Value=1
  x aws efs create-tags --file-system-id "$fs" --tags Key=oob2,Value=1
  x aws efs delete-tags --file-system-id "$fs" --tag-keys oob2
  x aws efs put-lifecycle-configuration --file-system-id "$fs" --lifecycle-policies TransitionToIA=AFTER_90_DAYS ;;
kinesis)
  sarn=$(v kinesis aws_kinesis_stream arn); carn=$(v kinesis aws_kinesis_stream_consumer arn)
  x aws kinesis add-tags-to-stream --stream-name twa-cap-stream --tags oob=1
  x aws kinesis remove-tags-from-stream --stream-arn "$sarn" --tag-keys oob
  x aws kinesis tag-resource --resource-arn "$sarn" --tags oob=2
  x aws kinesis tag-resource --resource-arn "$carn" --tags oob=1
  x aws kinesis untag-resource --resource-arn "$carn" --tag-keys oob ;;
firehose)
  x aws firehose tag-delivery-stream --delivery-stream-name twa-cap-delivery --tags Key=oob,Value=1
  x aws firehose untag-delivery-stream --delivery-stream-name twa-cap-delivery --tag-keys oob ;;
sfn)
  m=$(v sfn aws_sfn_state_machine arn); a=$(v sfn aws_sfn_activity id)
  x aws stepfunctions tag-resource --resource-arn "$m" --tags key=oob,value=1
  x aws stepfunctions untag-resource --resource-arn "$m" --tag-keys oob
  x aws stepfunctions tag-resource --resource-arn "$a" --tags key=oob,value=1 ;;
glue)
  acct=$(aws sts get-caller-identity --query Account --output text)
  x aws glue tag-resource --resource-arn "arn:aws:glue:$AWS_REGION:$acct:job/twa-cap-job" --tags-to-add oob=1
  x aws glue untag-resource --resource-arn "arn:aws:glue:$AWS_REGION:$acct:job/twa-cap-job" --tags-to-remove oob
  x aws glue tag-resource --resource-arn "$(v glue aws_glue_registry arn)" --tags-to-add oob=1
  x aws glue tag-resource --resource-arn "$(v glue aws_glue_schema arn)" --tags-to-add oob=1
  x aws glue update-table --database-name twa_cap_db --table-input '{"Name":"twa_cap_table","Description":"oob","TableType":"EXTERNAL_TABLE","StorageDescriptor":{"Location":"s3://twa-cap-nowhere/table/","Columns":[{"Name":"id","Type":"string"}]}}' ;;
wafv2)
  ip=$(v wafv2 aws_wafv2_ip_set id); iparn=$(v wafv2 aws_wafv2_ip_set arn); acl=$(v wafv2 aws_wafv2_web_acl arn)
  tok=$(aws wafv2 get-ip-set --scope REGIONAL --name twa-cap-ipset --id "$ip" --query LockToken --output text)
  x aws wafv2 update-ip-set --scope REGIONAL --name twa-cap-ipset --id "$ip" --addresses 203.0.113.0/24 --lock-token "$tok"
  x aws wafv2 tag-resource --resource-arn "$iparn" --tags Key=oob,Value=1
  x aws wafv2 untag-resource --resource-arn "$iparn" --tag-keys oob
  x aws wafv2 tag-resource --resource-arn "$acl" --tags Key=oob,Value=1 ;;
backup)
  x aws backup tag-resource --resource-arn "$(v backup aws_backup_plan arn)" --tags oob=1
  x aws backup untag-resource --resource-arn "$(v backup aws_backup_plan arn)" --tag-key-list oob
  x aws backup tag-resource --resource-arn "$(v backup aws_backup_vault arn)" --tags oob=1 ;;
batch)
  x aws batch update-job-queue --job-queue twa-cap-queue --priority 5
  x aws batch tag-resource --resource-arn "$(v batch aws_batch_job_queue arn)" --tags oob=1
  x aws batch untag-resource --resource-arn "$(v batch aws_batch_job_queue arn)" --tag-keys oob
  x aws batch tag-resource --resource-arn "$(v batch aws_batch_job_definition arn)" --tags oob=1
  x aws batch tag-resource --resource-arn "$(v batch aws_batch_compute_environment arn)" --tags oob=1 ;;
codebuild)
  x aws codebuild update-project --name twa-cap-project --description oob
  x aws codebuild update-report-group --arn "$(v codebuild aws_codebuild_report_group arn)" --tags key=oob,value=1 "key=twa-capture,value=$CAPTURE_TAG" ;;
codepipeline)
  acct=$(aws sts get-caller-identity --query Account --output text)
  x aws codepipeline tag-resource --resource-arn "arn:aws:codepipeline:$AWS_REGION:$acct:twa-cap-pipeline" --tags key=oob,value=1
  x aws codepipeline untag-resource --resource-arn "arn:aws:codepipeline:$AWS_REGION:$acct:twa-cap-pipeline" --tag-keys oob ;;
cloudtrail)
  t=$(v cloudtrail aws_cloudtrail arn); e=$(v cloudtrail aws_cloudtrail_event_data_store arn)
  x aws cloudtrail add-tags --resource-id "$t" --tags-list Key=oob,Value=1
  x aws cloudtrail remove-tags --resource-id "$t" --tags-list Key=oob
  x aws cloudtrail stop-logging --name twa-cap-trail
  x aws cloudtrail start-logging --name "$t"
  [ "$e" != null ] && x aws cloudtrail add-tags --resource-id "$e" --tags-list Key=oob,Value=1 ;;
ram)
  x aws ram tag-resource --resource-arn "$(v ram aws_ram_permission arn)" --tags key=oob,value=1
  x aws ram untag-resource --resource-arn "$(v ram aws_ram_permission arn)" --tag-keys oob
  x aws ram tag-resource --resource-share-arn "$(v ram aws_ram_resource_share arn)" --tags key=oob,value=1 ;;
scheduler)
  q=$(v scheduler aws_sqs_queue arn); r=$(v scheduler aws_iam_role arn)
  x aws scheduler update-schedule --name twa-cap-schedule --group-name twa-cap-group --schedule-expression 'at(2030-01-01T00:00:00)' \
    --flexible-time-window Mode=OFF --target "Arn=$q,RoleArn=$r" --state DISABLED --description oob
  x aws scheduler update-schedule --name twa-cap-default --schedule-expression 'at(2030-01-01T00:00:00)' \
    --flexible-time-window Mode=OFF --target "Arn=$q,RoleArn=$r" --state DISABLED --description oob
  x aws scheduler tag-resource --resource-arn "$(v scheduler aws_scheduler_schedule_group arn)" --tags Key=oob,Value=1 ;;
globalaccelerator)
  a=$(v globalaccelerator aws_globalaccelerator_accelerator arn); xa=$(v globalaccelerator aws_globalaccelerator_cross_account_attachment arn)
  x aws globalaccelerator tag-resource --resource-arn "$a" --tags Key=oob,Value=1
  x aws globalaccelerator untag-resource --resource-arn "$a" --tag-keys oob
  x aws globalaccelerator tag-resource --resource-arn "$xa" --tags Key=oob,Value=1
  x aws globalaccelerator update-endpoint-group --endpoint-group-arn "$(v globalaccelerator aws_globalaccelerator_endpoint_group arn)" --traffic-dial-percentage 50 ;;
*)
  echo "no out-of-band changes for $1" >&2; exit 2 ;;
esac
oob "$1" end
