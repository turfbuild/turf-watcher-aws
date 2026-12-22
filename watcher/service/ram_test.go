package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestRAMEvents(t *testing.T) {
	// RAM's own events of associations, CreateResourceShareAssociation and
	// RemoveResourceShareAssociation, are of three kinds: a resource's, a
	// principal's and a permission's. Each is in a file of its own.
	testEventFiles(t, ram, map[string]map[string]string{"ram": {
		"AssociateResourceShare": lines(
			"ram_resource_association resource_arn=arn:aws:codebuild:us-west-2:111122223333:report-group/example-ram-a resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000101",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000101",
		),
		"AssociateResourceShare failed": lines(
			"ram_resource_association resource_arn=arn:aws:ec2:us-west-2:111122223333:prefix-list/pl-0aaaaaaaaaaaaaaa3 resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
		),
		"CreatePermission":        "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"CreatePermission failed": "unnamed",
		"CreatePermissionVersion": "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"CreateResourceShare":     "not_mapped",
		"CreateResourceShareAssociation": lines(
			"ram_resource_association resource_arn=arn:aws:codebuild:us-west-2:111122223333:report-group/example-ram-a resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
		),
		"CreateResourceShareFromPolicy": "not_mapped",
		"DeletePermission":              "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"DeleteResourceShare": lines(
			"+ram_principal_association resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"+ram_resource_association resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
		),
		"DisassociateResourceShare": lines(
			"ram_resource_association resource_arn=arn:aws:codebuild:us-west-2:111122223333:report-group/example-ram-a resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
		),
		"RemoveResourceShareAssociation": lines(
			"ram_resource_association resource_arn=arn:aws:codebuild:us-west-2:111122223333:report-group/example-reports resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000112",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000112",
		),
		"TagResource":         "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"UntagResource":       "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"UpdateResourceShare": "not_mapped",
	}, "ram-principal": {
		"RemoveResourceShareAssociation": lines(
			"ram_principal_association principal=111122223333 resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000112",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000112",
		),
	}, "ram-permission": {
		"CreateResourceShareAssociation": "unnamed",
		"RemoveResourceShareAssociation": "unnamed",
	}})
}

func TestRAMModel(t *testing.T) {
	const (
		arn        = "arn:aws:ram:us-west-2:111122223333:"
		share      = arn + "resource-share/0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0"
		permission = arn + "permission/subnets"
		subnet     = "arn:aws:ec2:us-west-2:111122223333:subnet/subnet-1"
	)
	testModelled(t, ram, []modelled{
		// Each principal and each resource is an association.
		{"AssociateResourceShare", `{"resourceShareArn":"` + share + `","principals":["444455556666","555566667777"],"resourceArns":["` + subnet + `"]}`, "", lines(
			"ram_principal_association principal=444455556666 resource_share_arn="+share,
			"ram_principal_association principal=555566667777 resource_share_arn="+share,
			"ram_resource_association resource_arn="+subnet+" resource_share_arn="+share,
			"ram_resource_share_associations_exclusive resource_share_arn="+share,
		)},
		{"DisassociateResourceShare", `{"resourceShareArn":"` + share + `","principals":["444455556666"]}`, "", lines(
			"ram_principal_association principal=444455556666 resource_share_arn="+share,
			"ram_resource_share_associations_exclusive resource_share_arn="+share,
		)},
		{"DisassociateResourceShare", `{"resourceShareArn":"` + share + `","resourceArns":["` + subnet + `"]}`, "", lines(
			"ram_resource_association resource_arn="+subnet+" resource_share_arn="+share,
			"ram_resource_share_associations_exclusive resource_share_arn="+share,
		)},
		// Deleting a share takes its associations along.
		{"DeleteResourceShare", `{"resourceShareArn":"` + share + `"}`, "", lines(
			"+ram_principal_association resource_share_arn="+share,
			"+ram_resource_association resource_share_arn="+share,
			"ram_resource_share_associations_exclusive resource_share_arn="+share,
		)},
		{"CreatePermission", `{"name":"subnets","resourceType":"ec2:Subnet","policyTemplate":"{}"}`, `{"permission":{"arn":"` + permission + `","version":"1"}}`,
			"ram_permission arn=" + permission},
		{"CreatePermissionVersion", `{"permissionArn":"` + permission + `","policyTemplate":"{}"}`, "", "ram_permission arn=" + permission},
		{"SetDefaultPermissionVersion", `{"permissionArn":"` + permission + `","permissionVersion":2}`, "", "ram_permission arn=" + permission},
		{"DeletePermission", `{"permissionArn":"` + permission + `"}`, "", "ram_permission arn=" + permission},
		{"TagResource", `{"resourceArn":"` + permission + `","tags":[{"key":"a","value":"b"}]}`, "", "ram_permission arn=" + permission},
		{"UntagResource", `{"resourceShareArn":"` + share + `","tagKeys":["a"]}`, "", "unnamed"},
		{"CreateResourceShare", `{"name":"subnets"}`, "", "not_mapped"},
	})
}

