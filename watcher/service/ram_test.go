package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestRAMEvents(t *testing.T) {
	// RAM's own events of the associations that a call or a deletion
	// changed, CreateResourceShareAssociation and
	// RemoveResourceShareAssociation, name the share in their resources and
	// the rest only in additionalEventData, which no rule reads.
	testEvents(t, ram, map[string]string{
		"AssociateResourceShare": lines(
			"ram_resource_association resource_arn=arn:aws:codebuild:us-west-2:111122223333:report-group/example-ram-a resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000101",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000101",
		),
		"AssociateResourceShare failed": lines(
			"ram_resource_association resource_arn=arn:aws:ec2:us-west-2:111122223333:prefix-list/pl-0aaaaaaaaaaaaaaa3 resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
		),
		"CreatePermission":               "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"CreatePermission failed":        "unnamed",
		"CreatePermissionVersion":        "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"CreateResourceShare":            "not_mapped",
		"CreateResourceShareAssociation": "no_rule",
		"CreateResourceShareFromPolicy":  "not_mapped",
		"DeletePermission":               "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"DeleteResourceShare": lines(
			"+ram_principal_association resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"+ram_resource_association resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
		),
		"DisassociateResourceShare": lines(
			"ram_resource_association resource_arn=arn:aws:codebuild:us-west-2:111122223333:report-group/example-ram-a resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
			"ram_resource_share_associations_exclusive resource_share_arn=arn:aws:ram:us-west-2:111122223333:resource-share/11111111-2222-4333-8444-000000000110",
		),
		"RemoveResourceShareAssociation": "no_rule",
		"TagResource":                    "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"UntagResource":                  "ram_permission arn=arn:aws:ram:us-west-2:111122223333:permission/example-permission",
		"UpdateResourceShare":            "not_mapped",
	})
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
