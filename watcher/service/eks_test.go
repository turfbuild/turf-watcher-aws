package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestEKSEvents(t *testing.T) {
	testEvents(t, eks, map[string]string{
		"AssociateAccessPolicy":        "eks_access_policy_association cluster_name=example-eks policy_arn=arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy principal_arn=arn:aws:iam::111122223333:role/example-eks-pod",
		"CreateAccessEntry":            "eks_access_entry cluster_name=example-eks principal_arn=arn:aws:iam::111122223333:role/example-eks-pod",
		"CreateAddon":                  "eks_addon addon_name=kube-proxy cluster_name=example-eks",
		"CreateCluster":                "eks_cluster name=example-eks",
		"CreatePodIdentityAssociation": "eks_pod_identity_association association_id=a-abcdefghij0123456 cluster_name=example-eks",
		"DeleteAccessEntry": lines(
			"+eks_access_policy_association cluster_name=example-eks principal_arn=arn:aws:iam::111122223333:role/example-eks-pod",
			"eks_access_entry cluster_name=example-eks principal_arn=arn:aws:iam::111122223333:role/example-eks-pod",
		),
		"DeleteAddon": "eks_addon addon_name=kube-proxy cluster_name=example-eks",
		"DeleteCluster": lines(
			"+eks_access_entry cluster_name=example-eks",
			"+eks_access_policy_association cluster_name=example-eks",
			"+eks_addon cluster_name=example-eks",
			"+eks_capability cluster_name=example-eks",
			"+eks_identity_provider_config cluster_name=example-eks",
			"+eks_pod_identity_association cluster_name=example-eks",
			"eks_cluster name=example-eks",
		),
		"DeletePodIdentityAssociation":    "eks_pod_identity_association association_id=a-abcdefghij0123456 cluster_name=example-eks",
		"DisassociateAccessPolicy":        "eks_access_policy_association cluster_name=example-eks policy_arn=arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy principal_arn=arn:aws:iam::111122223333:role/example-eks-pod",
		"DisassociateAccessPolicy failed": "eks_access_policy_association cluster_name=example-eks policy_arn=arn:aws:eks::aws:cluster-access-policy/AmazonEKSEventPolicy principal_arn=arn:aws:iam::111122223333:role/aws-service-role/eks.amazonaws.com/AWSServiceRoleForAmazonEKS",
		"TagResource":                     "eks_pod_identity_association association_id=a-abcdefghij0123456 cluster_name=example-eks",
		"UntagResource":                   "eks_cluster name=example-eks",
		"UpdateAccessEntry":               "eks_access_entry cluster_name=example-eks principal_arn=arn:aws:iam::111122223333:role/example-eks-pod",
		"UpdateAddon":                     "eks_addon addon_name=kube-proxy cluster_name=example-eks",
		"UpdateClusterConfig":             "eks_cluster name=example-eks",
		"UpdatePodIdentityAssociation":    "eks_pod_identity_association association_id=a-abcdefghij0123456 cluster_name=example-eks",
	})
}

