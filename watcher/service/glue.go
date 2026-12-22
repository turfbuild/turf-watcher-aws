package service

// Glue names a catalog by its name, a job by its name, and a table by its
// catalog's ID, its database and its own name; Glue keeps the names of
// databases and tables in lower case. A call on a table or a database that
// leaves the catalog out means the one whose ID is the account's. Deleting a
// database deletes its tables. A registry is named by its
// name or its ARN, registry/name, and a schema by its registry and name or its
// ARN, schema/registry/name; deleting a registry deletes its schemas. The
// resource policy is the Data Catalog's, which a call without a resource's
// ARN sets.
var glue = Service{
	Source: "glue.amazonaws.com",
	// Glue records the lineage of the tables and jobs that calls write by
	// events of its own, CreateLineageNode and UpdateLineageNode.
	Internal: []string{"CreateLineageNode", "UpdateLineageNode"},

	Rules: []Rule{
		{
			Type:     "aws_glue_catalog",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CreateCatalog"},
		},
		{
			Type:     "aws_glue_catalog",
			Identity: Fields{"name": {{"request.catalogId", ""}}},
			Calls:    []string{"DeleteCatalog", "UpdateCatalog"},
		},
		{
			Type:     "aws_glue_catalog",
			Identity: Fields{"name": {{"request.resourceArn", GlueCatalogOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_glue_catalog_table",
			Identity: Fields{
				"catalog_id":    {{"request.catalogId", ""}, {"account", ""}},
				"database_name": {{"request.databaseName", GlueName}},
				"name":          {{"request.tableInput.name", GlueName}, {"request.name", GlueName}},
			},
			Calls: []string{"CreateTable"},
			Seen:  []string{"CreateTable"},
		},
		{
			// The name that it has, and not one that it is given.
			Type: "aws_glue_catalog_table",
			Identity: Fields{
				"catalog_id":    {{"request.catalogId", ""}, {"account", ""}},
				"database_name": {{"request.databaseName", GlueName}},
				"name":          {{"request.name", GlueName}, {"request.tableInput.name", GlueName}},
			},
			Calls: []string{"DeleteTable", "UpdateTable"},
			Seen:  []string{"DeleteTable", "UpdateTable"},
		},
		{
			Type: "aws_glue_catalog_table",
			Identity: Fields{
				"catalog_id":    {{"request.catalogId", ""}, {"account", ""}},
				"database_name": {{"request.databaseName", GlueName}},
				"name":          {{"request.tablesToDelete[]", GlueName}},
			},
			Calls: []string{"BatchDeleteTable"},
		},
		{
			Type: "aws_glue_catalog_table",
			Identity: Fields{
				"catalog_id":    {{"request.catalogId", ""}, {"account", ""}},
				"database_name": {{"request.name", GlueName}},
			},
			GoesWith: []string{"DeleteDatabase"},
			Seen:     []string{"DeleteDatabase"},
		},
		{
			Type:     "aws_glue_job",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CreateJob"},
			Seen:     []string{"CreateJob"},
		},
		{
			Type:     "aws_glue_job",
			Identity: Fields{"name": {{"request.jobName", ""}}},
			Calls:    []string{"DeleteJob", "UpdateJob", "UpdateJobFromSourceControl"},
			Seen:     []string{"DeleteJob", "UpdateJob"},
		},
		{
			Type:     "aws_glue_job",
			Identity: Fields{"name": {{"request.resourceArn", GlueJobOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"UntagResource"},
		},
		{
			Type:     "aws_glue_registry",
			Identity: Fields{"arn": {{"request.registryName", ""}}},
			Calls:    []string{"CreateRegistry"},
			Seen:     []string{"CreateRegistry"},
		},
		{
			Type:     "aws_glue_registry",
			Identity: Fields{"arn": {{"request.registryId.registryName", ""}, {"request.registryId.registryArn", GlueRegistryOfARN}}},
			Calls:    []string{"DeleteRegistry", "UpdateRegistry"},
			Seen:     []string{"DeleteRegistry", "UpdateRegistry"},
		},
		{
			Type:     "aws_glue_registry",
			Identity: Fields{"arn": {{"request.resourceArn", GlueRegistryOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_glue_resource_policy",
			Identity: Fields{},
			Unless:   []From{{"request.resourceArn", ""}},
			Calls:    []string{"DeleteResourcePolicy", "PutResourcePolicy"},
		},
		{
			Type: "aws_glue_schema",
			Identity: Fields{
				"registry_name": {{"response.schemaArn", GlueSchemaRegistryOfARN}},
				"schema_name":   {{"response.schemaArn", GlueSchemaNameOfARN}},
			},
			Calls: []string{"CreateSchema"},
			Seen:  []string{"CreateSchema"},
		},
		{
			Type: "aws_glue_schema",
			Identity: Fields{
				"registry_name": {{"request.schemaId.registryName", ""}, {"request.schemaId.schemaArn", GlueSchemaRegistryOfARN}},
				"schema_name":   {{"request.schemaId.schemaName", ""}, {"request.schemaId.schemaArn", GlueSchemaNameOfARN}},
			},
			Calls: []string{"DeleteSchema", "DeleteSchemaVersions", "RegisterSchemaVersion", "UpdateSchema"},
			Seen:  []string{"DeleteSchema", "UpdateSchema"},
		},
		{
			Type: "aws_glue_schema",
			Identity: Fields{
				"registry_name": {{"request.resourceArn", GlueSchemaRegistryOfARN}},
				"schema_name":   {{"request.resourceArn", GlueSchemaNameOfARN}},
			},
			Calls: []string{"TagResource", "UntagResource"},
			Seen:  []string{"TagResource"},
		},
		{
			Type:     "aws_glue_schema",
			Identity: Fields{"registry_name": {{"request.registryId.registryName", ""}, {"request.registryId.registryArn", GlueRegistryOfARN}}},
			GoesWith: []string{"DeleteRegistry"},
			Seen:     []string{"DeleteRegistry"},
		},
	},
	Identities: map[string]Fields{
		"aws_glue_catalog_table": {
			"catalog_id":    {{"catalog_id", ""}},
			"database_name": {{"database_name", GlueName}},
			"name":          {{"name", GlueName}},
		},
		"aws_glue_registry": {"arn": {{"arn", GlueRegistryOfARN}}},
		"aws_glue_schema": {
			"registry_name": {{"arn", GlueSchemaRegistryOfARN}},
			"schema_name":   {{"arn", GlueSchemaNameOfARN}},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":   glueTagged,
		"UntagResource": glueTagged,
	},

	NotMapped: map[string][]string{
		"aws_glue_catalog_database has no identity":        {"CreateDatabase", "UpdateDatabase"},
		"aws_glue_catalog_table_optimizer has no identity": {"CreateTableOptimizer", "DeleteTableOptimizer", "UpdateTableOptimizer"},
		"aws_glue_classifier has no identity":              {"CreateClassifier", "DeleteClassifier", "UpdateClassifier"},
		"aws_glue_connection has no identity":              {"BatchDeleteConnection", "CreateConnection", "DeleteConnection", "UpdateConnection"},
		"aws_glue_crawler has no identity": {
			"CreateCrawler", "DeleteCrawler", "StartCrawlerSchedule", "StopCrawlerSchedule", "UpdateCrawler", "UpdateCrawlerSchedule",
		},
		"aws_glue_data_catalog_encryption_settings has no identity": {"PutDataCatalogEncryptionSettings"},
		"aws_glue_data_quality_ruleset has no identity":             {"CreateDataQualityRuleset", "DeleteDataQualityRuleset", "UpdateDataQualityRuleset"},
		"aws_glue_dev_endpoint has no identity":                     {"CreateDevEndpoint", "DeleteDevEndpoint", "UpdateDevEndpoint"},
		"aws_glue_ml_transform has no identity":                     {"CreateMLTransform", "DeleteMLTransform", "UpdateMLTransform"},
		"aws_glue_partition has no identity": {
			"BatchCreatePartition", "BatchDeletePartition", "BatchUpdatePartition", "CreatePartition", "DeletePartition", "UpdatePartition",
		},
		"aws_glue_partition_index has no identity":        {"CreatePartitionIndex", "DeletePartitionIndex"},
		"aws_glue_security_configuration has no identity": {"CreateSecurityConfiguration", "DeleteSecurityConfiguration"},
		"aws_glue_trigger has no identity":                {"CreateTrigger", "DeleteTrigger", "StartTrigger", "StopTrigger", "UpdateTrigger"},
		"aws_glue_user_defined_function has no identity":  {"CreateUserDefinedFunction", "DeleteUserDefinedFunction", "UpdateUserDefinedFunction"},
		"aws_glue_workflow has no identity":               {"CreateWorkflow", "DeleteWorkflow", "UpdateWorkflow"},
		"no resource type manages a blueprint, a custom entity type, a usage profile, a connection type, a column statistics task or a data quality evaluation": {
			"CreateBlueprint", "CreateColumnStatisticsTaskSettings", "CreateCustomEntityType", "CreateDataQualityEvaluationConfig",
			"CreateUsageProfile", "DeleteBlueprint", "DeleteColumnStatisticsTaskSettings", "DeleteConnectionType",
			"DeleteCustomEntityType", "DeleteDataQualityEvaluationConfig", "DeleteUsageProfile", "RegisterConnectionType",
			"StartColumnStatisticsTaskRunSchedule", "StopColumnStatisticsTaskRunSchedule", "UpdateBlueprint",
			"UpdateColumnStatisticsTaskSettings", "UpdateDataQualityEvaluationConfig", "UpdateUsageProfile",
		},
		"no resource type manages an integration, Identity Center's configuration, the catalog's export or a system table": {
			"CreateGlueIdentityCenterConfiguration", "CreateIntegration", "CreateIntegrationResourceProperty",
			"CreateIntegrationTableProperties", "DeleteGlueIdentityCenterConfiguration", "DeleteIntegration",
			"DeleteIntegrationResourceProperty", "DeleteIntegrationTableProperties", "ModifyIntegration",
			"PutDataCatalogExportConfiguration", "UpdateGlueIdentityCenterConfiguration", "UpdateIntegrationResourceProperty",
			"UpdateIntegrationTableProperties", "UpdateSystemTable",
		},
		"no resource type manages an asset, a form type, an attachment or a glossary": {
			"AssociateGlossaryTerms", "CreateGlossary", "CreateGlossaryTerm", "DeleteAsset", "DeleteAttachment", "DeleteFormType",
			"DeleteGlossary", "DeleteGlossaryTerm", "DisassociateGlossaryTerms", "PutAsset", "PutAttachment", "PutFormType",
			"UpdateAsset", "UpdateGlossary", "UpdateGlossaryTerm",
		},
		"it imports Athena's catalog, and names none of the tables that it writes": {"ImportCatalogToGlue"},
		"no resource type manages a lineage node":                                  {"CreateLineageNode", "UpdateLineageNode"},
	},
	Ignored: map[string][]string{
		"it runs, stops or tests jobs, crawlers, workflows, blueprints, tasks or sessions, and configures nothing": {
			"BatchStopJobRun", "CancelDataQualityRuleRecommendationRun", "CancelDataQualityRulesetEvaluationRun", "CancelMLTaskRun",
			"CancelStatement", "CreateSession", "DeleteSession", "PutWorkflowRunProperties", "ResetJobBookmark", "ResumeWorkflowRun",
			"RunStatement", "StartBlueprintRun", "StartColumnStatisticsTaskRun", "StartCrawler",
			"StartDataQualityRuleRecommendationRun", "StartDataQualityRulesetEvaluationRun", "StartExportLabelsTaskRun",
			"StartImportLabelsTaskRun", "StartJobRun", "StartJobUpgradeAnalysis", "StartMLEvaluationTaskRun",
			"StartMLLabelingSetGenerationTaskRun", "StartMaterializedViewRefreshTaskRun", "StartWorkflowRun",
			"StopColumnStatisticsTaskRun", "StopCrawler", "StopJobUpgradeAnalysis", "StopMaterializedViewRefreshTaskRun",
			"StopSession", "StopWorkflowRun", "TestConnection",
		},
		"it writes statistics, results, annotations, lineage, older versions or a version's metadata, which no configuration holds": {
			"BatchDeleteTableVersion", "BatchPutDataQualityStatisticAnnotation", "DeleteColumnStatisticsForPartition",
			"DeleteColumnStatisticsForTable", "DeleteTableVersion", "PostLineageEvent", "PublishDataQualityResultV2",
			"PutDataQualityProfileAnnotation", "PutSchemaVersionMetadata", "RemoveSchemaVersionMetadata",
			"UpdateColumnStatisticsForPartition", "UpdateColumnStatisticsForTable",
		},
		"it writes a script to a repository, or makes one, and configures nothing": {"CreateScript", "UpdateSourceControlFromJob"},
		"it reads": {"DescribeConnectionType", "DescribeEntity", "ListConnectionTypes", "ListEntities"},
		"it is a permission and not a call": {
			"AuthorizeInboundIntegration", "BatchGetStageFiles", "CreateInboundIntegration", "DeregisterDataPreview",
			"FederateAuthorization", "GetDataPreviewStatement", "GetEnvironment", "GetExecutors", "GetExecutorsThreads",
			"GetLogParsingStatus", "GetNotebookInstanceStatus", "GetQueries", "GetQuery", "GetRecipeAction", "GetStage",
			"GetStageAttempt", "GetStageAttemptTaskList", "GetStageAttemptTaskSummary", "GetStageFiles", "GetStages", "GetStorage",
			"GetStorageUnit", "GlueNotebookAuthorize", "GlueNotebookRefreshCredentials", "ManagedConnector", "NotifyEvent",
			"RefreshOAuth2Tokens", "RenameTable", "RequestLogParsing", "RunDataPreviewStatement", "SendFeedback", "SendMetadata",
			"SendRecipeAction", "StartCompletion", "StartNotebook", "TerminateNotebook", "UpgradeJob", "UseGlueStudio",
			"UseMLTransforms",
		},
	},
}

// glueTagged are the objects that the tag calls take and that have no
// identity.
var glueTagged = kinds("request.resourceArn", "it has no identity",
	"blueprint/", "connection/", "crawler/", "customEntityType/", "database/", "dataQualityRuleset/", "devEndpoint/",
	"mlTransform/", "session/", "trigger/", "usageProfile/", "workflow/")
