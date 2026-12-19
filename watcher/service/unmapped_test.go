package service

import (
	"maps"
	"slices"
	"testing"
)

// unmapped are the types with an identity whose AWS service has no rules yet,
// by the provider's name for the service. They are uncovered, as any type with
// no rule is. A type that the provider adds is in none of these lists, and
// TestEveryIdentityIsAccountedFor names it until it has a rule, a reason in a
// service's Without, or a place here. Mapping a service takes its types out.
var unmapped = map[string][]string{
	"accountaccess": {"aws_accountaccess_application", "aws_accountaccess_entitlement"},
	"acmpca": {
		"aws_acmpca_certificate", "aws_acmpca_certificate_authority", "aws_acmpca_certificate_authority_certificate",
		"aws_acmpca_policy",
	},
	"agentregistry": {"aws_agentregistry_registry"},
	"amp": {
		"aws_prometheus_anomaly_detector", "aws_prometheus_rule_group_namespace", "aws_prometheus_scraper",
		"aws_prometheus_scraper_logging_configuration",
	},
	"appautoscaling": {"aws_appautoscaling_policy", "aws_appautoscaling_target"},
	"appfabric":      {"aws_appfabric_app_bundle"},
	"appflow":        {"aws_appflow_connector_profile", "aws_appflow_flow"},
	"apprunner": {
		"aws_apprunner_auto_scaling_configuration_version", "aws_apprunner_observability_configuration",
		"aws_apprunner_service", "aws_apprunner_vpc_connector", "aws_apprunner_vpc_ingress_connection",
	},
	"arcregionswitch": {"aws_arcregionswitch_plan"},
	"arczonalshift": {
		"aws_arczonalshift_autoshift_observer_notification_status", "aws_arczonalshift_zonal_autoshift_configuration",
	},
	"auditmanager": {
		"aws_auditmanager_account_registration", "aws_auditmanager_assessment", "aws_auditmanager_control",
		"aws_auditmanager_framework", "aws_auditmanager_framework_share",
	},
	"backup": {
		"aws_backup_plan", "aws_backup_region_settings", "aws_backup_selection", "aws_backup_vault",
	},
	"batch":          {"aws_batch_job_definition", "aws_batch_job_queue"},
	"bcmdataexports": {"aws_bcmdataexports_export"},
	"bedrock": {
		"aws_bedrock_custom_model", "aws_bedrock_enforced_guardrail_configuration", "aws_bedrock_evaluation_job",
		"aws_bedrock_foundation_model_agreement", "aws_bedrock_guardrail_resource_policy",
		"aws_bedrock_model_invocation_job", "aws_bedrock_model_invocation_logging_configuration",
		"aws_bedrock_provisioned_model_throughput", "aws_bedrock_use_case_for_model_access",
	},
	"bedrockagentcore": {
		"aws_bedrockagentcore_api_key_credential_provider", "aws_bedrockagentcore_browser_profile",
		"aws_bedrockagentcore_evaluator", "aws_bedrockagentcore_gateway_rule", "aws_bedrockagentcore_gateway_target",
		"aws_bedrockagentcore_harness", "aws_bedrockagentcore_memory", "aws_bedrockagentcore_memory_strategy",
		"aws_bedrockagentcore_oauth2_credential_provider", "aws_bedrockagentcore_online_evaluation_config",
		"aws_bedrockagentcore_policy", "aws_bedrockagentcore_policy_engine", "aws_bedrockagentcore_registry",
		"aws_bedrockagentcore_resource_policy", "aws_bedrockagentcore_workload_identity",
	},
	"bedrockdataautomation": {
		"aws_bedrockdataautomation_blueprint", "aws_bedrockdataautomation_library", "aws_bedrockdataautomation_project",
	},
	"ce":                     {"aws_ce_anomaly_monitor", "aws_ce_anomaly_subscription", "aws_ce_cost_category"},
	"chimesdkmediapipelines": {"aws_chimesdkmediapipelines_media_insights_pipeline_configuration"},
	"cleanrooms": {
		"aws_cleanrooms_collaboration", "aws_cleanrooms_configured_table", "aws_cleanrooms_membership",
	},
	"cloudfrontkeyvaluestore": {"aws_cloudfrontkeyvaluestore_key"},
	"cloudtrail":              {"aws_cloudtrail", "aws_cloudtrail_event_data_store"},
	"cloudwatchomni": {
		"aws_cloudwatchomni_access_grant", "aws_cloudwatchomni_access_profile", "aws_cloudwatchomni_alert",
		"aws_cloudwatchomni_dashboard", "aws_cloudwatchomni_domain", "aws_cloudwatchomni_organization_access_grant",
		"aws_cloudwatchomni_organization_domain", "aws_cloudwatchomni_space", "aws_cloudwatchomni_view",
	},
	"codeartifact": {
		"aws_codeartifact_domain", "aws_codeartifact_domain_permissions_policy", "aws_codeartifact_repository",
		"aws_codeartifact_repository_permissions_policy",
	},
	"codebuild": {
		"aws_codebuild_fleet", "aws_codebuild_project", "aws_codebuild_report_group", "aws_codebuild_resource_policy",
		"aws_codebuild_source_credential",
	},
	"codeconnections":       {"aws_codeconnections_connection", "aws_codeconnections_host"},
	"codegurureviewer":      {"aws_codegurureviewer_repository_association"},
	"codepipeline":          {"aws_codepipeline", "aws_codepipeline_webhook"},
	"codestarconnections":   {"aws_codestarconnections_connection", "aws_codestarconnections_host"},
	"codestarnotifications": {"aws_codestarnotifications_notification_rule"},
	"cognitoidp":            {"aws_cognito_log_delivery_configuration"},
	"comprehend":            {"aws_comprehend_document_classifier", "aws_comprehend_entity_recognizer"},
	"configservice": {
		"aws_config_config_rule", "aws_config_configuration_aggregator", "aws_config_configuration_recorder",
		"aws_config_configuration_recorder_status", "aws_config_conformance_pack", "aws_config_connector",
		"aws_config_delivery_channel", "aws_config_organization_conformance_pack",
		"aws_config_organization_custom_policy_rule", "aws_config_organization_custom_rule",
		"aws_config_organization_managed_rule", "aws_config_remediation_configuration", "aws_config_retention_configuration",
	},
	"connect":   {"aws_connect_instance", "aws_connect_phone_number"},
	"continuum": {"aws_continuum_collector", "aws_continuum_integration"},
	"datasync": {
		"aws_datasync_agent", "aws_datasync_location_azure_blob", "aws_datasync_location_efs", "aws_datasync_location_hdfs",
		"aws_datasync_location_nfs", "aws_datasync_location_object_storage", "aws_datasync_location_s3",
		"aws_datasync_location_smb", "aws_datasync_task",
	},
	"datazone": {
		"aws_datazone_asset_type", "aws_datazone_domain", "aws_datazone_environment",
		"aws_datazone_environment_blueprint_configuration", "aws_datazone_environment_profile", "aws_datazone_form_type",
		"aws_datazone_glossary", "aws_datazone_glossary_term", "aws_datazone_policy_grant", "aws_datazone_project",
		"aws_datazone_user_profile",
	},
	"detective": {"aws_detective_graph", "aws_detective_organization_configuration"},
	"devicefarm": {
		"aws_devicefarm_device_pool", "aws_devicefarm_instance_profile", "aws_devicefarm_network_profile",
		"aws_devicefarm_project", "aws_devicefarm_test_grid_project", "aws_devicefarm_upload",
	},
	"devopsagent":          {"aws_devopsagent_agent_space", "aws_devopsagent_asset", "aws_devopsagent_asset_file"},
	"devopsguru":           {"aws_devopsguru_event_sources_config", "aws_devopsguru_service_integration"},
	"directconnect":        {"aws_dx_gateway"},
	"directoryservicedata": {"aws_directoryservicedata_group", "aws_directoryservicedata_user"},
	"dms": {
		"aws_dms_data_provider", "aws_dms_instance_profile", "aws_dms_migration_project", "aws_dms_replication_config",
	},
	"docdbelastic": {"aws_docdbelastic_cluster"},
	"ds": {
		"aws_directory_service_directory_setting", "aws_directory_service_ip_route",
		"aws_directory_service_ip_routes_exclusive",
	},
	"dsql": {"aws_dsql_cluster", "aws_dsql_cluster_policy", "aws_dsql_stream"},
	"efs": {
		"aws_efs_access_point", "aws_efs_backup_policy", "aws_efs_file_system", "aws_efs_file_system_policy",
		"aws_efs_mount_target", "aws_efs_replication_configuration",
	},
	"firehose": {"aws_kinesis_firehose_delivery_stream"},
	"fis":      {"aws_fis_safety_lever_state"},
	"globalaccelerator": {
		"aws_globalaccelerator_accelerator", "aws_globalaccelerator_cross_account_attachment",
		"aws_globalaccelerator_custom_routing_accelerator", "aws_globalaccelerator_custom_routing_endpoint_group",
		"aws_globalaccelerator_custom_routing_listener", "aws_globalaccelerator_endpoint_group",
		"aws_globalaccelerator_listener",
	},
	"glue": {
		"aws_glue_catalog", "aws_glue_catalog_table", "aws_glue_job", "aws_glue_registry", "aws_glue_resource_policy",
		"aws_glue_schema",
	},
	"identitystore": {"aws_identitystore_group_membership"},
	"imagebuilder": {
		"aws_imagebuilder_container_recipe", "aws_imagebuilder_distribution_configuration", "aws_imagebuilder_image",
		"aws_imagebuilder_image_pipeline", "aws_imagebuilder_image_recipe", "aws_imagebuilder_infrastructure_configuration",
		"aws_imagebuilder_lifecycle_policy", "aws_imagebuilder_workflow",
	},
	"inspector": {
		"aws_inspector_assessment_target", "aws_inspector_assessment_template", "aws_inspector_resource_group",
	},
	"inspector2": {"aws_inspector2_filter"},
	"invoicing":  {"aws_invoicing_invoice_unit"},
	"iot": {
		"aws_iot_event_configurations", "aws_iot_indexing_configuration", "aws_iot_logging_options",
	},
	"ivs":     {"aws_ivs_channel", "aws_ivs_playback_key_pair", "aws_ivs_recording_configuration"},
	"ivschat": {"aws_ivschat_logging_configuration", "aws_ivschat_room"},
	"kafka": {
		"aws_msk_channel", "aws_msk_cluster", "aws_msk_replicator", "aws_msk_serverless_cluster", "aws_msk_topic",
	},
	"kinesis": {
		"aws_kinesis_account_settings", "aws_kinesis_resource_policy", "aws_kinesis_stream", "aws_kinesis_stream_consumer",
	},
	"lakeformation": {"aws_lakeformation_identity_center_configuration"},
	"macie2":        {"aws_macie2_classification_export_configuration"},
	"mailmanager": {
		"aws_mailmanager_archive", "aws_mailmanager_ingress_point", "aws_mailmanager_relay", "aws_mailmanager_rule_set",
		"aws_mailmanager_traffic_policy",
	},
	"medialive": {
		"aws_medialive_channel", "aws_medialive_input", "aws_medialive_input_security_group", "aws_medialive_multiplex",
		"aws_medialive_multiplex_program",
	},
	"neptunegraph": {"aws_neptunegraph_private_graph_endpoint"},
	"networkfirewall": {
		"aws_networkfirewall_container_association", "aws_networkfirewall_tls_inspection_configuration",
	},
	"networkmanager": {"aws_networkmanager_prefix_list_association"},
	"networksecuritymanager": {
		"aws_networksecuritymanager_admin_account", "aws_networksecuritymanager_deployment",
		"aws_networksecuritymanager_policy", "aws_networksecuritymanager_rule", "aws_networksecuritymanager_scope",
		"aws_networksecuritymanager_template",
	},
	"observabilityadmin": {
		"aws_observabilityadmin_dataset_integration", "aws_observabilityadmin_s3_table_integration",
		"aws_observabilityadmin_telemetry_enrichment", "aws_observabilityadmin_telemetry_evaluation",
		"aws_observabilityadmin_telemetry_evaluation_for_organization", "aws_observabilityadmin_telemetry_pipeline",
		"aws_observabilityadmin_telemetry_rule", "aws_observabilityadmin_telemetry_rule_for_organization",
	},
	"odb": {"aws_odb_autonomous_database", "aws_odb_autonomous_database_secrets_manager_integration"},
	"opensearchserverless": {
		"aws_opensearchserverless_access_policy", "aws_opensearchserverless_collection",
		"aws_opensearchserverless_collection_group", "aws_opensearchserverless_lifecycle_policy",
		"aws_opensearchserverless_security_config", "aws_opensearchserverless_security_policy",
		"aws_opensearchserverless_vpc_endpoint",
	},
	"organizations": {
		"aws_organizations_account", "aws_organizations_aws_service_access", "aws_organizations_delegated_administrator",
		"aws_organizations_organization", "aws_organizations_organizational_unit", "aws_organizations_policy",
		"aws_organizations_policy_attachment", "aws_organizations_resource_policy",
	},
	"osis":                {"aws_osis_pipeline", "aws_osis_pipeline_endpoint", "aws_osis_resource_policy"},
	"outposts":            {"aws_outposts_capacity_task"},
	"paymentcryptography": {"aws_paymentcryptography_key"},
	"pinpointsmsvoicev2": {
		"aws_pinpointsmsvoicev2_account_default_protect_configuration", "aws_pinpointsmsvoicev2_event_destination",
		"aws_pinpointsmsvoicev2_keyword", "aws_pinpointsmsvoicev2_pool", "aws_pinpointsmsvoicev2_protect_configuration",
		"aws_pinpointsmsvoicev2_protect_configuration_association", "aws_pinpointsmsvoicev2_resource_policy",
		"aws_pinpointsmsvoicev2_sender_id",
	},
	"pricingplanmanager": {"aws_pricingplanmanager_subscription"},
	"quicksight":         {"aws_quicksight_account_custom_permission"},
	"ram": {
		"aws_ram_permission", "aws_ram_principal_association", "aws_ram_resource_association",
		"aws_ram_resource_share_associations_exclusive",
	},
	"redshift": {"aws_redshift_integration", "aws_redshift_namespace_registration"},
	"rekognition": {
		"aws_rekognition_collection", "aws_rekognition_project", "aws_rekognition_stream_processor",
	},
	"resiliencehubv2": {
		"aws_resiliencehubv2_assertion", "aws_resiliencehubv2_input_source", "aws_resiliencehubv2_policy",
		"aws_resiliencehubv2_service", "aws_resiliencehubv2_service_function", "aws_resiliencehubv2_system",
		"aws_resiliencehubv2_user_journey",
	},
	"resourceexplorer2": {"aws_resourceexplorer2_index", "aws_resourceexplorer2_view"},
	"route53resolver":   {"aws_route53_resolver_rule", "aws_route53_resolver_rule_association"},
	"s3files": {
		"aws_s3files_access_point", "aws_s3files_file_system", "aws_s3files_file_system_policy", "aws_s3files_mount_target",
		"aws_s3files_synchronization_configuration",
	},
	"s3tables": {
		"aws_s3tables_table_bucket", "aws_s3tables_table_bucket_policy", "aws_s3tables_table_bucket_replication",
		"aws_s3tables_table_replication",
	},
	"s3vectors": {
		"aws_s3vectors_index", "aws_s3vectors_vector_bucket", "aws_s3vectors_vector_bucket_policy",
	},
	"sagemaker": {
		"aws_sagemaker_algorithm", "aws_sagemaker_endpoint_configuration", "aws_sagemaker_hub_content_reference",
		"aws_sagemaker_hyper_parameter_tuning_job", "aws_sagemaker_inference_component", "aws_sagemaker_mlflow_app",
		"aws_sagemaker_servicecatalog_portfolio_status", "aws_sagemaker_training_job", "aws_sagemaker_user_profile",
	},
	"scheduler": {"aws_scheduler_schedule"},
	"securityhub": {
		"aws_securityhub_account_v2", "aws_securityhub_action_target", "aws_securityhub_aggregator_v2",
		"aws_securityhub_automation_rule", "aws_securityhub_automation_rule_v2", "aws_securityhub_configuration_policy",
		"aws_securityhub_configuration_policy_association", "aws_securityhub_connector_v2", "aws_securityhub_feature_v2",
		"aws_securityhub_finding_aggregator", "aws_securityhub_insight", "aws_securityhub_member",
		"aws_securityhub_organization_admin_account", "aws_securityhub_product_subscription",
		"aws_securityhub_standards_control", "aws_securityhub_standards_control_association",
		"aws_securityhub_standards_subscription",
	},
	"securitylake":  {"aws_securitylake_data_lake"},
	"servicequotas": {"aws_servicequotas_auto_management"},
	"sfn":           {"aws_sfn_activity", "aws_sfn_alias", "aws_sfn_state_machine"},
	"shield":        {"aws_shield_application_layer_automatic_response"},
	"ssmcontacts":   {"aws_ssmcontacts_contact", "aws_ssmcontacts_contact_channel", "aws_ssmcontacts_rotation"},
	"ssoadmin": {
		"aws_ssoadmin_account_assignment", "aws_ssoadmin_application", "aws_ssoadmin_application_assignment_configuration",
		"aws_ssoadmin_customer_managed_policy_attachments_exclusive", "aws_ssoadmin_managed_policy_attachment",
		"aws_ssoadmin_managed_policy_attachments_exclusive", "aws_ssoadmin_region", "aws_ssoadmin_trusted_token_issuer",
	},
	"timestreaminfluxdb": {
		"aws_timestreaminfluxdb_db_backup", "aws_timestreaminfluxdb_db_cluster", "aws_timestreaminfluxdb_db_instance",
	},
	"uxc":   {"aws_uxc_account_customizations"},
	"wafv2": {"aws_wafv2_ip_set", "aws_wafv2_web_acl_rule"},
	"workmail": {
		"aws_workmail_default_domain", "aws_workmail_domain", "aws_workmail_group", "aws_workmail_organization",
		"aws_workmail_user",
	},
	"workspaces": {"aws_workspaces_pool"},
	"xray": {
		"aws_xray_encryption_config", "aws_xray_group", "aws_xray_indexing_rule", "aws_xray_resource_policy",
		"aws_xray_sampling_rule", "aws_xray_trace_segment_destination",
	},
}

