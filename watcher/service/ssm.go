package service

var ssm = Service{
	Source: "ssm.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_ssm_parameter",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"DeleteParameter", "PutParameter"},
			Seen:     []string{"DeleteParameter", "PutParameter"},
		},
		{
			Type:     "aws_ssm_parameter",
			Identity: Fields{"name": {{"request.names[]", ""}}},
			Calls:    []string{"DeleteParameters"},
		},
		{
			Type:     "aws_ssm_parameter",
			Identity: Fields{"name": {{"request.resourceId", ""}}},
			When:     map[string]string{"request.resourceType": "Parameter"},
			Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
		},
		{
			Type:     "aws_ssm_document",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CreateDocument", "DeleteDocument", "ModifyDocumentPermission", "UpdateDocument", "UpdateDocumentDefaultVersion"},
		},
		{
			Type:     "aws_ssm_document",
			Identity: Fields{"name": {{"request.resourceId", ""}}},
			When:     map[string]string{"request.resourceType": "Document"},
			Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
		},
		{
			Type:     "aws_ssm_association",
			Identity: Fields{"association_id": {{"response.associationDescription.associationId", ""}}},
			Calls:    []string{"CreateAssociation"},
		},
		{
			Type:     "aws_ssm_association",
			Identity: Fields{"association_id": {{"response.successful[].associationId", ""}}},
			Calls:    []string{"CreateAssociationBatch"},
		},
		{
			Type:     "aws_ssm_association",
			Identity: Fields{"association_id": {{"request.associationId", ""}}},
			Calls:    []string{"DeleteAssociation", "UpdateAssociation"},
		},
		{
			Type:     "aws_ssm_association",
			Identity: Fields{"association_id": {{"request.resourceId", ""}}},
			When:     map[string]string{"request.resourceType": "Association"},
			Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
		},
		{
			Type:     "aws_ssm_maintenance_window",
			Identity: Fields{"id": {{"response.windowId", ""}}},
			Calls:    []string{"CreateMaintenanceWindow"},
		},
		{
			Type:     "aws_ssm_maintenance_window",
			Identity: Fields{"id": {{"request.windowId", ""}}},
			Calls:    []string{"DeleteMaintenanceWindow", "UpdateMaintenanceWindow"},
		},
		{
			Type:     "aws_ssm_maintenance_window",
			Identity: Fields{"id": {{"request.resourceId", ""}}},
			When:     map[string]string{"request.resourceType": "MaintenanceWindow"},
			Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
		},
		{
			Type: "aws_ssm_maintenance_window_target",
			Identity: Fields{
				"window_id": {{"request.windowId", ""}},
				"id":        {{"response.windowTargetId", ""}},
			},
			Calls: []string{"RegisterTargetWithMaintenanceWindow"},
		},
		{
			Type: "aws_ssm_maintenance_window_target",
			Identity: Fields{
				"window_id": {{"request.windowId", ""}},
				"id":        {{"request.windowTargetId", ""}},
			},
			Calls:    []string{"DeregisterTargetFromMaintenanceWindow", "UpdateMaintenanceWindowTarget"},
			GoesWith: []string{"DeleteMaintenanceWindow"},
		},
		{
			Type: "aws_ssm_maintenance_window_task",
			Identity: Fields{
				"window_id": {{"request.windowId", ""}},
				"id":        {{"response.windowTaskId", ""}},
			},
			Calls: []string{"RegisterTaskWithMaintenanceWindow"},
		},
		{
			Type: "aws_ssm_maintenance_window_task",
			Identity: Fields{
				"window_id": {{"request.windowId", ""}},
				"id":        {{"request.windowTaskId", ""}},
			},
			Calls:    []string{"DeregisterTaskFromMaintenanceWindow", "UpdateMaintenanceWindowTask"},
			GoesWith: []string{"DeleteMaintenanceWindow"},
		},
		{
			Type:     "aws_ssm_patch_baseline",
			Identity: Fields{"id": {{"response.baselineId", PatchBaseline}}},
			Calls:    []string{"CreatePatchBaseline"},
		},
		{
			Type:     "aws_ssm_patch_baseline",
			Identity: Fields{"id": {{"request.baselineId", PatchBaseline}}},
			Calls:    []string{"DeletePatchBaseline", "UpdatePatchBaseline"},
		},
		{
			Type:     "aws_ssm_patch_baseline",
			Identity: Fields{"id": {{"request.resourceId", PatchBaseline}}},
			When:     map[string]string{"request.resourceType": "PatchBaseline"},
			Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
		},
		{
			Type: "aws_ssm_patch_group",
			Identity: Fields{
				"baseline_id": {{"request.baselineId", PatchBaseline}},
				"patch_group": {{"request.patchGroup", ""}},
			},
			Calls: []string{"DeregisterPatchBaselineForPatchGroup", "RegisterPatchBaselineForPatchGroup"},
		},
		{
			Type:     "aws_ssm_service_setting",
			Identity: Fields{"setting": {{"request.settingId", ServiceSetting}}},
			Calls:    []string{"ResetServiceSetting", "UpdateServiceSetting"},
		},
	},

	Identities: map[string]Fields{
		"aws_ssm_patch_baseline": {"id": {{"id", PatchBaseline}}},
		"aws_ssm_patch_group": {
			"baseline_id": {{"baseline_id", PatchBaseline}},
			"patch_group": {{"patch_group", ""}},
		},
		"aws_ssm_service_setting": {"setting": {{"arn", ServiceSetting}}},
	},

	Unnamed: map[string][]Form{
		"DeleteAssociation": {{
			At:  "request.instanceId",
			Why: "the older form names a document and an instance, and the identity has the association's ID",
		}},
	},

	NotMapped: map[string][]string{
		"aws_ssm_activation has no identity":             {"CreateActivation", "DeleteActivation"},
		"aws_ssm_default_patch_baseline has no identity": {"RegisterDefaultPatchBaseline"},
		"aws_ssm_resource_data_sync has no identity":     {"CreateResourceDataSync", "DeleteResourceDataSync", "UpdateResourceDataSync"},
		"aws_ssm_parameter has no version labels":        {"LabelParameterVersion", "UnlabelParameterVersion"},
		"aws_ssm_document has no review metadata":        {"UpdateDocumentMetadata"},
		"no resource type manages it": {
			"AssociateOpsItemRelatedItem", "CreateCloudConnector", "CreateOpsItem", "CreateOpsMetadata", "DeleteCloudConnector", "DeleteOpsItem",
			"DeleteOpsMetadata", "DeleteResourcePolicy", "DeregisterDefaultHostManagementConfiguration", "DeregisterManagedInstance",
			"DisassociateOpsItemRelatedItem", "PutCalendar", "PutResourcePolicy", "RegisterDefaultHostManagementConfiguration",
			"UpdateCloudConnector", "UpdateManagedInstanceRole", "UpdateOpsItem", "UpdateOpsMetadata",
		},
	},
	Ignored: map[string][]string{
		"it runs something and configures nothing": {
			"CancelCommand", "CancelMaintenanceWindowExecution", "ResumeSession", "SendAutomationSignal", "SendCommand", "StartAccessRequest",
			"StartAssociationsOnce", "StartAutomationExecution", "StartChangeRequestExecution", "StartExecutionPreview", "StartSession",
			"StopAutomationExecution", "TerminateSession",
		},
		"the agent on an instance reports": {
			"DeleteInventory", "PutComplianceItems", "PutInventory", "RegisterManagedInstance", "RequestManagedInstanceRoleToken",
			"UpdateAssociationStatus", "UpdateInstanceAssociationStatus", "UpdateInstanceInformation", "UpdateManagedInstancePublicKey",
		},
	},
}
