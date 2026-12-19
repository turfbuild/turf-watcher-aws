package service

import "testing"

func TestEKSModel(t *testing.T) {
	const arn = "arn:aws:eks:us-west-2:111122223333:"
	const role = "arn:aws:iam::111122223333:role/admin"
	testModelled(t, eks, []modelled{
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
		{"TagResource", `{"resourceArn":"arn:aws:ecr:us-west-2:111122223333:repository/prod"}`, "", ""},
		{"TagResource", `{"resourceArn":"` + arn + `cluster/prod/extra"}`, "", ""},
		{"MutateViaKubernetesApi", `{}`, "", "ignored"},
		{"RegisterCluster", `{"name":"prod"}`, "", "ignored"},
	})
}
