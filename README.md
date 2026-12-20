# Turf watcher for AWS

Turf watcher for AWS reads the CloudTrail event history of one AWS account for the objects
that Turf workspaces manage there through the `hashicorp/aws` provider, and tells the Turf
engine when somebody changes one. The engine confirms each change by reading the resource
through its provider before it reports drift. The watcher needs one AWS permission,
`cloudtrail:LookupEvents`, and it only dials out: nothing connects to it but the kubelet's
probes and a metrics scraper.

Event history is on in every account and costs nothing. There is no trail, bucket or queue to
set up.

> The watcher needs Turf 1.7.1 or later. An older engine does not say which type of resource
> an object is, and the watcher stays not ready and says so.

## How it fits

1. An operator registers a **drift source** at the engine for the account:

   ```sh
   turf-engine drift source add prod --provider hashicorp/aws --description "AWS 111122223333"
   ```

2. A workspace **binds** its provider configuration to the source. With the Turf MCP server,
   that is one call to the `drift` tool:

   ```json
   { "enabled": true, "sources": [ { "provider": "aws", "source": "prod" } ] }
   ```

   One source binds to one configuration. A workspace with `aws` and `aws.us_east_1` for the
   same account needs two sources, and one watcher feeds both (`sources`).

3. **The watcher feeds the source.** The engine gives it the **watch set**: the resource type
   and the identity of every object that the workspaces manage. It reads event history in
   the regions that those objects are in, finds the calls that wrote one of them, and posts a
   signal with the object's type and identity and who made the call. Every 30 seconds it posts a
   heartbeat, and it reports the objects it cannot watch as **uncovered**, which leaves them
   to the engine's own sweep. Its first report also lists the ones it can.

There is nothing to configure about what is watched. The watch set says it.

