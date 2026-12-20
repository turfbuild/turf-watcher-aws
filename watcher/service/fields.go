package service

import (
	"encoding/json"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// values answers what the first place that has a value has there, in its format.
// there says whether any place had one, even in a format for something else.
func values(root map[string]any, from []From) (out []string, there bool) {
	for _, f := range from {
		raw, ok := at(root, f.Path)
		there = there || ok
		for _, s := range raw {
			if s = f.Format.read(s); s != "" {
				out = append(out, s)
			}
		}
		if len(out) > 0 {
			return out, true
		}
	}
	return nil, there
}

// given reports whether a call gives an attribute at any of its places, in any
// form, but for a place whose format may lack it.
func given(root map[string]any, from []From) bool {
	for _, f := range from {
		if _, ok := at(root, f.Path); ok && !lacking[f.Format] {
			return true
		}
	}
	return false
}

// lacking are the formats that may find nothing in a value that is right: a
// service named by its name, or by the older form of its ARN, has no cluster,
// and a function named without a qualifier has none.
var lacking = map[Format]bool{ECSServiceClusterOfARN: true, FunctionQualifier: true}

// at answers the scalars at a path, as text, and whether there is one.
func at(root map[string]any, path string) ([]string, bool) {
	var out []string
	for _, x := range nodes(root, path) {
		if s := scalar(x); s != "" {
			out = append(out, s)
		}
	}
	return out, len(out) > 0
}

// nodes answers the values at a path, whatever they are.
func nodes(root map[string]any, path string) []any {
	found := []any{root}
	for step := range strings.SplitSeq(path, ".") {
		name, each := strings.CutSuffix(step, "[]")
		var next []any
		for _, x := range found {
			object, _ := x.(map[string]any)
			v := member(object, name)
			if !each {
				next = append(next, v)
				continue
			}
			// A list of one that was XML is the element itself.
			if list, ok := v.([]any); ok {
				next = append(next, list...)
			} else {
				next = append(next, v)
			}
		}
		found = next
	}
	return found
}

// member is an object's member by name, in any letter case.
func member(object map[string]any, name string) any {
	if v, ok := object[name]; ok {
		return v
	}
	for k, v := range object {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	return nil
}

// scalar is the text of a string, number or boolean, and "" for anything else.
func scalar(x any) string {
	switch x := x.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		return strconv.FormatBool(x)
	}
	return ""
}

// Format names a spelling that AWS documents, and reads one attribute out of
// it. A value that is something else reads as "".
type Format string

const (
	// FunctionName is a Lambda function's name, from any form that the API
	// takes as FunctionName: the name, its ARN, or the ARN from the account on,
	// each with or without a qualifier.
	FunctionName Format = "FunctionName"
	// FunctionQualifier is the qualifier in the same forms: a version or an
	// alias.
	FunctionQualifier Format = "FunctionQualifier"
	// FunctionNameOfARN is the function in a Lambda resource's ARN, if it is
	// one's.
	FunctionNameOfARN Format = "FunctionNameOfARN"
	// EventSourceMappingOfARN, CapacityProviderOfARN and so on are the name or
	// ID in the ARN of that kind of object.
	EventSourceMappingOfARN  Format = "EventSourceMappingOfARN"
	CapacityProviderOfARN    Format = "CapacityProviderOfARN"
	LogGroupOfARN            Format = "LogGroupOfARN"
	LogDestinationOfARN      Format = "LogDestinationOfARN"
	DeliveryOfARN            Format = "DeliveryOfARN"
	DeliverySourceOfARN      Format = "DeliverySourceOfARN"
	DeliveryDestinationOfARN Format = "DeliveryDestinationOfARN"
	BucketOfARN              Format = "BucketOfARN"
	// LayerName, CapacityProvider and LogGroup are the name, from the name or
	// the ARN, where the API takes either.
	LayerName        Format = "LayerName"
	CapacityProvider Format = "CapacityProvider"
	LogGroup         Format = "LogGroup"
	// AnomalyDetectorARN is an ARN, if it is an anomaly detector's.
	AnomalyDetectorARN Format = "AnomalyDetectorARN"
	// RoleOfARN is the name at the end of an IAM role's ARN. A role's name is
	// unique in its account, whatever its path.
	RoleOfARN Format = "RoleOfARN"
	// ServiceSetting is the ID of a Systems Manager service setting, such as
	// /ssm/parameter-store/high-throughput-enabled, from the ID or the ARN.
	ServiceSetting Format = "ServiceSetting"
	// PatchBaseline is a patch baseline's ID, from the ID or the ARN, which is
	// how the baselines that AWS owns are given.
	PatchBaseline Format = "PatchBaseline"
	// CIDR is an address range in its canonical form, in which EC2 keeps it
	// whatever form the call had: 100.68.0.18/18 is 100.68.0.0/18.
	CIDR Format = "CIDR"
	// SecurityGroupOfARN and so on are the ID in the ARN of that kind of
	// object.
	SecurityGroupOfARN    Format = "SecurityGroupOfARN"
	RouteTableOfARN       Format = "RouteTableOfARN"
	NetworkACLOfARN       Format = "NetworkACLOfARN"
	NetworkInterfaceOfARN Format = "NetworkInterfaceOfARN"
	// KeyID is a KMS key's ID, from the ID or the ARN.
	KeyID Format = "KeyID"
	// RepositoryOfARN is the name in an ECR repository's ARN, which may have
	// slashes: arn:aws:ecr:us-west-2:111122223333:repository/team/app.
	RepositoryOfARN Format = "RepositoryOfARN"
	// EKSClusterOfARN is the cluster in the ARN of an EKS cluster, and
	// EKSParentOfARN in that of anything that a cluster has, such as
	// nodegroup/cluster/group/uuid. The others are the name or the ID of that
	// kind of object in its ARN.
	EKSClusterOfARN                Format = "EKSClusterOfARN"
	EKSParentOfARN                 Format = "EKSParentOfARN"
	EKSNodegroupOfARN              Format = "EKSNodegroupOfARN"
	EKSAddonOfARN                  Format = "EKSAddonOfARN"
	EKSFargateProfileOfARN         Format = "EKSFargateProfileOfARN"
	EKSIdentityProviderConfigOfARN Format = "EKSIdentityProviderConfigOfARN"
	EKSPodIdentityAssociationOfARN Format = "EKSPodIdentityAssociationOfARN"
	// EKSAccessEntryClusterOfARN is the cluster in an access entry's ARN,
	// access-entry/cluster/role/111122223333/name/uuid, which has no more of
	// the entry's identity.
	EKSAccessEntryClusterOfARN Format = "EKSAccessEntryClusterOfARN"
	// ECSCluster is an ECS cluster's name, from the name or the ARN.
	ECSCluster Format = "ECSCluster"
	// ECSService is a service's name, from the name or either form of its ARN:
	// service/cluster/name, or the older service/name. ECSServiceClusterOfARN
	// is the cluster in the newer form; the name and the older form have
	// none, so it may lack one in a value that is right.
	ECSService             Format = "ECSService"
	ECSServiceClusterOfARN Format = "ECSServiceClusterOfARN"
	// ECSDeploymentClusterOfARN and ECSDeploymentServiceOfARN are the cluster
	// and the service in a service deployment's ARN,
	// service-deployment/cluster/service/id.
	ECSDeploymentClusterOfARN Format = "ECSDeploymentClusterOfARN"
	ECSDeploymentServiceOfARN Format = "ECSDeploymentServiceOfARN"
	// TaskDefinitionFamily and TaskDefinitionRevision read family:revision, or
	// a task definition's ARN, which ends in it.
	TaskDefinitionFamily   Format = "TaskDefinitionFamily"
	TaskDefinitionRevision Format = "TaskDefinitionRevision"
	// DaemonTaskDefinition is family:revision, from itself or from a daemon
	// task definition's ARN.
	DaemonTaskDefinition Format = "DaemonTaskDefinition"
	// ECSCapacityProvider is a capacity provider's name, from the name or the
	// ARN.
	ECSCapacityProvider Format = "ECSCapacityProvider"
	// DynamoDBTable is a DynamoDB table's name, from the name or the ARN.
	// DynamoDBResource is what follows table/ in a table's or a stream's ARN:
	// the table's name, or name/stream/label.
	DynamoDBTable    Format = "DynamoDBTable"
	DynamoDBResource Format = "DynamoDBResource"
	// SubscriptionTopic is the ARN of the topic in an SNS subscription's ARN,
	// which is the topic's with an ID after it.
	SubscriptionTopic Format = "SubscriptionTopic"
	// AlarmOfARN, InsightRuleOfARN, MetricStreamOfARN and AlarmMuteRuleOfARN
	// are the name in a CloudWatch ARN of that kind.
	AlarmOfARN         Format = "AlarmOfARN"
	InsightRuleOfARN   Format = "InsightRuleOfARN"
	MetricStreamOfARN  Format = "MetricStreamOfARN"
	AlarmMuteRuleOfARN Format = "AlarmMuteRuleOfARN"
	// EventBus is an EventBridge bus's name, from the name or the ARN.
	// EventBusOfARN is the name in a bus's ARN alone.
	EventBus      Format = "EventBus"
	EventBusOfARN Format = "EventBusOfARN"
	// EventRuleOfARN is a rule's name in its ARN, rule/name on the default bus
	// and rule/bus/name on another.
	EventRuleOfARN Format = "EventRuleOfARN"
	// CertificateARN is an ARN, if it is an ACM certificate's.
	CertificateARN Format = "CertificateARN"
	// HostedZone is a Route 53 hosted zone's ID, with /hostedzone/ before it
	// or without, as the API takes it and gives it.
	HostedZone Format = "HostedZone"
	// RecordName is a Route 53 record's name as the provider keeps it: in
	// lower case, without the final dot, and with * for the \052 that Route 53
	// writes at the start of a wildcard.
	RecordName Format = "RecordName"
	// DistributionOfARN is the ID in a CloudFront distribution's ARN.
	DistributionOfARN Format = "DistributionOfARN"
	// RealtimeLogConfig is a CloudFront real-time log configuration's name,
	// from the name or the ARN.
	RealtimeLogConfig Format = "RealtimeLogConfig"
	// ScalingPolicy is an Auto Scaling policy's name, from the name or the
	// ARN, which ends in autoScalingGroupName/group:policyName/name.
	// ScalingPolicyGroupOfARN is the group in that ARN.
	ScalingPolicy           Format = "ScalingPolicy"
	ScalingPolicyGroupOfARN Format = "ScalingPolicyGroupOfARN"
	// RDSName is the name of an RDS object, which RDS keeps in lower case,
	// from the name or the ARN. RDSInstanceOfARN, RDSClusterOfARN and so on
	// are the name in an ARN of that kind: db:, cluster:, pg:, subgrp: and
	// tenant-database:.
	RDSName                Format = "RDSName"
	RDSInstanceOfARN       Format = "RDSInstanceOfARN"
	RDSClusterOfARN        Format = "RDSClusterOfARN"
	RDSParameterGroupOfARN Format = "RDSParameterGroupOfARN"
	RDSSubnetGroupOfARN    Format = "RDSSubnetGroupOfARN"
	RDSTenantDatabaseOfARN Format = "RDSTenantDatabaseOfARN"
	// RDSIntegrationARN is an ARN, if it is an RDS integration's.
	RDSIntegrationARN Format = "RDSIntegrationARN"
	// LoadBalancerARN, ListenerARN, ListenerRuleARN, TargetGroupARN and
	// TrustStoreARN are an ARN, if it is one of that kind of Elastic Load
	// Balancing's. A listener's ARN is its load balancer's with listener/ for
	// loadbalancer/ and an ID after it, and a rule's is its listener's with
	// listener-rule/ and an ID after it: LoadBalancerOfListenerARN,
	// ListenerOfRuleARN and LoadBalancerOfRuleARN read the one out of the
	// other.
	LoadBalancerARN           Format = "LoadBalancerARN"
	ListenerARN               Format = "ListenerARN"
	ListenerRuleARN           Format = "ListenerRuleARN"
	TargetGroupARN            Format = "TargetGroupARN"
	TrustStoreARN             Format = "TrustStoreARN"
	LoadBalancerOfListenerARN Format = "LoadBalancerOfListenerARN"
	ListenerOfRuleARN         Format = "ListenerOfRuleARN"
	LoadBalancerOfRuleARN     Format = "LoadBalancerOfRuleARN"
	// RestAPIOfARN and APIOfARN are the ID in the ARN of an API Gateway REST
	// API, arn:aws:apigateway:us-west-2::/restapis/id, and of an HTTP or
	// WebSocket API, /apis/id.
	RestAPIOfARN Format = "RestAPIOfARN"
	APIOfARN     Format = "APIOfARN"
	// DomainNameAccessAssociationARN is an ARN, if it is a domain name access
	// association's.
	DomainNameAccessAssociationARN Format = "DomainNameAccessAssociationARN"
	// DaemonARN is an ARN, if it is an ECS daemon's.
	DaemonARN Format = "DaemonARN"
	// QueueURL is the account and the name in an SQS queue's URL,
	// 111122223333/q, from any spelling of its endpoint that Queue reads. With
	// the region, which is the call's or the one in the identity's URL, they
	// name the queue.
	QueueURL Format = "QueueURL"
	// SecretName is a Secrets Manager secret's name, from the name, the ARN, or
	// the ARN without the six random characters that AWS adds to its end. A
	// partial ARN of a name that itself ends in a hyphen and six letters or
	// digits reads as a shorter name, which AWS's documentation warns of too.
	SecretName Format = "SecretName"
	// PathEscaped is a value that a call has in its URL's path, as CloudTrail
	// records some of them: percent-encoded, arn%3Aaws%3Aiam%3A%3A111122223333%3Arole%2Fr.
	// Only such a place takes it: a value in a call's body is as it is, and
	// may have a % of its own. A value that is not encoded reads as it is, and
	// one that is not a valid encoding as nothing.
	PathEscaped Format = "PathEscaped"
	// KinesisStreamOfARN is the name in a Kinesis stream's ARN, stream/name,
	// and KinesisStreamARN the ARN, if it is a stream's. KinesisConsumerARN is
	// an ARN, if it is a stream consumer's: stream/name/consumer/name:time.
	KinesisStreamOfARN Format = "KinesisStreamOfARN"
	KinesisStreamARN   Format = "KinesisStreamARN"
	KinesisConsumerARN Format = "KinesisConsumerARN"
	// FirehoseStreamOfARN is the name in a Firehose delivery stream's ARN,
	// deliverystream/name.
	FirehoseStreamOfARN Format = "FirehoseStreamOfARN"
	// SFNStateMachineARN and SFNActivityARN are an ARN, if it is a Step
	// Functions state machine's, stateMachine:name, or an activity's,
	// activity:name. SFNStateMachineOfVersionARN is the state machine's ARN in
	// a version's, stateMachine:name:number.
	SFNStateMachineARN          Format = "SFNStateMachineARN"
	SFNActivityARN              Format = "SFNActivityARN"
	SFNStateMachineOfVersionARN Format = "SFNStateMachineOfVersionARN"

	// CloudTrailTrail is a trail's name, from the name or the ARN, trail/name.
	// CloudTrailTrailOfARN is the name in the ARN alone.
	// CloudTrailEventDataStore is an event data store's ID, from the ID or the
	// ARN, eventdatastore/id, and CloudTrailEventDataStoreOfARN the ID in the
	// ARN alone.
	CloudTrailTrail               Format = "CloudTrailTrail"
	CloudTrailTrailOfARN          Format = "CloudTrailTrailOfARN"
	CloudTrailEventDataStore      Format = "CloudTrailEventDataStore"
	CloudTrailEventDataStoreOfARN Format = "CloudTrailEventDataStoreOfARN"
	// BatchJobQueue is a Batch job queue's name, from the name or the ARN,
	// job-queue/name, and BatchJobQueueOfARN the name in the ARN alone.
	// BatchJobDefinition is a job definition's name:revision, from itself or
	// from the ARN, job-definition/name:revision, and BatchJobDefinitionOfARN
	// the same from the ARN alone.
	BatchJobQueue           Format = "BatchJobQueue"
	BatchJobQueueOfARN      Format = "BatchJobQueueOfARN"
	BatchJobDefinition      Format = "BatchJobDefinition"
	BatchJobDefinitionOfARN Format = "BatchJobDefinitionOfARN"
	// CodePipelineOfARN is the name in a CodePipeline pipeline's ARN, which
	// is the whole of its resource: arn:aws:codepipeline:us-west-2:111122223333:name.
	// CodePipelineWebhookOfARN is the name in a webhook's, webhook:name.
	CodePipelineOfARN        Format = "CodePipelineOfARN"
	CodePipelineWebhookOfARN Format = "CodePipelineWebhookOfARN"
	// CodeBuildProject is a CodeBuild project's name, from the name or the
	// ARN, project/name, and CodeBuildProjectOfARN the name in the ARN alone.
	CodeBuildProject      Format = "CodeBuildProject"
	CodeBuildProjectOfARN Format = "CodeBuildProjectOfARN"
	// EFSFileSystem and EFSAccessPoint are an EFS file system's ID, fs-, and
	// an access point's, fsap-, from the ID or the ARN: file-system/fs-… and
	// access-point/fsap-….
	EFSFileSystem  Format = "EFSFileSystem"
	EFSAccessPoint Format = "EFSAccessPoint"
	// BackupPlanOfARN and BackupVaultOfARN are the ID in an AWS Backup plan's
	// ARN, backup-plan:id, and the name in a vault's, backup-vault:name.
	BackupPlanOfARN  Format = "BackupPlanOfARN"
	BackupVaultOfARN Format = "BackupVaultOfARN"
	// RAMPermissionARN is an ARN, if it is a RAM permission's, permission/name,
	// and RAMShareARN if it is a resource share's, resource-share/id.
	RAMPermissionARN Format = "RAMPermissionARN"
	RAMShareARN      Format = "RAMShareARN"
	// GlueName is a Glue database's or table's name, which Glue keeps in
	// lower case. GlueCatalogOfARN, GlueJobOfARN and GlueRegistryOfARN are the
	// name in a catalog's ARN, catalog/name, a job's, job/name, and a
	// registry's, registry/name. GlueSchemaRegistryOfARN and
	// GlueSchemaNameOfARN are the registry and the name in a schema's,
	// schema/registry/name.
	GlueName                Format = "GlueName"
	GlueCatalogOfARN        Format = "GlueCatalogOfARN"
	GlueJobOfARN            Format = "GlueJobOfARN"
	GlueRegistryOfARN       Format = "GlueRegistryOfARN"
	GlueSchemaRegistryOfARN Format = "GlueSchemaRegistryOfARN"
	GlueSchemaNameOfARN     Format = "GlueSchemaNameOfARN"
	// WAFv2IPSetIDOfARN, WAFv2IPSetNameOfARN and WAFv2IPSetScopeOfARN are the
	// ID, the name and the scope in a WAF IP set's ARN, regional/ipset/name/id,
	// or global/ipset/name/id for CloudFront: REGIONAL or CLOUDFRONT, as the
	// API spells the scope. WAFv2WebACLIDOfARN and so on are the same in a web
	// ACL's ARN, regional/webacl/name/id.
	WAFv2IPSetIDOfARN     Format = "WAFv2IPSetIDOfARN"
	WAFv2IPSetNameOfARN   Format = "WAFv2IPSetNameOfARN"
	WAFv2IPSetScopeOfARN  Format = "WAFv2IPSetScopeOfARN"
	WAFv2WebACLIDOfARN    Format = "WAFv2WebACLIDOfARN"
	WAFv2WebACLNameOfARN  Format = "WAFv2WebACLNameOfARN"
	WAFv2WebACLScopeOfARN Format = "WAFv2WebACLScopeOfARN"
	// KafkaClusterARN and KafkaReplicatorARN are an ARN, if it is an MSK
	// cluster's, cluster/name/uuid, or a replicator's, replicator/name/uuid.
	KafkaClusterARN    Format = "KafkaClusterARN"
	KafkaReplicatorARN Format = "KafkaReplicatorARN"
	// GlobalAcceleratorARN and GlobalAcceleratorAttachmentARN are an ARN, if
	// it is a Global Accelerator accelerator's, accelerator/id, or a
	// cross-account attachment's, attachment/id.
	GlobalAcceleratorARN           Format = "GlobalAcceleratorARN"
	GlobalAcceleratorAttachmentARN Format = "GlobalAcceleratorAttachmentARN"
	// AOSSCollectionOfARN and AOSSCollectionGroupOfARN are the ID in an
	// OpenSearch Serverless collection's ARN, collection/id, and in a
	// collection group's, collection-group/id. AOSSSecurityConfigType and
	// AOSSSecurityConfigName are the type and the name in a security
	// configuration's ID, type/account/name.
	AOSSCollectionOfARN      Format = "AOSSCollectionOfARN"
	AOSSCollectionGroupOfARN Format = "AOSSCollectionGroupOfARN"
	AOSSSecurityConfigType   Format = "AOSSSecurityConfigType"
	AOSSSecurityConfigName   Format = "AOSSSecurityConfigName"
	// OrganizationsAccount, OrganizationsUnit and OrganizationsPolicy are an
	// ID, if it is one of that kind in Organizations: an account's twelve
	// digits, ou-… and p-….
	OrganizationsAccount Format = "OrganizationsAccount"
	OrganizationsUnit    Format = "OrganizationsUnit"
	OrganizationsPolicy  Format = "OrganizationsPolicy"
	// SSOApplicationARN and SSOTrustedTokenIssuerARN are an ARN, if it is an
	// IAM Identity Center application's, application/instance/id, or a
	// trusted token issuer's, trustedTokenIssuer/instance/id.
	SSOApplicationARN        Format = "SSOApplicationARN"
	SSOTrustedTokenIssuerARN Format = "SSOTrustedTokenIssuerARN"
	// SecurityHubAggregatorV2ARN, SecurityHubAutomationRuleARN and
	// SecurityHubAutomationRuleV2ARN are an ARN, if it is a Security Hub
	// object of that kind: aggregatorv2/id, automation-rule/id,
	// automation-rulev2/id. SecurityHubConfigurationPolicy is a configuration
	// policy's ID, from the ID or the ARN, configuration-policy/id, and
	// SecurityHubConfigurationPolicyOfARN the ID in the ARN alone.
	// SecurityHubConnectorV2OfARN is the ID in a connector's, connectorv2/id.
	SecurityHubAggregatorV2ARN          Format = "SecurityHubAggregatorV2ARN"
	SecurityHubAutomationRuleARN        Format = "SecurityHubAutomationRuleARN"
	SecurityHubAutomationRuleV2ARN      Format = "SecurityHubAutomationRuleV2ARN"
	SecurityHubConfigurationPolicy      Format = "SecurityHubConfigurationPolicy"
	SecurityHubConfigurationPolicyOfARN Format = "SecurityHubConfigurationPolicyOfARN"
	SecurityHubConnectorV2OfARN         Format = "SecurityHubConnectorV2OfARN"
	// ARNRegion is the region in an ARN, arn:aws:rds:us-east-1:…, and nothing
	// for an ARN without one or a value that is not an ARN.
	ARNRegion Format = "ARNRegion"
)

var formats = map[Format]func(string) string{
	SecurityHubAggregatorV2ARN:     func(s string) string { return arnOfParts(s, "securityhub", "aggregatorv2/", 1, 0, "") },
	SecurityHubAutomationRuleARN:   func(s string) string { return arnOfParts(s, "securityhub", "automation-rule/", 1, 0, "") },
	SecurityHubAutomationRuleV2ARN: func(s string) string { return arnOfParts(s, "securityhub", "automation-rulev2/", 1, 0, "") },
	SecurityHubConfigurationPolicy: func(s string) string {
		return whole(nameOrARN(s, "securityhub", "configuration-policy/"))
	},
	SecurityHubConfigurationPolicyOfARN: func(s string) string { return whole(ofARN(s, "securityhub", "configuration-policy/")) },
	SecurityHubConnectorV2OfARN:         func(s string) string { return whole(ofARN(s, "securityhub", "connectorv2/")) },
	SSOApplicationARN:                   func(s string) string { return arnOfParts(s, "sso", "application/", 2, 0, "") },
	SSOTrustedTokenIssuerARN:            func(s string) string { return arnOfParts(s, "sso", "trustedTokenIssuer/", 2, 0, "") },
	OrganizationsAccount: func(s string) string {
		if len(s) == 12 && digits(s) {
			return s
		}
		return ""
	},
	OrganizationsUnit:        func(s string) string { return prefixed(s, "ou-") },
	OrganizationsPolicy:      func(s string) string { return prefixed(s, "p-") },
	AOSSCollectionOfARN:      func(s string) string { return whole(ofARN(s, "aoss", "collection/")) },
	AOSSCollectionGroupOfARN: func(s string) string { return whole(ofARN(s, "aoss", "collection-group/")) },
	AOSSSecurityConfigType: func(s string) string {
		if p := strings.Split(s, "/"); len(p) == 3 && !slices.Contains(p, "") {
			return p[0]
		}
		return ""
	},
	AOSSSecurityConfigName: func(s string) string {
		if p := strings.Split(s, "/"); len(p) == 3 && !slices.Contains(p, "") {
			return p[2]
		}
		return ""
	},
	GlobalAcceleratorARN:           func(s string) string { return arnOfParts(s, "globalaccelerator", "accelerator/", 1, 0, "") },
	GlobalAcceleratorAttachmentARN: func(s string) string { return arnOfParts(s, "globalaccelerator", "attachment/", 1, 0, "") },
	KafkaClusterARN:                func(s string) string { return arnOfParts(s, "kafka", "cluster/", 2, 0, "") },
	KafkaReplicatorARN:             func(s string) string { return arnOfParts(s, "kafka", "replicator/", 2, 0, "") },
	WAFv2IPSetIDOfARN:              func(s string) string { _, _, id := waf(s, "ipset"); return id },
	WAFv2IPSetNameOfARN:            func(s string) string { _, name, _ := waf(s, "ipset"); return name },
	WAFv2IPSetScopeOfARN:           func(s string) string { scope, _, _ := waf(s, "ipset"); return scope },
	WAFv2WebACLIDOfARN:             func(s string) string { _, _, id := waf(s, "webacl"); return id },
	WAFv2WebACLNameOfARN:           func(s string) string { _, name, _ := waf(s, "webacl"); return name },
	WAFv2WebACLScopeOfARN:          func(s string) string { scope, _, _ := waf(s, "webacl"); return scope },
	GlueName:                       strings.ToLower,
	GlueCatalogOfARN:               func(s string) string { return whole(ofARN(s, "glue", "catalog/")) },
	GlueJobOfARN:                   func(s string) string { return whole(ofARN(s, "glue", "job/")) },
	GlueRegistryOfARN:              func(s string) string { return whole(ofARN(s, "glue", "registry/")) },
	GlueSchemaRegistryOfARN: func(s string) string {
		if p := strings.Split(ofARN(s, "glue", "schema/"), "/"); len(p) == 2 && p[1] != "" {
			return p[0]
		}
		return ""
	},
	GlueSchemaNameOfARN: func(s string) string {
		if p := strings.Split(ofARN(s, "glue", "schema/"), "/"); len(p) == 2 && p[0] != "" {
			return p[1]
		}
		return ""
	},
	RAMPermissionARN: func(s string) string {
		if whole(ofARN(s, "ram", "permission/")) == "" {
			return ""
		}
		return s
	},
	RAMShareARN: func(s string) string {
		if whole(ofARN(s, "ram", "resource-share/")) == "" {
			return ""
		}
		return s
	},
	BackupPlanOfARN:  func(s string) string { return single(ofARN(s, "backup", "backup-plan:")) },
	BackupVaultOfARN: func(s string) string { return single(ofARN(s, "backup", "backup-vault:")) },
	EFSFileSystem: func(s string) string {
		return prefixed(whole(nameOrARN(s, "elasticfilesystem", "file-system/")), "fs-")
	},
	EFSAccessPoint: func(s string) string {
		return prefixed(whole(nameOrARN(s, "elasticfilesystem", "access-point/")), "fsap-")
	},
	CodeBuildProject:      func(s string) string { return whole(nameOrARN(s, "codebuild", "project/")) },
	CodeBuildProjectOfARN: func(s string) string { return whole(ofARN(s, "codebuild", "project/")) },
	CodePipelineOfARN: func(s string) string {
		if name := ofARN(s, "codepipeline", ""); !strings.ContainsAny(name, ":/") {
			return name
		}
		return ""
	},
	CodePipelineWebhookOfARN: func(s string) string {
		if name := ofARN(s, "codepipeline", "webhook:"); !strings.ContainsAny(name, ":/") {
			return name
		}
		return ""
	},
	BatchJobQueue:      func(s string) string { return whole(nameOrARN(s, "batch", "job-queue/")) },
	BatchJobQueueOfARN: func(s string) string { return whole(ofARN(s, "batch", "job-queue/")) },
	BatchJobDefinition: func(s string) string {
		return revisioned(whole(nameOrARN(s, "batch", "job-definition/")))
	},
	BatchJobDefinitionOfARN:       func(s string) string { return revisioned(whole(ofARN(s, "batch", "job-definition/"))) },
	CloudTrailTrail:               func(s string) string { return whole(nameOrARN(s, "cloudtrail", "trail/")) },
	CloudTrailTrailOfARN:          func(s string) string { return whole(ofARN(s, "cloudtrail", "trail/")) },
	CloudTrailEventDataStore:      func(s string) string { return whole(nameOrARN(s, "cloudtrail", "eventdatastore/")) },
	CloudTrailEventDataStoreOfARN: func(s string) string { return whole(ofARN(s, "cloudtrail", "eventdatastore/")) },
	SFNStateMachineARN: func(s string) string {
		if p := strings.Split(ofARN(s, "states", "stateMachine:"), ":"); len(p) == 1 && p[0] != "" {
			return s
		}
		return ""
	},
	SFNActivityARN: func(s string) string {
		if p := strings.Split(ofARN(s, "states", "activity:"), ":"); len(p) == 1 && p[0] != "" {
			return s
		}
		return ""
	},
	SFNStateMachineOfVersionARN: func(s string) string {
		if p := strings.Split(ofARN(s, "states", "stateMachine:"), ":"); len(p) == 2 && p[0] != "" && digits(p[1]) {
			return s[:strings.LastIndexByte(s, ':')]
		}
		return ""
	},
	KinesisStreamOfARN:  func(s string) string { return whole(ofARN(s, "kinesis", "stream/")) },
	KinesisStreamARN:    func(s string) string { return arnOfParts(s, "kinesis", "stream/", 1, 0, "") },
	FirehoseStreamOfARN: func(s string) string { return whole(ofARN(s, "firehose", "deliverystream/")) },
	KinesisConsumerARN:  func(s string) string { return arnOfParts(s, "kinesis", "stream/", 3, 1, "consumer") },
	ARNRegion: func(s string) string {
		if p := strings.SplitN(s, ":", 6); len(p) == 6 && p[0] == "arn" {
			return p[3]
		}
		return ""
	},
	PathEscaped: func(s string) string {
		if u, err := url.PathUnescape(s); err == nil {
			return u
		}
		return ""
	},

	FunctionName:      func(s string) string { name, _ := function(s); return name },
	FunctionQualifier: func(s string) string { _, qualifier := function(s); return qualifier },
	FunctionNameOfARN: func(s string) string { return upTo(ofARN(s, "lambda", "function:"), ":") },

	EventSourceMappingOfARN:  func(s string) string { return ofARN(s, "lambda", "event-source-mapping:") },
	CapacityProviderOfARN:    func(s string) string { return ofARN(s, "lambda", "capacity-provider:") },
	LogGroupOfARN:            func(s string) string { return upTo(ofARN(s, "logs", "log-group:"), ":") },
	LogDestinationOfARN:      func(s string) string { return ofARN(s, "logs", "destination:") },
	DeliveryOfARN:            func(s string) string { return ofARN(s, "logs", "delivery:") },
	DeliverySourceOfARN:      func(s string) string { return ofARN(s, "logs", "delivery-source:") },
	DeliveryDestinationOfARN: func(s string) string { return ofARN(s, "logs", "delivery-destination:") },
	// arn:aws:s3:::bucket. S3's other ARNs name a region and an account.
	BucketOfARN: func(s string) string {
		if p := strings.Split(s, ":"); len(p) == 6 && p[3] == "" && p[4] == "" {
			return upTo(ofARN(s, "s3", ""), "/")
		}
		return ""
	},

	LayerName:        func(s string) string { return upTo(nameOrARN(s, "lambda", "layer:"), ":") },
	CapacityProvider: func(s string) string { return nameOrARN(s, "lambda", "capacity-provider:") },
	LogGroup:         func(s string) string { return upTo(nameOrARN(s, "logs", "log-group:"), ":") },
	PatchBaseline:    func(s string) string { return nameOrARN(s, "ssm", "patchbaseline/") },

	SecurityGroupOfARN:    func(s string) string { return ofARN(s, "ec2", "security-group/") },
	RouteTableOfARN:       func(s string) string { return ofARN(s, "ec2", "route-table/") },
	NetworkACLOfARN:       func(s string) string { return ofARN(s, "ec2", "network-acl/") },
	NetworkInterfaceOfARN: func(s string) string { return ofARN(s, "ec2", "network-interface/") },
	KeyID:                 func(s string) string { return nameOrARN(s, "kms", "key/") },
	QueueURL: func(s string) string {
		_, account, name, ok := Queue(s)
		if !ok {
			return ""
		}
		return account + "/" + name
	},
	SecretName: func(s string) string {
		if !isARN(s) {
			return s
		}
		name := ofARN(s, "secretsmanager", "secret:")
		if i := strings.LastIndexByte(name, '-'); i > 0 && len(name)-i == 7 && alphanumeric(name[i+1:]) {
			return name[:i]
		}
		return name
	},
	RepositoryOfARN:            func(s string) string { return ofARN(s, "ecr", "repository/") },
	EKSClusterOfARN:            func(s string) string { return ofEKS(s, "cluster", 1, 0) },
	EKSAccessEntryClusterOfARN: func(s string) string { return ofEKS(s, "access-entry", 0, 0) },
	EKSParentOfARN: func(s string) string {
		for _, kind := range []string{"nodegroup", "addon", "fargateprofile", "identityproviderconfig", "podidentityassociation"} {
			if cluster := ofEKS(s, kind, 0, 0); cluster != "" {
				return cluster
			}
		}
		return ""
	},
	EKSNodegroupOfARN:      func(s string) string { return ofEKS(s, "nodegroup", 3, 1) },
	EKSAddonOfARN:          func(s string) string { return ofEKS(s, "addon", 3, 1) },
	EKSFargateProfileOfARN: func(s string) string { return ofEKS(s, "fargateprofile", 3, 1) },
	// identityproviderconfig/cluster/oidc/name/uuid
	EKSIdentityProviderConfigOfARN: func(s string) string { return ofEKS(s, "identityproviderconfig", 4, 2) },
	EKSPodIdentityAssociationOfARN: func(s string) string { return ofEKS(s, "podidentityassociation", 2, 1) },
	ECSCluster:                     func(s string) string { return nameOrARN(s, "ecs", "cluster/") },
	ECSService: func(s string) string {
		if !isARN(s) {
			return s
		}
		p := strings.Split(ofARN(s, "ecs", "service/"), "/")
		return p[len(p)-1]
	},
	ECSServiceClusterOfARN:    func(s string) string { return ofECS(s, "service", 2, 0) },
	ECSDeploymentClusterOfARN: func(s string) string { return ofECS(s, "service-deployment", 3, 0) },
	ECSDeploymentServiceOfARN: func(s string) string { return ofECS(s, "service-deployment", 3, 1) },
	TaskDefinitionFamily: func(s string) string {
		family, revision, _ := strings.Cut(nameOrARN(s, "ecs", "task-definition/"), ":")
		if !digits(revision) {
			return ""
		}
		return family
	},
	TaskDefinitionRevision: func(s string) string {
		_, revision, _ := strings.Cut(nameOrARN(s, "ecs", "task-definition/"), ":")
		if !digits(revision) {
			return ""
		}
		return revision
	},
	DaemonTaskDefinition: func(s string) string { return nameOrARN(s, "ecs", "daemon-task-definition/") },
	DynamoDBTable: func(s string) string {
		if name := nameOrARN(s, "dynamodb", "table/"); !strings.Contains(name, "/") {
			return name
		}
		return ""
	},
	DynamoDBResource: func(s string) string { return nameOrARN(s, "dynamodb", "table/") },
	SubscriptionTopic: func(s string) string {
		if p := strings.Split(s, ":"); len(p) == 7 && p[0] == "arn" && p[2] == "sns" && p[6] != "" {
			return strings.Join(p[:6], ":")
		}
		return ""
	},
	AlarmOfARN:         func(s string) string { return ofARN(s, "cloudwatch", "alarm:") },
	InsightRuleOfARN:   func(s string) string { return ofARN(s, "cloudwatch", "insight-rule/") },
	MetricStreamOfARN:  func(s string) string { return ofARN(s, "cloudwatch", "metric-stream/") },
	AlarmMuteRuleOfARN: func(s string) string { return ofARN(s, "cloudwatch", "alarm-mute-rule:") },
	EventBus:           func(s string) string { return nameOrARN(s, "events", "event-bus/") },
	EventBusOfARN:      func(s string) string { return ofARN(s, "events", "event-bus/") },
	EventRuleOfARN: func(s string) string {
		rule := ofARN(s, "events", "rule/")
		return rule[strings.LastIndexByte(rule, '/')+1:]
	},
	CertificateARN: func(s string) string {
		if ofARN(s, "acm", "certificate/") == "" {
			return ""
		}
		return s
	},
	HostedZone: func(s string) string { return strings.TrimPrefix(s, "/hostedzone/") },
	RecordName: func(s string) string {
		if s == "." {
			return s
		}
		s = strings.ToLower(strings.TrimSuffix(s, "."))
		if after, ok := strings.CutPrefix(s, `\052.`); ok {
			s = "*." + after
		}
		return s
	},
	DistributionOfARN: func(s string) string { return ofARN(s, "cloudfront", "distribution/") },
	RealtimeLogConfig: func(s string) string { return nameOrARN(s, "cloudfront", "realtime-log-config/") },
	ScalingPolicy: func(s string) string {
		if !isARN(s) {
			return s
		}
		_, name, _ := strings.Cut(ofARN(s, "autoscaling", "scalingPolicy:"), ":policyName/")
		return name
	},
	ScalingPolicyGroupOfARN: func(s string) string {
		rest := ofARN(s, "autoscaling", "scalingPolicy:")
		_, rest, _ = strings.Cut(rest, ":autoScalingGroupName/")
		group, _, _ := strings.Cut(rest, ":policyName/")
		return group
	},
	RDSName: func(s string) string {
		if isARN(s) {
			p := strings.SplitN(s, ":", 7)
			if len(p) != 7 || p[2] != "rds" {
				return ""
			}
			s = p[6]
		}
		return strings.ToLower(s)
	},
	RDSInstanceOfARN:       func(s string) string { return strings.ToLower(ofARN(s, "rds", "db:")) },
	RDSClusterOfARN:        func(s string) string { return strings.ToLower(ofARN(s, "rds", "cluster:")) },
	RDSParameterGroupOfARN: func(s string) string { return strings.ToLower(ofARN(s, "rds", "pg:")) },
	RDSSubnetGroupOfARN:    func(s string) string { return strings.ToLower(ofARN(s, "rds", "subgrp:")) },
	RDSTenantDatabaseOfARN: func(s string) string { return ofARN(s, "rds", "tenant-database:") },
	RDSIntegrationARN: func(s string) string {
		if ofARN(s, "rds", "integration:") == "" {
			return ""
		}
		return s
	},
	LoadBalancerARN:           func(s string) string { return elb(s, "loadbalancer", 3, "", 0) },
	ListenerARN:               func(s string) string { return elb(s, "listener", 4, "", 0) },
	ListenerRuleARN:           func(s string) string { return elb(s, "listener-rule", 5, "", 0) },
	TargetGroupARN:            func(s string) string { return elb(s, "targetgroup", 2, "", 0) },
	TrustStoreARN:             func(s string) string { return elb(s, "truststore", 2, "", 0) },
	LoadBalancerOfListenerARN: func(s string) string { return elb(s, "listener", 4, "loadbalancer", 1) },
	ListenerOfRuleARN:         func(s string) string { return elb(s, "listener-rule", 5, "listener", 1) },
	LoadBalancerOfRuleARN:     func(s string) string { return elb(s, "listener-rule", 5, "loadbalancer", 2) },
	RestAPIOfARN:              func(s string) string { return whole(ofARN(s, "apigateway", "/restapis/")) },
	APIOfARN:                  func(s string) string { return whole(ofARN(s, "apigateway", "/apis/")) },
	DomainNameAccessAssociationARN: func(s string) string {
		if ofARN(s, "apigateway", "/domainnameaccessassociations/") == "" {
			return ""
		}
		return s
	},
	DaemonARN: func(s string) string {
		if ofECS(s, "daemon", 2, 0) == "" {
			return ""
		}
		return s
	},
	ECSCapacityProvider: func(s string) string {
		p := strings.Split(nameOrARN(s, "ecs", "capacity-provider/"), "/")
		return p[len(p)-1]
	},
	CIDR: func(s string) string {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return ""
		}
		return p.Masked().String()
	},

	AnomalyDetectorARN: func(s string) string {
		if ofARN(s, "logs", "anomaly-detector:") == "" {
			return ""
		}
		return s
	},
	RoleOfARN: func(s string) string {
		path := ofARN(s, "iam", "role/")
		return path[strings.LastIndexByte(path, '/')+1:]
	},
	ServiceSetting: func(s string) string {
		if id := ofARN(s, "ssm", "servicesetting/"); id != "" {
			return "/" + id
		}
		if isARN(s) {
			return ""
		}
		return s
	},
}