func TestEKSModel(t *testing.T) {
	const arn = "arn:aws:eks:us-west-2:111122223333:"
	const role = "arn:aws:iam::111122223333:role/admin"
	testModelled(t, eks, []modelled{
		// Recorded: the cluster in a URL is name, and an ARN in a URL is percent-encoded.
		{"UpdateAccessEntry", `{"name":"prod","principalArn":"arn%3Aaws%3Aiam%3A%3A111122223333%3Arole%2Fadmin"}`, "",
			"eks_access_entry cluster_name=prod principal_arn=" + role},
		{"DisassociateAccessPolicy", `{"name":"prod","principalArn":"arn%3Aaws%3Aiam%3A%3A111122223333%3Arole%2Fadmin",` +
			`"policyArn":"arn%3Aaws%3Aeks%3A%3Aaws%3Acluster-access-policy%2FAmazonEKSViewPolicy"}`, "",
			"eks_access_policy_association cluster_name=prod policy_arn=arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy principal_arn=" + role},
		{"CreateNodegroup", `{"name":"prod","nodegroupName":"workers"}`, "", "eks_node_group cluster_name=prod node_group_name=workers"},
		// A value that is not percent-encoded right names nothing.
		{"UpdateAccessEntry", `{"name":"prod","principalArn":"arn%ZZ"}`, "", "unnamed"},
		{"DeleteAccessEntry", `{"name":"prod","principalArn":"arn%3Aaws%3Aiam%3A%3A111122223333%3Arole%2Fbad%zz"}`, "", "unnamed"},
		{"DisassociateAccessPolicy", `{"name":"prod","principalArn":"arn%3Aaws%3Aiam%3A%3A111122223333%3Arole%2Fadmin",` +
			`"policyArn":"arn%3Aaws%3Aeks%3A%3Aaws%3Acluster-access-policy%2F%zz"}`, "", "unnamed"},
		// A body has a value as it is, and an IAM path may have a % of its own.
		{"CreateAccessEntry", `{"clusterName":"prod","principalArn":"arn:aws:iam::111122223333:role/a%2Fb/r"}`, "",
			"eks_access_entry cluster_name=prod principal_arn=arn:aws:iam::111122223333:role/a%2Fb/r"},
		{"AssociateAccessPolicy", `{"name":"prod","principalArn":"arn%3Aaws%3Aiam%3A%3A111122223333%3Arole%2Fa%252Fb%2Fr",` +
			`"policyArn":"arn:aws:eks::aws:cluster-access-policy/Team%Policy"}`, "",
			"eks_access_policy_association cluster_name=prod policy_arn=arn:aws:eks::aws:cluster-access-policy/Team%Policy principal_arn=arn:aws:iam::111122223333:role/a%2Fb/r"},
		{"DeleteAccessEntry", `{"name":"prod","principalArn":"arn%3Aaws%3Aiam%3A%3A111122223333%3Arole%2Fa%252Fb%2Fr"}`, "", lines(
			"eks_access_entry cluster_name=prod principal_arn=arn:aws:iam::111122223333:role/a%2Fb/r",
			"+eks_access_policy_association cluster_name=prod principal_arn=arn:aws:iam::111122223333:role/a%2Fb/r",
		)},
		{"CreateCluster", `{"name":"prod","version":"1.33"}`, "", "eks_cluster name=prod"},
		{"UpdateClusterVersion", `{"name":"prod","version":"1.34"}`, "", "eks_cluster name=prod"},
		{"AssociateEncryptionConfig", `{"clusterName":"prod"}`, "", "eks_cluster name=prod"},
		{"DeleteCluster", `{"name":"prod"}`, "", lines(
			"eks_cluster name=prod", "+eks_access_entry cluster_name=prod", "+eks_access_policy_association cluster_name=prod",
			"+eks_addon cluster_name=prod", "+eks_capability cluster_name=prod", "+eks_identity_provider_config cluster_name=prod",
			"+eks_pod_identity_association cluster_name=prod",
		)},
		{"UpdateNodegroupConfig", `{"clusterName":"prod","nodegroupName":"workers"}`, "", "eks_node_group cluster_name=prod node_group_name=workers"},
		{"UpdateAddon", `{"clusterName":"prod","addonName":"vpc-cni"}`, "", "eks_addon addon_name=vpc-cni cluster_name=prod"},
		{"DeleteFargateProfile", `{"clusterName":"prod","fargateProfileName":"system"}`, "", "eks_fargate_profile cluster_name=prod fargate_profile_name=system"},
		{"AssociateIdentityProviderConfig", `{"clusterName":"prod","oidc":{"identityProviderConfigName":"corp","issuerUrl":"https://idp.example.com"}}`, "",
			"eks_identity_provider_config cluster_name=prod identity_provider_config_name=corp"},
		{"DisassociateIdentityProviderConfig", `{"clusterName":"prod","identityProviderConfig":{"type":"oidc","name":"corp"}}`, "",
			"eks_identity_provider_config cluster_name=prod identity_provider_config_name=corp"},
		{"CreatePodIdentityAssociation", `{"clusterName":"prod","namespace":"ns","serviceAccount":"sa"}`, `{"association":{"associationId":"a-1"}}`,
			"eks_pod_identity_association association_id=a-1 cluster_name=prod"},
		{"UpdatePodIdentityAssociation", `{"clusterName":"prod","associationId":"a-1"}`, "", "eks_pod_identity_association association_id=a-1 cluster_name=prod"},
		{"UpdateAccessEntry", `{"clusterName":"prod","principalArn":"` + role + `"}`, "", "eks_access_entry cluster_name=prod principal_arn=" + role},
		{"DeleteAccessEntry", `{"clusterName":"prod","principalArn":"` + role + `"}`, "", lines(
			"eks_access_entry cluster_name=prod principal_arn="+role, "+eks_access_policy_association cluster_name=prod principal_arn="+role,
		)},
		{"DisassociateAccessPolicy", `{"clusterName":"prod","principalArn":"` + role + `","policyArn":"arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy"}`, "",
			"eks_access_policy_association cluster_name=prod policy_arn=arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy principal_arn=" + role},
		{"UpdateCapability", `{"clusterName":"prod","capabilityName":"argocd"}`, "", "eks_capability capability_name=argocd cluster_name=prod"},
		// Tags, by the ARN of each kind of object.
		{"TagResource", `{"resourceArn":"` + arn + `cluster/prod"}`, "", "eks_cluster name=prod"},
		{"TagResource", `{"resourceArn":"` + arn + `nodegroup/prod/workers/9ec2c2f2-1111-2222-3333-444455556666"}`, "", "eks_node_group cluster_name=prod node_group_name=workers"},
		{"UntagResource", `{"resourceArn":"` + arn + `addon/prod/vpc-cni/9ec2c2f2-1111"}`, "", "eks_addon addon_name=vpc-cni cluster_name=prod"},
		{"TagResource", `{"resourceArn":"` + arn + `fargateprofile/prod/system/9ec2c2f2-1111"}`, "", "eks_fargate_profile cluster_name=prod fargate_profile_name=system"},
		{"TagResource", `{"resourceArn":"` + arn + `identityproviderconfig/prod/oidc/corp/9ec2c2f2-1111"}`, "",
			"eks_identity_provider_config cluster_name=prod identity_provider_config_name=corp"},
		{"TagResource", `{"resourceArn":"` + arn + `podidentityassociation/prod/a-1"}`, "", "eks_pod_identity_association association_id=a-1 cluster_name=prod"},
		{"TagResource", `{"resourceArn":"` + arn + `access-entry/prod/role/111122223333/admin/9ec2c2f2-1111"}`, "", "+eks_access_entry cluster_name=prod"},
		// Not EKS's, or of no kind that a rule reads.
		{"TagResource", `{"resourceArn":"arn:aws:ecr:us-west-2:111122223333:repository/prod"}`, "", "unnamed"},
		{"TagResource", `{"resourceArn":"` + arn + `cluster/prod/extra"}`, "", "unnamed"},
		{"MutateViaKubernetesApi", `{}`, "", "ignored"},
		{"RegisterCluster", `{"name":"prod"}`, "", "not_mapped"},
	})
}