The wire contract is in the
[watcher library](https://github.com/turfbuild/turf-watcher-go/blob/main/docs/protocol.md).

## Install

```sh
helm install turf-watcher oci://ghcr.io/turfbuild/charts/turf-watcher-aws \
  --namespace turf-system --create-namespace \
  --set engine.url=https://signals.example.com \
  --set 'sources={prod}'
```

`engine.url` is the engine's ingress, or the authenticating proxy in front of it. The pod
becomes ready once it has signed in to AWS, read a watch set, and read each region once:

```sh
kubectl -n turf-system rollout status deployment/turf-watcher
```

Run one watcher for each account. CloudTrail allows an account two `LookupEvents` requests a
second in each region. The watcher uses at most one, and a second watcher would use the other.

## Signing in to AWS

The watcher uses the AWS SDK's own chain of credentials, and holds no key. The role it uses
needs this and nothing else:

```json
{ "Version": "2012-10-17",
  "Statement": [ { "Effect": "Allow", "Action": "cloudtrail:LookupEvents", "Resource": "*" } ] }
```

[`examples/iam-role`](examples/iam-role) creates it with Terraform or OpenTofu, for each of these:

| On | Set |
|---|---|
| EKS with Pod Identity | nothing: associate the role with the chart's service account |
| EKS with IRSA | `serviceAccount.annotations."eks.amazonaws.com/role-arn"` |
| any other cluster | `aws.roleArn`: the chart projects a service account token for `sts.amazonaws.com`, and AWS trades it for the role. AWS has to be able to reach the cluster's issuer. |

In AWS GovCloud (US) and China, and in any other partition but `aws`, also set `aws.region` to a
region of the partition. It says where to sign in, not what to watch. With `aws.account` set it
also says which partition the account is in, and so in which region its calls to IAM are
recorded. The watcher is tested against the `aws` partition alone. For the others it takes the
regions from the AWS SDK's tables.

Without `aws.account`, the watcher asks STS which account its credentials are for. That needs
no permission.

## Signing in to the engine

The watcher sends a bearer token on every request: a projected service account token for its
own service account, minted for `token.audience` (default: `engine.url`) and rotated by the
kubelet. The engine checks no credential itself. If the watcher is not in the engine's own
cluster, put a proxy in front of the engine that verifies the token and admits it to the two
paths of each of the sources. The
[Envoy example](https://github.com/turfbuild/turf-watcher-kubernetes/tree/main/examples/envoy)
of Turf watcher for Kubernetes does this for one source, and the install notes print the
subject and the audience that it needs.

## Turf's own changes

A run by Turf writes to AWS as well, and its calls are in event history like anybody's. Name
the principals that only Turf uses in `ownPrincipals`, and their changes are posted as
**echoes**, which the engine does not read:

```yaml
ownPrincipals:
  - arn:aws:iam::111122223333:role/ci/turf                       # a role, for all its sessions
  - arn:aws:iam::111122223333:oidc-provider/turf.example.com     # every session an issuer federated
```

A role's ARN has its path. The default is empty: every change is confirmed, at the cost of a
read for each object that a run changes. List nothing that a person or another tool can also
use, since a change by one of these is not looked at.

## What is covered

The watcher matches by rule. For each resource type it knows, a rule says which API calls write
it and where in the call its identity is, and the watcher compares that identity with the watch
set exactly. It never guesses from names, so a type without a rule is reported as uncovered, and
the engine's sweep keeps reading it.

| Service | Resource types |
|---|---|
| Lambda | `aws_lambda_alias`, `aws_lambda_capacity_provider`, `aws_lambda_event_source_mapping`, `aws_lambda_function`, `aws_lambda_function_scaling_config`, `aws_lambda_layer_version`, `aws_lambda_permission`, `aws_lambda_resource_policy` |
| IAM | `aws_iam_access_key`, `aws_iam_group`, `aws_iam_group_policy_attachment`, `aws_iam_instance_profile`, `aws_iam_openid_connect_provider`, `aws_iam_outbound_web_identity_federation`, `aws_iam_policy`, `aws_iam_policy_attachment`, `aws_iam_role`, `aws_iam_role_policy`, `aws_iam_role_policy_attachment`, `aws_iam_saml_provider`, `aws_iam_service_linked_role`, `aws_iam_user`, `aws_iam_user_policy`, `aws_iam_user_policy_attachment` |
| Systems Manager | `aws_ssm_association`, `aws_ssm_document`, `aws_ssm_maintenance_window`, `aws_ssm_maintenance_window_target`, `aws_ssm_maintenance_window_task`, `aws_ssm_parameter`, `aws_ssm_patch_baseline`, `aws_ssm_patch_group`, `aws_ssm_service_setting` |
| S3 | `aws_s3_bucket`, `aws_s3_bucket_acl`, `aws_s3_bucket_cors_configuration`, `aws_s3_bucket_lifecycle_configuration`, `aws_s3_bucket_logging`, `aws_s3_bucket_metadata_configuration`, `aws_s3_bucket_notification`, `aws_s3_bucket_ownership_controls`, `aws_s3_bucket_policy`, `aws_s3_bucket_public_access_block`, `aws_s3_bucket_server_side_encryption_configuration`, `aws_s3_bucket_versioning`, `aws_s3_bucket_website_configuration` |
| CloudWatch Logs | `aws_cloudwatch_log_account_policy`, `aws_cloudwatch_log_anomaly_detector`, `aws_cloudwatch_log_data_protection_policy`, `aws_cloudwatch_log_delivery`, `aws_cloudwatch_log_delivery_destination`, `aws_cloudwatch_log_delivery_destination_policy`, `aws_cloudwatch_log_delivery_source`, `aws_cloudwatch_log_destination`, `aws_cloudwatch_log_destination_policy`, `aws_cloudwatch_log_group`, `aws_cloudwatch_log_index_policy`, `aws_cloudwatch_log_metric_filter`, `aws_cloudwatch_log_resource_policy`, `aws_cloudwatch_log_s3_table_integration_source`, `aws_cloudwatch_log_storage_tier_policy`, `aws_cloudwatch_log_stream`, `aws_cloudwatch_log_subscription_filter`, `aws_cloudwatch_log_transformer`, `aws_cloudwatch_query_definition` |
| EC2 and VPC | `aws_ami_launch_permission`, `aws_default_security_group`, `aws_default_vpc`, `aws_ebs_encryption_by_default`, `aws_ebs_snapshot_block_public_access`, `aws_ebs_volume`, `aws_ebs_volume_copy`, `aws_ec2_capacity_manager`, `aws_ec2_image_block_public_access`, `aws_ec2_network_insights_access_scope`, `aws_ec2_secondary_network`, `aws_ec2_secondary_subnet`, `aws_ec2_serial_console_access`, `aws_ec2_transit_gateway_metering_policy`, `aws_ec2_transit_gateway_policy_table_entry`, `aws_ec2_transit_gateway_route`, `aws_ec2_transit_gateway_route_table_propagation`, `aws_eip`, `aws_flow_log`, `aws_instance`, `aws_internet_gateway`, `aws_key_pair`, `aws_launch_template`, `aws_nat_gateway`, `aws_network_acl`, `aws_network_acl_rule`, `aws_network_interface`, `aws_route`, `aws_route_table`, `aws_route_table_association`, `aws_security_group`, `aws_subnet`, `aws_volume_attachment`, `aws_vpc`, `aws_vpc_encryption_control`, `aws_vpc_endpoint`, `aws_vpc_endpoint_route_table_association`, `aws_vpc_security_group_egress_rule`, `aws_vpc_security_group_ingress_rule`, `aws_vpc_security_group_vpc_association` |
| KMS | `aws_kms_alias`, `aws_kms_key` |
| SQS | `aws_sqs_queue`, `aws_sqs_queue_policy`, `aws_sqs_queue_redrive_allow_policy`, `aws_sqs_queue_redrive_policy` |
| Secrets Manager | `aws_secretsmanager_secret`, `aws_secretsmanager_secret_policy`, `aws_secretsmanager_secret_rotation`, `aws_secretsmanager_secret_version` |
| ECR | `aws_ecr_lifecycle_policy`, `aws_ecr_repository`, `aws_ecr_repository_policy` |
| EKS | `aws_eks_access_entry`, `aws_eks_access_policy_association`, `aws_eks_addon`, `aws_eks_capability`, `aws_eks_cluster`, `aws_eks_fargate_profile`, `aws_eks_identity_provider_config`, `aws_eks_node_group`, `aws_eks_pod_identity_association` |
| ECS | `aws_ecs_capacity_provider`, `aws_ecs_cluster`, `aws_ecs_daemon`, `aws_ecs_daemon_task_definition`, `aws_ecs_service`, `aws_ecs_task_definition` |
| DynamoDB | `aws_dynamodb_global_secondary_index`, `aws_dynamodb_resource_policy`, `aws_dynamodb_table`, `aws_dynamodb_table_export` |
| SNS | `aws_sns_topic`, `aws_sns_topic_data_protection_policy`, `aws_sns_topic_policy`, `aws_sns_topic_subscription` |
| CloudWatch | `aws_cloudwatch_alarm_mute_rule`, `aws_cloudwatch_composite_alarm`, `aws_cloudwatch_contributor_insight_rule`, `aws_cloudwatch_contributor_managed_insight_rule`, `aws_cloudwatch_dashboard`, `aws_cloudwatch_metric_alarm`, `aws_cloudwatch_metric_stream`, `aws_cloudwatch_otel_enrichment`, `aws_cloudwatch_resource_metrics_configuration` |
| EventBridge | `aws_cloudwatch_event_api_destination`, `aws_cloudwatch_event_archive`, `aws_cloudwatch_event_bus`, `aws_cloudwatch_event_bus_policy`, `aws_cloudwatch_event_connection`, `aws_cloudwatch_event_endpoint`, `aws_cloudwatch_event_permission`, `aws_cloudwatch_event_rule`, `aws_cloudwatch_event_target` |
| ACM | `aws_acm_certificate`, `aws_acm_certificate_validation` |
| Route 53 | `aws_route53_record`, `aws_route53_vpc_association_authorization`, `aws_route53_zone`, `aws_route53_zone_association` |
| CloudFront | `aws_cloudfront_distribution`, `aws_cloudfront_key_value_store`, `aws_cloudfront_realtime_log_config` |
| Auto Scaling and Application Auto Scaling | `aws_appautoscaling_policy`, `aws_appautoscaling_target`, `aws_autoscaling_group`, `aws_autoscaling_lifecycle_hook`, `aws_autoscaling_policy`, `aws_autoscaling_schedule`, `aws_launch_configuration` |
| RDS | `aws_db_instance`, `aws_db_parameter_group`, `aws_db_subnet_group`, `aws_rds_certificate`, `aws_rds_cluster`, `aws_rds_cluster_instance`, `aws_rds_integration`, `aws_rds_tenant_database` |
| Elastic Load Balancing | `aws_alb`, `aws_alb_listener`, `aws_alb_listener_rule`, `aws_alb_target_group`, `aws_alb_target_group_attachment`, `aws_elb`, `aws_lb`, `aws_lb_listener`, `aws_lb_listener_rule`, `aws_lb_target_group`, `aws_lb_target_group_attachment`, `aws_lb_trust_store` |
| API Gateway | `aws_api_gateway_deployment`, `aws_api_gateway_domain_name_access_association`, `aws_api_gateway_integration`, `aws_api_gateway_integration_response`, `aws_api_gateway_method`, `aws_api_gateway_method_response`, `aws_api_gateway_resource`, `aws_api_gateway_rest_api`, `aws_apigatewayv2_api`, `aws_apigatewayv2_integration`, `aws_apigatewayv2_route` |
| Kinesis Data Streams | `aws_kinesis_account_settings`, `aws_kinesis_resource_policy`, `aws_kinesis_stream`, `aws_kinesis_stream_consumer` |
| Data Firehose | `aws_kinesis_firehose_delivery_stream` |
| Step Functions | `aws_sfn_activity`, `aws_sfn_alias`, `aws_sfn_state_machine` |
| EventBridge Scheduler | `aws_scheduler_schedule` |
| CloudTrail | `aws_cloudtrail`, `aws_cloudtrail_event_data_store` |
| Batch | `aws_batch_job_definition`, `aws_batch_job_queue` |
| CodePipeline | `aws_codepipeline`, `aws_codepipeline_webhook` |
| CodeBuild | `aws_codebuild_fleet`, `aws_codebuild_project`, `aws_codebuild_report_group`, `aws_codebuild_resource_policy`, `aws_codebuild_source_credential` |
| EFS | `aws_efs_access_point`, `aws_efs_backup_policy`, `aws_efs_file_system`, `aws_efs_file_system_policy`, `aws_efs_mount_target`, `aws_efs_replication_configuration` |
| Backup | `aws_backup_plan`, `aws_backup_region_settings`, `aws_backup_selection`, `aws_backup_vault` |
| RAM | `aws_ram_permission`, `aws_ram_principal_association`, `aws_ram_resource_association`, `aws_ram_resource_share_associations_exclusive` |
| Glue | `aws_glue_catalog`, `aws_glue_catalog_table`, `aws_glue_job`, `aws_glue_registry`, `aws_glue_resource_policy`, `aws_glue_schema` |
| WAF | `aws_wafv2_ip_set`, `aws_wafv2_web_acl_rule` |
| MSK | `aws_msk_channel`, `aws_msk_cluster`, `aws_msk_replicator`, `aws_msk_serverless_cluster`, `aws_msk_topic` |
| Global Accelerator | `aws_globalaccelerator_accelerator`, `aws_globalaccelerator_cross_account_attachment`, `aws_globalaccelerator_custom_routing_accelerator`, `aws_globalaccelerator_custom_routing_endpoint_group`, `aws_globalaccelerator_custom_routing_listener`, `aws_globalaccelerator_endpoint_group`, `aws_globalaccelerator_listener` |
| OpenSearch Serverless | `aws_opensearchserverless_access_policy`, `aws_opensearchserverless_collection`, `aws_opensearchserverless_collection_group`, `aws_opensearchserverless_lifecycle_policy`, `aws_opensearchserverless_security_config`, `aws_opensearchserverless_security_policy`, `aws_opensearchserverless_vpc_endpoint` |
| Organizations | `aws_organizations_account`, `aws_organizations_aws_service_access`, `aws_organizations_delegated_administrator`, `aws_organizations_organization`, `aws_organizations_organizational_unit`, `aws_organizations_policy`, `aws_organizations_policy_attachment`, `aws_organizations_resource_policy` |
| IAM Identity Center | `aws_ssoadmin_account_assignment`, `aws_ssoadmin_application`, `aws_ssoadmin_application_assignment_configuration`, `aws_ssoadmin_customer_managed_policy_attachments_exclusive`, `aws_ssoadmin_managed_policy_attachment`, `aws_ssoadmin_managed_policy_attachments_exclusive`, `aws_ssoadmin_region`, `aws_ssoadmin_trusted_token_issuer` |
| Security Hub | `aws_securityhub_account_v2`, `aws_securityhub_action_target`, `aws_securityhub_aggregator_v2`, `aws_securityhub_automation_rule`, `aws_securityhub_automation_rule_v2`, `aws_securityhub_configuration_policy`, `aws_securityhub_configuration_policy_association`, `aws_securityhub_connector_v2`, `aws_securityhub_feature_v2`, `aws_securityhub_finding_aggregator`, `aws_securityhub_insight`, `aws_securityhub_member`, `aws_securityhub_organization_admin_account`, `aws_securityhub_product_subscription`, `aws_securityhub_standards_control`, `aws_securityhub_standards_control_association`, `aws_securityhub_standards_subscription` |

Not covered:

- **Types without an identity.** The AWS provider gives a resource identity to 594 of its 1,775
  types (6.75.0), and only those are ever in a watch set. `aws_lambda_function_url` has none, so a
  change to a function's URL is found by the sweep and not by the watcher.
- **Changes through something else.** A call is matched to the objects that it names, and some
  calls name only a part of what they change. The sweep finds these:
  - EC2: detaching an Elastic IP names an association and not the address, and detaching a network
    interface names an attachment and neither the interface nor the instance. Security groups
    changed on a network interface are not matched to its instance, nor is a volume's new size.
    Tags of a key pair go by its ID, and so does a key pair that is deleted by ID: the identity has
    its name. Deleting a security group does not name the rules that are resources of their own,
    and deleting a subnet does not name its route table associations.
  - KMS: the deletion of a key does not name its aliases.
  - Systems Manager: an association that is deleted by its document and instance, the older form,
    is not named by its ID.
  - EKS: tags of a capability are not matched, since no rule reads its ARN.
  - CloudWatch: a managed Contributor Insights rule is deleted by its rule's name, which its
    identity does not have.
  - CloudFront: moving an alias or a domain names the distribution that it goes to and not the one
    that it leaves, and tags of a key value store go by an ID that its identity does not have.
  - Auto Scaling: terminating an instance in its group names the instance and not the group.
  - RDS: a failover names the instance that becomes the writer and not the one that stops being
    it. A blue/green switchover names the objects that it renames only in its response, and a
    global cluster's engine upgrade names none of its clusters.
  - API Gateway: deleting a resource deletes the resources under it, which it does not name.
  - Secrets Manager: a version that the service deletes once no staging label is on it is not
    named.
  - Application Auto Scaling: tags of a scalable target go by an ID that its identity does not have,
    and CloudTrail records them as reads.
  - EFS: deleting a replication names only its source, and not the destination whose protection it
    changes.
  - Kinesis Data Streams: deleting a stream with its consumers does not name them, and a consumer
    that is deregistered by its stream and its name is not named.
  - Step Functions: deleting a state machine deletes its aliases, which it does not name.
  - MSK: tags of a channel are not matched, since its ARN does not have its cluster's.
  - RAM: an association that RAM takes away by itself, as when the shared resource is deleted, is
    recorded by an event of RAM's own that names the share and not the resource or principal.
  - Organizations: tags of the resource policy are not matched.
  - Security Hub: tags of a hub are not matched.
- **Data events.** Event history has management events only. Writes to S3 objects
  (`aws_s3_object`) and DynamoDB items are not in it.
- **Global Accelerator outside the aws partition.** Its calls are recorded in us-west-2, which the
  watcher reads for its objects, and it has no API in the other partitions: there its objects are
  uncovered.
- **Other services**, which have no rules yet. Of the 594 types with an identity, 300 have rules
  and 16 more a stated reason for having none; the others are listed by service in
  [`unmapped_test.go`](watcher/service/unmapped_test.go).
- **Changes that AWS makes without a call**, such as an automatic version upgrade, unless
  CloudTrail records one.

A call of a mapped service that the rules do not know is logged once by name and counted
(`no_rule`). Please report one that you see.

## Timing

- **CloudTrail delivers late.** In our own measurements, eight calls in two regions took between
  44 and 254 seconds to show in event history, 131 in the median. AWS states no figure.
- Each region is read every 15 seconds (`--poll`). Every 5 minutes the last 15 are read again
  (`--overlap`), since events do not arrive in order. An event that shows within 10 minutes of its
  call is always found.
- A region that cannot be read makes its objects uncovered: at once when AWS denies it, and after
  a minute when it fails in another way. The watcher is then not ready. Its heartbeats stop only
  when it can read no region at all.
- One region keeps up with about 10 writes a second, sustained: that is our arithmetic, and a test
  against a stand-in for CloudTrail holds the watcher to it. Above that it falls behind, and from
  about 13 writes a second its objects are uncovered for part of the time, until it has caught up.
  Nothing is skipped without a log line.
- **Reading again** uses the requests that are left over: the last 10 minutes for an object that is
  new in the watch set, and more after a loss. In a region with 5 writes a second those 10 minutes
  take 1 to 3, with 10 writes a second 12 to 16, and with 11 about 40. The region's objects stay
  covered meanwhile, and `turf_watcher_aws_region_behind` is 1. With 12 writes a second nothing is
  left over. Reading again then takes requests from the reading of late events, and the region's
  objects are uncovered for a few minutes of the hour that it takes.
- **After a restart** the last hour is read again (`--lookback`), and changes that the engine already
  knows are not sent again. The watcher keeps nothing on disk, so one that was down for longer than
  `--lookback` leaves a hole: only the engine's sweep finds what changed in it.
- **After a longer loss**, such as an engine that was away, it reads again from where it was, for at
  most a day.

## What leaves the account

Sent to the engine:

- resource types and identities, exactly as the watch set gave them
- the time and the ID of the CloudTrail event
- the ARN of the principal that made the call, or the AWS service. For an assumed role it is the
  session's ARN, which ends in the session's name: under IAM Identity Center that is often a
  person's email address.
- whether the principal is one of `ownPrincipals`
- for an uncovered object, the reason, which names at most its type or region

Never sent and never logged: the request or the response of a call, the caller's address, or
credentials. The log has event IDs, the names of calls without a rule, and AWS's error messages.
`LookupEvents` gives the watcher every management event of the account in those regions, request
parameters included, so treat its role as one that can read them.

## Values

| Value | Default | |
|---|---|---|
| `engine.url` | (required) | The engine's ingress or the proxy in front of it, `http(s)://host[:port]`. |
| `engine.scopes` | `true` | `false` for an engine run with scopes off (other paths). |
| `sources` | (required) | The drift sources: lower-case letters, digits and `-`, at most 36 characters. |
| `providers` | `[hashicorp/aws]` | Provider types to watch for, as the sources are registered with them. |
| `ownPrincipals` | `[]` | Callers whose changes are Turf's own. |
| `aws.account` | asks STS | The account ID. |
| `aws.region` | `us-east-1` | `AWS_REGION`: where to sign in. |
| `aws.roleArn` | `""` | The role to assume with a service account token, outside EKS. |
| `aws.tokenExpirationSeconds` | `3600` | That token's lifetime; at least 600. |
| `token.audience` | `engine.url` | The audience of the token for the engine. |
| `token.expirationSeconds` | `3600` | Its lifetime; at least 600. |
| `image.repository` | `ghcr.io/turfbuild/turf-watcher-aws` | |
| `image.tag` | the chart's `appVersion` | |
| `image.digest` | the released image's digest | When set, the image is pulled by digest. |
| `image.pullPolicy` | `IfNotPresent` | |
| `imagePullSecrets` | `[]` | |
| `serviceAccount.create` | `true` | |
| `serviceAccount.name` | the release's full name | |
| `serviceAccount.annotations` | `{}` | For IRSA. |
| `resources` | requests 10m CPU, 64Mi; limit 512Mi | The watcher remembers which events it has read: in each region the last quarter of an hour, and the lookback while it reads that, at about 180 bytes an event. Reading again adds nothing to it. A `--lookback` of a day in a region with 10 writes a second is about 150 MiB until it is read. |
| `nodeSelector`, `tolerations`, `affinity` | empty | |
| `podAnnotations`, `podLabels` | `{}` | |
| `priorityClassName` | `""` | |
| `nameOverride` | the chart's name | The name in the labels, and in the full name after the release's. |
| `fullnameOverride` | the release's name, with the chart's unless it holds it | The full name: of the Deployment, of the service account, and with `-metrics` of the Service. |
| `extraArgs` | `[]` | Extra flags (Settings, below), for tuning. |
| `extraEnv` | `[]` | Extra environment variables. |
| `metrics.enabled` | `true` | Serve metrics on port 8080, with a Service. |
| `metrics.service.port` | `8080` | |
| `metrics.serviceMonitor.enabled` | `false` | Create a Prometheus Operator ServiceMonitor. |
| `metrics.serviceMonitor.interval`, `.labels` | `30s`, `{}` | |

The chart runs one replica with the `Recreate` strategy. There is no leader election, and a second
replica would send every signal twice. It renders no Role, and the pod has no token for the
Kubernetes API. The pod runs as uid 65532 with a read-only root filesystem, no capabilities and the
`RuntimeDefault` seccomp profile.

## Settings

Every flag has an environment variable. The chart sets the required ones from its values; pass the
rest with `extraArgs` or `extraEnv`.

| Flag | Environment | Default | |
|---|---|---|---|
| `--engine-url` | `TURF_WATCHER_ENGINE_URL` | (required) | `http(s)://host[:port]` or `unix:/absolute/socket/path` |
| `--source` | `TURF_WATCHER_SOURCE` | (required) | A drift source, as registered. Repeatable or comma-separated. |
| `--provider` | `TURF_WATCHER_PROVIDER` | `hashicorp/aws` | Repeatable or comma-separated, for every source. A bare type means `registry.opentofu.org`; a state Terraform wrote names `registry.terraform.io/hashicorp/aws`. |
| `--own-principals` | `TURF_WATCHER_OWN_PRINCIPALS` | (empty) | Callers whose changes are echoes. |
| `--account` | `TURF_WATCHER_ACCOUNT` | asks STS | The AWS account ID. |
| `--lookback` | `TURF_WATCHER_LOOKBACK` | `1h` | How far back to read at the start; at most `24h`. |
| `--poll` | `TURF_WATCHER_POLL` | `15s` | How often each region is read; at least `2s`. |
| `--overlap` | `TURF_WATCHER_OVERLAP` | `15m` | How far back each region is read again, for late events. |
| `--ignore-events` | `TURF_WATCHER_IGNORE_EVENTS` | (empty) | Calls to ignore although a rule has them: `<event source>:<event name>`. |
| `--scopes-off` | `TURF_WATCHER_SCOPES_OFF` | `false` | Address an engine run with scopes off. |
| `--token-file` | `TURF_WATCHER_TOKEN_FILE` | `/var/run/secrets/turf.build/watcher/token` | Read on every request. A file missing at the default path sends no token; one set explicitly must exist. |
| `--probe-address` | `TURF_WATCHER_PROBE_ADDRESS` | `:8081` | `/healthz` and `/readyz`. |
| `--metrics-address` | `TURF_WATCHER_METRICS_ADDRESS` | `:8080` | `/metrics`; empty disables. |
| `--coalesce` | `TURF_WATCHER_COALESCE` | `2s` | How long a signal waits for more on the same object. |
| `--heartbeat` | `TURF_WATCHER_HEARTBEAT` | `30s` | |
| `--resync` | `TURF_WATCHER_RESYNC` | `10m` | How often what is uncovered is reported again. |
| `--outage-resync` | `TURF_WATCHER_OUTAGE_RESYNC` | `2m` | |
| `--watch-ceiling` | `TURF_WATCHER_WATCH_CEILING` | `0` (the engine's: 30s, at most 5m) | How long a watch set long poll waits. |
| `--max-pending` | `TURF_WATCHER_MAX_PENDING` | `10000` | Queue bound for each source. |
| `--log-format` | `TURF_WATCHER_LOG_FORMAT` | `json` | `json` or `text`. |
| `--log-level` | `TURF_WATCHER_LOG_LEVEL` | `info` | `debug` logs every signal's metadata, never content, and once each call that writes something no rule covers. |
| `--version` | | | Print the version and exit. |

The AWS SDK's environment variables work too, `AWS_REGION` and `AWS_PROFILE` among them.

## Metrics

On `--metrics-address`, at `/metrics`:

| Metric | |
|---|---|
| `turf_watcher_aws_events_total{region,outcome}` | Write events read, by outcome (below). An event that is read again counts again. |
| `turf_watcher_aws_region_poll_age_seconds{region}` | Seconds since the last successful poll of the region began. |
| `turf_watcher_aws_region_behind{region}` | 1 while some of the region's history is still unread, or is being read again. |
| `turf_watcher_posts_total{provider,source,outcome}` | Posts to the engine: `ok`, `error`, `not_registered`, `unauthorized`. |
| `turf_watcher_events_sent_total{provider,source,type}` | Events the engine answered for: `signal`, `resync`, `heartbeat`. |
| `turf_watcher_refusals_total{provider,source,reason}` | Refusals, and events the engine could not place. |
| `turf_watcher_resyncs_total{provider,source,cause}` | Resyncs delivered, by cause. |
| `turf_watcher_watch_set_version{provider,source}` | The watch set version last applied. |
| `turf_watcher_watch_set_items{provider,source}` | Objects in that watch set. |

Plus the Go and process collectors.

| Outcome | |
|---|---|
| `delivered` | It wrote a watched object, and a signal was queued. |
| `known` | It wrote a watched object, and was signalled before. |
| `unmatched` | It wrote an object that is not in a watch set. |
| `ignored` | The rules say that the call changes nothing a configuration holds, or `--ignore-events` leaves it out. Also what is not a call: sign-in, Insight and VPC endpoint events. |
| `not_mapped` | The rules say that the call writes something that no rule covers, such as a type without an identity. Logged once by name at `debug`, with the reason. |
| `no_rule` | A mapped service's call that the rules do not know. Logged once by name. |
| `unnamed` | A call that has a rule, and does not name its object where the rule looks, or names there an object of a kind that no rule reads. Logged as information once for each form of the call that is known to name nothing a rule can read, and otherwise once by name as a warning. |
| `other_service` | A call of a service without rules. |
| `failed`, `unreadable` | A call that failed, and a record that could not be decoded. |

## Verifying a release

The release workflow signs the image and the chart with keyless cosign, and attests their build
provenance (and the image's SBOM) with GitHub attestations:

```sh
v=0.1.0
cosign verify ghcr.io/turfbuild/turf-watcher-aws:$v \
  --certificate-identity "https://github.com/turfbuild/turf-watcher-aws/.github/workflows/release.yml@refs/tags/v$v" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
gh attestation verify oci://ghcr.io/turfbuild/turf-watcher-aws:$v --repo turfbuild/turf-watcher-aws
gh attestation verify oci://ghcr.io/turfbuild/charts/turf-watcher-aws:$v --repo turfbuild/turf-watcher-aws
```

A released chart's default values pin the image by digest. See [RELEASING.md](RELEASING.md).

## Building and testing

```sh
make build     # bin/turf-watcher-aws
make test      # unit tests; nothing calls AWS
make lint      # go vet, gofmt, golangci-lint
make chart     # helm lint, kubeconform, schema checks
make example   # check examples/iam-role (needs tofu)
make image     # the image, for the local platform
make teste2e   # the chart on a kind cluster (docker, kind, kubectl, helm, jq)
```

`make teste2e` runs the watcher from the chart between two stand-ins, one for the engine's endpoint
and one for CloudTrail and STS. `KEEP=1` keeps the cluster.

To add a resource type, see [CLAUDE.md](CLAUDE.md).

## Community

Questions and discussion on [Discord](https://turf.build/discord/). Bugs and feature requests in
[issues](https://github.com/turfbuild/turf-watcher-aws/issues).

## License

[Apache-2.0](LICENSE).