func (f Format) read(s string) string {
	if f == "" {
		return s
	}
	if read := formats[f]; read != nil {
		return read(s)
	}
	return "" // a draft's TODO, which a test rejects
}

// function splits my-function:v1,
// arn:aws:lambda:us-west-2:111122223333:function:my-function:v1 and
// 111122223333:function:my-function:v1.
func function(s string) (name, qualifier string) {
	if isARN(s) {
		s = ofARN(s, "lambda", "function:")
	} else if account, rest, ok := strings.Cut(s, ":function:"); ok && len(account) == 12 && digits(account) {
		s = rest
	}
	name, qualifier, _ = strings.Cut(s, ":")
	return name, qualifier
}

// ofEKS is the part at index i of what follows kind/ in an EKS ARN, which must
// have exactly n parts there, or any number when n is 0.
func ofEKS(s, kind string, n, i int) string {
	p := strings.Split(ofARN(s, "eks", kind+"/"), "/")
	if n > 0 && len(p) != n || i >= len(p) {
		return ""
	}
	return p[i]
}

// ofECS is the part at index i of what follows kind/ in an ECS ARN, which must
// have exactly n parts there.
func ofECS(s, kind string, n, i int) string {
	p := strings.Split(ofARN(s, "ecs", kind+"/"), "/")
	if len(p) != n {
		return ""
	}
	return p[i]
}

