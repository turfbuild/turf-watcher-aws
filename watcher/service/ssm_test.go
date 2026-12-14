package service

import "testing"

func TestSSMEvents(t *testing.T) {
	testEvents(t, ssm, map[string]string{
		"DeleteParameter failed":  "ssm_parameter name=/example-settings/replicas",
		"DeleteParameter":         "ssm_parameter name=/example-settings/log_level",
		"PutParameter":            "ssm_parameter name=/example-settings/replicas",
		"RegisterManagedInstance": "ignored",
	})
}

func TestSSMModel(t *testing.T) {
	testModelled(t, ssm, []modelled{
		{"DeleteParameters", `{"names":["/a","/b"]}`, "", lines("ssm_parameter name=/a", "ssm_parameter name=/b")},
		{"AddTagsToResource", `{"resourceType":"Parameter","resourceId":"/a"}`, "", "ssm_parameter name=/a"},
		{"AddTagsToResource", `{"resourceType":"Document","resourceId":"patch"}`, "", "ssm_document name=patch"},
		{"AddTagsToResource", `{"resourceType":"Association","resourceId":"a-1"}`, "", "ssm_association association_id=a-1"},
		{"RemoveTagsFromResource", `{"resourceType":"MaintenanceWindow","resourceId":"mw-1"}`, "", "ssm_maintenance_window id=mw-1"},
		{"RemoveTagsFromResource", `{"resourceType":"PatchBaseline","resourceId":"pb-1"}`, "", "ssm_patch_baseline id=pb-1"},
		{"AddTagsToResource", `{"resourceType":"OpsItem","resourceId":"oi-1"}`, "", ""},
		{"UpdateDocument", `{"name":"patch"}`, "", "ssm_document name=patch"},
		{"CreateAssociation", `{"name":"patch"}`, `{"associationDescription":{"associationId":"a-1"}}`, "ssm_association association_id=a-1"},
		{"CreateAssociationBatch", `{"entries":[{},{}]}`, `{"successful":[{"associationId":"a-1"},{"associationId":"a-2"}]}`, lines("ssm_association association_id=a-1", "ssm_association association_id=a-2")},
		{"UpdateAssociation", `{"associationId":"a-1"}`, "", "ssm_association association_id=a-1"},
		// The old form names an instance and a document. The sweep finds it.
		{"DeleteAssociation", `{"name":"patch","instanceId":"i-1"}`, "", "unnamed"},
		{"CreateMaintenanceWindow", `{"name":"sunday"}`, `{"windowId":"mw-1"}`, "ssm_maintenance_window id=mw-1"},
		{"DeleteMaintenanceWindow", `{"windowId":"mw-1"}`, "", lines(
			"ssm_maintenance_window id=mw-1", "+ssm_maintenance_window_target window_id=mw-1", "+ssm_maintenance_window_task window_id=mw-1",
		)},
		{"RegisterTargetWithMaintenanceWindow", `{"windowId":"mw-1"}`, `{"windowTargetId":"t-1"}`, "ssm_maintenance_window_target id=t-1 window_id=mw-1"},
		{"UpdateMaintenanceWindowTarget", `{"windowId":"mw-1","windowTargetId":"t-1"}`, "", "ssm_maintenance_window_target id=t-1 window_id=mw-1"},
		{"RegisterTaskWithMaintenanceWindow", `{"windowId":"mw-1"}`, `{"windowTaskId":"k-1"}`, "ssm_maintenance_window_task id=k-1 window_id=mw-1"},
		{"DeregisterTaskFromMaintenanceWindow", `{"windowId":"mw-1","windowTaskId":"k-1"}`, "", "ssm_maintenance_window_task id=k-1 window_id=mw-1"},
		{"CreatePatchBaseline", `{"name":"b"}`, `{"baselineId":"pb-1"}`, "ssm_patch_baseline id=pb-1"},
		{"UpdatePatchBaseline", `{"baselineId":"pb-1"}`, "", "ssm_patch_baseline id=pb-1"},
		{"RegisterPatchBaselineForPatchGroup", `{"baselineId":"arn:aws:ssm:us-west-2:123456789012:patchbaseline/pb-1","patchGroup":"web"}`, "", "ssm_patch_group baseline_id=pb-1 patch_group=web"},
		{"UpdateServiceSetting", `{"settingId":"/ssm/parameter-store/high-throughput-enabled"}`, "", "ssm_service_setting setting=/ssm/parameter-store/high-throughput-enabled"},
		{"ResetServiceSetting", `{"settingId":"arn:aws:ssm:us-west-2:111122223333:servicesetting/ssm/parameter-store/high-throughput-enabled"}`, "", "ssm_service_setting setting=/ssm/parameter-store/high-throughput-enabled"},
		{"UpdateInstanceInformation", `{"instanceId":"i-1"}`, "", "ignored"},
	})
}
