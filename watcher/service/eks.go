package service

import "slices"

// EKS names a cluster's objects by the cluster's name and their own. Deleting
// a cluster deletes what it has but its node groups and Fargate profiles,
// which must be gone first, and deleting an access entry deletes its
// policies. The tag calls name an object by its ARN, which has the cluster
// and the object's name, but for an access entry, whose ARN has a part of
// its principal: those tags go to every access entry of the cluster.
// CloudTrail records the cluster that a call's URL names as name, where the
// API's model says clusterName, and an ARN in a URL percent-encoded.
var eks = Service{
	Source: "eks.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_eks_cluster",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CancelUpdate", "CreateCluster", "DeleteCluster", "UpdateClusterConfig", "UpdateClusterVersion"},
			Seen:     []string{"CreateCluster", "DeleteCluster", "UpdateClusterConfig"},
		},
		{
			Type:     "aws_eks_cluster",
			Identity: Fields{"name": {{"request.name", ""}, {"request.clusterName", ""}}},
			Calls: []string{
				"ActivateCertificateAuthority", "AssociateEncryptionConfig", "CreateCertificateAuthority",
				"DeleteCertificateAuthority",
			},
		},
		{
			Type:     "aws_eks_cluster",
			Identity: Fields{"name": {{"request.resourceArn", EKSClusterOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"UntagResource"},
		},
		{
			Type: "aws_eks_node_group",
			Identity: Fields{
				"cluster_name":    {{"request.name", ""}, {"request.clusterName", ""}},
				"node_group_name": {{"request.nodegroupName", ""}},
			},
			Calls: []string{"CreateNodegroup", "DeleteNodegroup", "UpdateNodegroupConfig", "UpdateNodegroupVersion"},
		},
		{
			Type: "aws_eks_node_group",
			Identity: Fields{
				"cluster_name":    {{"request.resourceArn", EKSParentOfARN}},
				"node_group_name": {{"request.resourceArn", EKSNodegroupOfARN}},
			},
			Calls: []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_eks_addon",
			Identity: Fields{
				"addon_name":   {{"request.addonName", ""}},
				"cluster_name": {{"request.name", ""}, {"request.clusterName", ""}},
			},
			Calls: []string{"CreateAddon", "DeleteAddon", "UpdateAddon"},
			Seen:  []string{"CreateAddon", "DeleteAddon", "UpdateAddon"},
		},
		{
			Type: "aws_eks_addon",
			Identity: Fields{
				"addon_name":   {{"request.resourceArn", EKSAddonOfARN}},
				"cluster_name": {{"request.resourceArn", EKSParentOfARN}},
			},
			Calls: []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_eks_addon",
			Identity: Fields{"cluster_name": {{"request.name", ""}}},
			GoesWith: []string{"DeleteCluster"},
			Seen:     []string{"DeleteCluster"},
		},
		{
			Type: "aws_eks_fargate_profile",
			Identity: Fields{
				"cluster_name":         {{"request.name", ""}, {"request.clusterName", ""}},
				"fargate_profile_name": {{"request.fargateProfileName", ""}},
			},
			Calls: []string{"CreateFargateProfile", "DeleteFargateProfile"},
		},
		{
			Type: "aws_eks_fargate_profile",
			Identity: Fields{
				"cluster_name":         {{"request.resourceArn", EKSParentOfARN}},
				"fargate_profile_name": {{"request.resourceArn", EKSFargateProfileOfARN}},
			},
			Calls: []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_eks_identity_provider_config",
			Identity: Fields{
				"cluster_name":                  {{"request.name", ""}, {"request.clusterName", ""}},
				"identity_provider_config_name": {{"request.oidc.identityProviderConfigName", ""}},
			},
			Calls: []string{"AssociateIdentityProviderConfig"},
		},
		{
			Type: "aws_eks_identity_provider_config",
			Identity: Fields{
				"cluster_name":                  {{"request.name", ""}, {"request.clusterName", ""}},
				"identity_provider_config_name": {{"request.identityProviderConfig.name", ""}},
			},
			Calls: []string{"DisassociateIdentityProviderConfig"},
		},
		{
			Type: "aws_eks_identity_provider_config",
			Identity: Fields{
				"cluster_name":                  {{"request.resourceArn", EKSParentOfARN}},
				"identity_provider_config_name": {{"request.resourceArn", EKSIdentityProviderConfigOfARN}},
			},
			Calls: []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_eks_identity_provider_config",
			Identity: Fields{"cluster_name": {{"request.name", ""}}},
			GoesWith: []string{"DeleteCluster"},
			Seen:     []string{"DeleteCluster"},
		},
		{
			Type: "aws_eks_pod_identity_association",
			Identity: Fields{
				"association_id": {{"response.association.associationId", ""}},
				"cluster_name":   {{"request.name", ""}, {"request.clusterName", ""}},
			},
			Calls: []string{"CreatePodIdentityAssociation"},
			Seen:  []string{"CreatePodIdentityAssociation"},
		},
		{
			Type: "aws_eks_pod_identity_association",
			Identity: Fields{
				"association_id": {{"request.associationId", ""}},
				"cluster_name":   {{"request.name", ""}, {"request.clusterName", ""}},
			},
			Calls: []string{"DeletePodIdentityAssociation", "UpdatePodIdentityAssociation"},
			Seen:  []string{"DeletePodIdentityAssociation", "UpdatePodIdentityAssociation"},
		},
		{
			Type: "aws_eks_pod_identity_association",
			Identity: Fields{
				"association_id": {{"request.resourceArn", EKSPodIdentityAssociationOfARN}},
				"cluster_name":   {{"request.resourceArn", EKSParentOfARN}},
			},
			Calls: []string{"TagResource", "UntagResource"},
			Seen:  []string{"TagResource"},
		},
		{
			Type:     "aws_eks_pod_identity_association",
			Identity: Fields{"cluster_name": {{"request.name", ""}}},
			GoesWith: []string{"DeleteCluster"},
			Seen:     []string{"DeleteCluster"},
		},
		{
			// The principal is in the body of the call that makes an entry, and
			// in the URL's path of the others, which CloudTrail records
			// percent-encoded.
			Type: "aws_eks_access_entry",
			Identity: Fields{
				"cluster_name":  {{"request.name", ""}, {"request.clusterName", ""}},
				"principal_arn": {{"request.principalArn", ""}},
			},
			Calls: []string{"CreateAccessEntry"},
			Seen:  []string{"CreateAccessEntry"},
		},
		{
			Type: "aws_eks_access_entry",
			Identity: Fields{
				"cluster_name":  {{"request.name", ""}, {"request.clusterName", ""}},
				"principal_arn": {{"request.principalArn", PathEscaped}},
			},
			Calls: []string{"DeleteAccessEntry", "UpdateAccessEntry"},
			Seen:  []string{"DeleteAccessEntry", "UpdateAccessEntry"},
		},
		{
			Type:     "aws_eks_access_entry",
			Identity: Fields{"cluster_name": {{"request.name", ""}}},
			GoesWith: []string{"DeleteCluster"},
			Seen:     []string{"DeleteCluster"},
		},
		{
			// The ARN of an access entry does not hold its principal's.
			Type:     "aws_eks_access_entry",
			Identity: Fields{"cluster_name": {{"request.resourceArn", EKSAccessEntryClusterOfARN}}},
			GoesWith: []string{"TagResource", "UntagResource"},
		},
		{
			// The policy is in the body, and the principal in the URL's path.
			Type: "aws_eks_access_policy_association",
			Identity: Fields{
				"cluster_name":  {{"request.name", ""}, {"request.clusterName", ""}},
				"policy_arn":    {{"request.policyArn", ""}},
				"principal_arn": {{"request.principalArn", PathEscaped}},
			},
			Calls: []string{"AssociateAccessPolicy"},
			Seen:  []string{"AssociateAccessPolicy"},
		},
		{
			// Both are in the URL's path.
			Type: "aws_eks_access_policy_association",
			Identity: Fields{
				"cluster_name":  {{"request.name", ""}, {"request.clusterName", ""}},
				"policy_arn":    {{"request.policyArn", PathEscaped}},
				"principal_arn": {{"request.principalArn", PathEscaped}},
			},
			Calls: []string{"DisassociateAccessPolicy"},
			Seen:  []string{"DisassociateAccessPolicy"},
		},
		{
			Type: "aws_eks_access_policy_association",
			Identity: Fields{
				"cluster_name":  {{"request.name", ""}, {"request.clusterName", ""}},
				"principal_arn": {{"request.principalArn", PathEscaped}},
			},
			GoesWith: []string{"DeleteAccessEntry"},
			Seen:     []string{"DeleteAccessEntry"},
		},
		{
			Type:     "aws_eks_access_policy_association",
			Identity: Fields{"cluster_name": {{"request.name", ""}}},
			GoesWith: []string{"DeleteCluster"},
			Seen:     []string{"DeleteCluster"},
		},
		{
			Type: "aws_eks_capability",
			Identity: Fields{
				"capability_name": {{"request.capabilityName", ""}},
				"cluster_name":    {{"request.name", ""}, {"request.clusterName", ""}},
			},
			Calls: []string{"CreateCapability", "DeleteCapability", "UpdateCapability"},
		},
		{
			Type:     "aws_eks_capability",
			Identity: Fields{"cluster_name": {{"request.name", ""}}},
			GoesWith: []string{"DeleteCluster"},
			Seen:     []string{"DeleteCluster"},
		},
	},

	Unnamed: map[string][]Form{
		"TagResource":   eksTagged,
		"UntagResource": eksTagged,
	},

	NotMapped: map[string][]string{
		"no resource type manages a connected cluster":          {"DeregisterCluster", "RegisterCluster"},
		"no resource type manages an EKS Anywhere subscription": {"CreateEksAnywhereSubscription", "DeleteEksAnywhereSubscription", "UpdateEksAnywhereSubscription"},
	},
	Ignored: map[string][]string{
		"it writes to the cluster's Kubernetes API, which this provider does not manage": {"MutateViaKubernetesApi"},
		"it refreshes insights and configures nothing":                                   {"StartInsightsRefresh"},
	},
}

// eksTagged are the kinds of ARN that the tag calls take and no rule reads.
var eksTagged = slices.Concat(
	kinds("request.resourceArn", "a capability is tagged by its ARN, which no rule reads", "capability/"),
	kinds("request.resourceArn", "no resource type manages an EKS Anywhere subscription", "eks-anywhere-subscription/"),
)