// RAM's own events of associations, as the capture recorded them, with the
// share in resources and the rest in additionalEventData.
func TestRAMOwnEvents(t *testing.T) {
	const (
		share  = "arn:aws:ram:us-west-2:111122223333:resource-share/0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0"
		subnet = "arn:aws:ec2:us-west-2:111122223333:subnet/subnet-1"
	)
	for _, tt := range []struct{ name, resources, additional, want, form string }{
		{"CreateResourceShareAssociation", share, `{"AssociatedResource":"` + subnet + `","AssociationMetadata":{"AssociationType":"AWS::RAM::ResourceAssociation"}}`, lines(
			"ram_resource_association resource_arn="+subnet+" resource_share_arn="+share, "ram_resource_share_associations_exclusive resource_share_arn="+share,
		), ""},
		{"RemoveResourceShareAssociation", share, `{"DisassociatedResourceArn":"` + subnet + `","AssociationMetadata":{"AssociationType":"AWS::RAM::ResourceAssociation"}}`, lines(
			"ram_resource_association resource_arn="+subnet+" resource_share_arn="+share, "ram_resource_share_associations_exclusive resource_share_arn="+share,
		), ""},
		{"RemoveResourceShareAssociation", share, `{"DisassociatedPrincipal":"444455556666","AssociationMetadata":{"AssociationType":"AWS::RAM::PrincipalAssociation"}}`, lines(
			"ram_principal_association principal=444455556666 resource_share_arn="+share, "ram_resource_share_associations_exclusive resource_share_arn="+share,
		), ""},
		// A permission's association is the share's, which has no identity.
		{"CreateResourceShareAssociation", share, `{"PermissionArn":"arn:aws:ram::aws:permission/AWSRAMDefaultPermissionSubnet","PermissionVersion":"1"}`,
			"unnamed", "additional.PermissionArn"},
		{"RemoveResourceShareAssociation", share, `{"PermissionArn":"arn:aws:ram::aws:permission/AWSRAMDefaultPermissionSubnet","PermissionVersion":"1"}`,
			"unnamed", "additional.PermissionArn"},
		// Only a share's ARN in resources names the share.
		{"RemoveResourceShareAssociation", subnet, `{"DisassociatedResourceArn":"` + subnet + `"}`, "unnamed", ""},
		// Another association, such as a source's, is still one of the share's.
		{"CreateResourceShareAssociation", share, `{}`, "ram_resource_share_associations_exclusive resource_share_arn=" + share, ""},
	} {
		record := `{"eventID":"e","eventTime":"2026-12-20T20:28:03Z","eventType":"AwsServiceEvent","eventSource":"ram.amazonaws.com",
			"eventName":"` + tt.name + `","awsRegion":"us-west-2","recipientAccountId":"111122223333","userIdentity":{"invokedBy":"ram.amazonaws.com"},
			"requestParameters":null,"responseElements":null,"resources":[{"type":"AWS::RAM::ResourceShare","ARN":"` + tt.resources + `"}],
			"additionalEventData":` + tt.additional + `}`
		if got := objects(t, record); got != tt.want {
			t.Errorf("%s %s wrote\n%s\nwant\n%s", tt.name, tt.additional, got, tt.want)
		}
		if _, form := Default.Known(event(t, record)); form != tt.form {
			t.Errorf("%s %s: known in the form %q, want %q", tt.name, tt.additional, form, tt.form)
		}
	}
}