// elb reads an Elastic Load Balancing ARN of a kind, whose resource has n
// parts after kind/. It answers the ARN itself, or with as the kind and the
// last drop parts left out: the ARN of what has the object.
func elb(s, kind string, n int, as string, drop int) string {
	p := strings.Split(ofARN(s, "elasticloadbalancing", kind+"/"), "/")
	if len(p) != n || slices.Contains(p, "") {
		return ""
	}
	if as == "" {
		return s
	}
	return s[:strings.LastIndex(s, ":"+kind+"/")] + ":" + as + "/" + strings.Join(p[:n-drop], "/")
}

// whole is an ID that is the whole of what follows its prefix in an ARN, and
// not a part of something that it has: /restapis/id and not
// /restapis/id/stages/prod.
func whole(id string) string {
	if strings.Contains(id, "/") {
		return ""
	}
	return id
}

// waf reads a WAF ARN of a kind, regional/kind/name/id or global/kind/name/id,
// into its scope as the API spells it, its name and its ID.
func waf(s, kind string) (scope, name, id string) {
	p := strings.Split(ofARN(s, "wafv2", ""), "/")
	if len(p) != 4 || p[1] != kind || slices.Contains(p, "") {
		return "", "", ""
	}
	switch p[0] {
	case "regional":
		return "REGIONAL", p[2], p[3]
	case "global":
		return "CLOUDFRONT", p[2], p[3]
	}
	return "", "", ""
}