// packages are the provider's names for the services in All, with their event
// sources. A service that is mapped is here, and none of its packages is in
// unmapped, so that a type that the provider adds to it needs a rule or a
// reason in Without.
var packages = map[string]string{
	"acm":                  "acm.amazonaws.com",
	"apigateway":           "apigateway.amazonaws.com",
	"apigatewayv2":         "apigateway.amazonaws.com",
	"autoscaling":          "autoscaling.amazonaws.com",
	"cloudfront":           "cloudfront.amazonaws.com",
	"cloudwatch":           "monitoring.amazonaws.com",
	"dynamodb":             "dynamodb.amazonaws.com",
	"ec2":                  "ec2.amazonaws.com",
	"ecr":                  "ecr.amazonaws.com",
	"ecs":                  "ecs.amazonaws.com",
	"eks":                  "eks.amazonaws.com",
	"elasticloadbalancing": "elasticloadbalancing.amazonaws.com",
	"elb":                  "elasticloadbalancing.amazonaws.com",
	"elbv2":                "elasticloadbalancing.amazonaws.com",
	"events":               "events.amazonaws.com",
	// EventBridge's second API: its model names no event source, and its
	// signing name is events. See events' Without.
	"eventbridgev2":  "events.amazonaws.com",
	"iam":            "iam.amazonaws.com",
	"kms":            "kms.amazonaws.com",
	"lambda":         "lambda.amazonaws.com",
	"logs":           "logs.amazonaws.com",
	"rds":            "rds.amazonaws.com",
	"route53":        "route53.amazonaws.com",
	"s3":             "s3.amazonaws.com",
	"s3control":      "s3.amazonaws.com",
	"secretsmanager": "secretsmanager.amazonaws.com",
	"sns":            "sns.amazonaws.com",
	"sqs":            "sqs.amazonaws.com",
	"ssm":            "ssm.amazonaws.com",
}