// single is a name or an ID that is the whole of what follows its prefix in an
// ARN whose resource is kind:name, with no : or / of its own.
func single(id string) string {
	if strings.ContainsAny(id, ":/") {
		return ""
	}
	return id
}

// prefixed is an ID, if it has this prefix and something after it. Else "".
func prefixed(id, prefix string) string {
	if len(id) <= len(prefix) || !strings.HasPrefix(id, prefix) {
		return ""
	}
	return id
}

// revisioned is name:revision, if it is that: a name, and a revision that is a
// number. Else "".
func revisioned(s string) string {
	name, revision, _ := strings.Cut(s, ":")
	if name == "" || !digits(revision) {
		return ""
	}
	return s
}

// arnOfParts answers an ARN if what follows prefix in its resource has n parts
// separated by /, none empty, and the part at index i is kind: stream/s/consumer/c
// has three after stream/, and consumer at 1. Else "".
func arnOfParts(s, service, prefix string, n, i int, kind string) string {
	p := strings.Split(ofARN(s, service, prefix), "/")
	if len(p) != n || slices.Contains(p, "") || kind != "" && p[i] != kind {
		return ""
	}
	return s
}

func alphanumeric(s string) bool {
	return strings.Trim(s, "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
}

func isARN(s string) bool { return strings.HasPrefix(s, "arn:") }

// ofARN is what follows a prefix in the resource part of a service's ARN,
// arn:partition:service:region:account:resource, or "" for any other ARN.
func ofARN(s, service, prefix string) string {
	p := strings.SplitN(s, ":", 6)
	if len(p) < 6 || p[0] != "arn" || p[2] != service {
		return ""
	}
	name, ok := strings.CutPrefix(p[5], prefix)
	if !ok {
		return ""
	}
	return name
}

func nameOrARN(s, service, prefix string) string {
	if isARN(s) {
		return ofARN(s, service, prefix)
	}
	return s
}

func upTo(s, separator string) string {
	s, _, _ = strings.Cut(s, separator)
	return s
}

// Queue reads an SQS queue's URL, https://sqs.us-west-2.amazonaws.com/111122223333/q,
// with the host of any of SQS's endpoints: sqs-fips for FIPS, the dual-stack
// sqs.us-west-2.api.aws, a VPC endpoint's
// vpce-0123-abcd.sqs.us-west-2.vpce.amazonaws.com, those of the other
// partitions, and the older us-west-2.queue.amazonaws.com and
// queue.amazonaws.com, which is in us-east-1. A slash may end it. Its region
// and account are where the queue is, which an identity of a queue names in no
// other way.
func Queue(url string) (region, account, name string, ok bool) {
	rest, found := strings.CutPrefix(url, "https://")
	if !found {
		if rest, found = strings.CutPrefix(url, "http://"); !found {
			return "", "", "", false
		}
	}
	p := strings.Split(strings.TrimSuffix(rest, "/"), "/")
	if len(p) != 3 || len(p[1]) != 12 || !digits(p[1]) || p[2] == "" {
		return "", "", "", false
	}
	var labels []string
	for _, domain := range sqsDomains {
		if host, ok := strings.CutSuffix(p[0], "."+domain); ok {
			labels = strings.Split(host, ".")
			break
		}
	}
	if slices.Equal(labels, []string{"queue"}) {
		return "us-east-1", p[1], p[2], true
	}
	// The region follows sqs or sqs-fips, or comes before queue.
	for i, label := range labels {
		switch {
		case (label == "sqs" || label == "sqs-fips") && i+1 < len(labels):
			region = labels[i+1]
		case label == "queue" && i > 0:
			region = labels[i-1]
		}
		if region != "" {
			break
		}
	}
	if !isRegion(region) {
		return "", "", "", false
	}
	return region, p[1], p[2], true
}

// sqsDomains are the domains of SQS's endpoints, as the AWS SDK's tables of
// partitions have them, dual-stack ones among them.
var sqsDomains = []string{
	"amazonaws.com", "amazonaws.com.cn", "api.aws", "api.amazonwebservices.com.cn",
	"c2s.ic.gov", "sc2s.sgov.gov", "cloud.adc-e.uk", "csp.hci.ic.gov", "amazonaws.eu",
}

// isRegion reports whether a label has the shape of a region's name:
// us-west-2, us-gov-west-1, eu-isoe-west-1.
func isRegion(s string) bool {
	p := strings.Split(s, "-")
	if len(p) < 3 || !digits(p[len(p)-1]) {
		return false
	}
	for _, part := range p[:len(p)-1] {
		if part == "" || strings.Trim(part, "abcdefghijklmnopqrstuvwxyz") != "" {
			return false
		}
	}
	return true
}