// unmappedSources are the event sources of the packages in unmapped, from the
// API's model: the CloudTrail event source that it names, or else its signing
// name, which is what the event sources of other models follow.
var unmappedSources = map[string]string{
	"accountaccess":           "account-access.amazonaws.com", // signing name
	"acmpca":                  "acm-pca.amazonaws.com",
	"agentregistry":           "agent-registry.amazonaws.com",
	"amp":                     "aps.amazonaws.com",
	"appautoscaling":          "applicationautoscaling.amazonaws.com",
	"appfabric":               "appfabric.amazonaws.com", // signing name
	"appflow":                 "appflow.amazonaws.com",
	"apprunner":               "apprunner.amazonaws.com",
	"arcregionswitch":         "arc-region-switch.amazonaws.com", // signing name
	"arczonalshift":           "arc-zonal-shift.amazonaws.com",   // signing name
	"auditmanager":            "auditmanager.amazonaws.com",
	"backup":                  "backup.amazonaws.com",
	"batch":                   "batch.amazonaws.com",
	"bcmdataexports":          "bcm-data-exports.amazonaws.com",
	"bedrock":                 "bedrock.amazonaws.com", // signing name
	"bedrockagentcore":        "bedrock-agentcore.amazonaws.com",
	"bedrockdataautomation":   "bedrock.amazonaws.com",
	"ce":                      "costexplorer.amazonaws.com",
	"chimesdkmediapipelines":  "chimesdkmediapipelines.amazonaws.com",
	"cleanrooms":              "cleanrooms.amazonaws.com",
	"cloudfrontkeyvaluestore": "cloudfront-keyvaluestore.amazonaws.com", // signing name
	"cloudtrail":              "cloudtrail.amazonaws.com",
	"cloudwatchomni":          "cloudwatch.amazonaws.com", // signing name
	"codeartifact":            "codeartifact.amazonaws.com",
	"codebuild":               "codebuild.amazonaws.com",
	"codeconnections":         "codeconnections.amazonaws.com",
	"codegurureviewer":        "codeguru-reviewer.amazonaws.com",
	"codepipeline":            "codepipeline.amazonaws.com",
	"codestarconnections":     "codestarconnections.amazonaws.com",
	"codestarnotifications":   "codestarnotifications.amazonaws.com",
	"cognitoidp":              "cognito-idp.amazonaws.com",
	"comprehend":              "comprehend.amazonaws.com",
	"configservice":           "configservice.amazonaws.com",
	"connect":                 "connect.amazonaws.com",
	"continuum":               "continuum.amazonaws.com",
	"datasync":                "datasync.amazonaws.com",
	"datazone":                "datazone.amazonaws.com",
	"detective":               "detective.amazonaws.com",
	"devicefarm":              "devicefarm.amazonaws.com",
	"devopsagent":             "aidevops.amazonaws.com",
	"devopsguru":              "devopsguru.amazonaws.com",
	"directconnect":           "directconnect.amazonaws.com",
	"directoryservicedata":    "ds.amazonaws.com",
	"dms":                     "dms.amazonaws.com",
	"docdbelastic":            "docdb-elastic.amazonaws.com",
	"ds":                      "ds.amazonaws.com",
	"dsql":                    "dsql.amazonaws.com",
	"efs":                     "elasticfilesystem.amazonaws.com",
	"firehose":                "firehose.amazonaws.com",
	"fis":                     "fis.amazonaws.com",
	"globalaccelerator":       "globalaccelerator.amazonaws.com",
	"glue":                    "glue.amazonaws.com",
	"identitystore":           "identitystore.amazonaws.com",
	"imagebuilder":            "imagebuilder.amazonaws.com",
	"inspector":               "inspector.amazonaws.com",
	"inspector2":              "inspector2.amazonaws.com",
	"invoicing":               "invoicing.amazonaws.com",
	"iot":                     "iot.amazonaws.com",
	"ivs":                     "ivs.amazonaws.com",
	"ivschat":                 "ivschat.amazonaws.com",
	"kafka":                   "kafka.amazonaws.com",
	"kinesis":                 "kinesis.amazonaws.com",
	"lakeformation":           "lakeformation.amazonaws.com",
	"macie2":                  "macie2.amazonaws.com",
	"mailmanager":             "ses.amazonaws.com", // signing name
	"medialive":               "medialive.amazonaws.com",
	"neptunegraph":            "neptune-graph.amazonaws.com",
	"networkfirewall":         "networkfirewall.amazonaws.com",
	"networkmanager":          "networkmanager.amazonaws.com",
	"networksecuritymanager":  "network-security-manager.amazonaws.com",
	"observabilityadmin":      "observabilityadmin.amazonaws.com", // signing name
	"odb":                     "odb.amazonaws.com",                // signing name
	"opensearchserverless":    "aoss.amazonaws.com",               // signing name
	"organizations":           "organizations.amazonaws.com",
	"osis":                    "osis.amazonaws.com",
	"outposts":                "outposts.amazonaws.com",
	"paymentcryptography":     "payment-cryptography.amazonaws.com", // signing name
	"pinpointsmsvoicev2":      "sms-voice.amazonaws.com",            // signing name
	"pricingplanmanager":      "pricingplanmanager.amazonaws.com",
	"quicksight":              "quicksight.amazonaws.com",
	"ram":                     "ram.amazonaws.com",
	"redshift":                "redshift.amazonaws.com",
	"rekognition":             "rekognition.amazonaws.com",
	"resiliencehubv2":         "resiliencehub.amazonaws.com",
	"resourceexplorer2":       "resource-explorer-2.amazonaws.com", // signing name
	"route53resolver":         "route53resolver.amazonaws.com",
	"s3files":                 "s3files.amazonaws.com", // signing name
	"s3tables":                "s3tables.amazonaws.com",
	"s3vectors":               "s3vectors.amazonaws.com", // signing name
	"sagemaker":               "sagemaker.amazonaws.com",
	"scheduler":               "scheduler.amazonaws.com", // signing name
	"securityhub":             "securityhub.amazonaws.com",
	"securitylake":            "securitylake.amazonaws.com",
	"servicequotas":           "servicequotas.amazonaws.com",
	"sfn":                     "states.amazonaws.com",
	"shield":                  "shield.amazonaws.com",
	"ssmcontacts":             "ssmcontacts.amazonaws.com",
	"ssoadmin":                "sso.amazonaws.com",
	"timestreaminfluxdb":      "timestream-influxdb.amazonaws.com", // signing name
	"uxc":                     "uxc.amazonaws.com",                 // signing name
	"wafv2":                   "wafv2.amazonaws.com",
	"workmail":                "workmail.amazonaws.com",
	"workspaces":              "workspaces.amazonaws.com",
	"xray":                    "xray.amazonaws.com",
}

// A type of a mapped service is not left in unmapped, and the event source of
// each package in it is known.
func TestUnmappedNamesNoMappedService(t *testing.T) {
	mapped := map[string]bool{}
	for _, s := range All() {
		mapped[s.Source] = true
		if !slices.Contains(slices.Collect(maps.Values(packages)), s.Source) {
			t.Errorf("%s: no provider package names it in packages", s.Source)
		}
	}
	for name, source := range packages {
		if !mapped[source] {
			t.Errorf("packages has %s, whose %s is not mapped", name, source)
		}
	}
	for name, types := range unmapped {
		source, ok := unmappedSources[name]
		switch {
		case !ok:
			t.Errorf("unmapped has %s, whose event source unmappedSources does not give", name)
		case mapped[source]:
			t.Errorf("unmapped has %s, whose %s is mapped: give %v a rule or a reason in Without", name, source, types)
		}
		if _, ok := packages[name]; ok {
			t.Errorf("unmapped has %s, a package of a mapped service", name)
		}
	}
	for name := range unmappedSources {
		if _, ok := unmapped[name]; !ok {
			t.Errorf("unmappedSources has %s, which is not in unmapped", name)
		}
	}
}
