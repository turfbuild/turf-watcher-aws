# Calibration

The drafter was run on the seven services whose rules were written by hand, and its drafts were
compared with those rules (`go run . -calibrate`). Inputs: terraform-provider-aws v6.75.0,
aws/api-models-aws at its head on 2026-12-18, and the service reference copies in
`watcher/service/testdata/reference`.

```sh
go run . -provider $PROVIDER -models $MODELS -packages lambda,iam,ssm,s3,logs,ec2,kms -out /tmp/drafts -calibrate
```

## Numbers

A "call by type" is a pair of a resource type and a call in a rule's `Calls`. "Fields agree"
counts the pairs that both have, where some draft rule reads every attribute at a path that the
hand rule reads, whatever the format. A format is "flagged" when the draft sets `Format: "TODO"`
where the hand rule has a format. "Flagged needlessly" is the same mark where the hand rule has no
format.

| Service | Types hand / draft / both | Calls by type hand / draft / both | Fields agree | Formats hand / flagged / needlessly | No-identity lists agree | TODOs |
|---|---|---|---|---|---|---|
| ec2 | 40 / 40 / 40 | 238 / 169 / 166 | 160 of 166 | 11 / 0 / 0 | 53 of 58 | 243 |
| iam | 16 / 15 / 15 | 76 / 62 / 62 | 61 of 62 | 0 / 0 / 0 | 32 of 40 | 44 |
| kms | 2 / 2 / 2 | 15 / 13 / 13 | 13 of 13 | 9 / 9 / 0 | 7 of 12 | 22 |
| lambda | 8 / 8 / 8 | 33 / 30 / 30 | 27 of 30 | 27 / 22 / 0 | 14 of 15 | 62 |
| logs | 19 / 19 / 19 | 56 / 54 / 53 | 49 of 53 | 20 / 14 / 0 | n/a | 40 |
| s3 | 13 / 16 / 13 | 49 / 51 / 34 | 0 of 34 (34 with bucketName) | 0 / 0 / 0 | 9 of 18 | 73 |
| ssm | 9 / 9 / 9 | 38 / 34 / 34 | 33 of 34 | 7 / 0 / 0 | 4 of 6 | 49 |
| **all** | **107 / 109 / 106** | **505 / 413 / 392** | **343 of 392** | **74 / 45 / 0** | **119 of 149** | **533** |

- Types: 106 of 107. The one missed, `aws_iam_policy_attachment`, loops over lists of roles,
  users and groups in helpers. The three extra are S3 types that the hand rules put in `Without`:
  objects are data events, and the directory bucket is S3 Express.
- Fields: 343 of 392 (88%). Every one of S3's 34 disagreements is the known `bucketName` trap. The
  draft warns about it and does not guess. With it fixed, 377 of 392 agree (96%). The other 15 are
  hand special cases:
  - `Identities` transforms: Lambda's resource policy, the Logs transformer, IAM's service-linked
    role and SSM's service setting.
  - EC2 routes, which take their CIDR from one of three fields in a switch.
  - The several `Absent` rules of `aws_ami_launch_permission` and `aws_network_acl_rule`.
- Formats: 45 of the 74 are flagged and none needlessly. The 29 not flagged come in three kinds:
  - `*OfARN` formats on calls whose model documentation does not say "name or ARN".
  - EC2's `CIDR`.
  - SSM's `ServiceSetting` and `PatchBaseline`.

  The flag comes from the API reference's own wording (`name or ARN`, `ID or ARN`). When it is set,
  the reviewer picks an existing format or writes one.
- Calls: the draft has 392 of the 505 pairs that the hand rules have. The 113 it misses:
  - **Judgement, about 60.** A call that the provider makes for one type, mapped to another. Examples:
    the security group rule calls on `aws_default_security_group`, instance calls made through
    other resources, and `AddPermission` on the resource policy. `GoesWith` (49 pairs) is not
    drafted at all.
  - **Events that are not operations, about 20.** EC2's `CreateVpcResourceCreation` and
    `DeleteVpcResourceDeletion`, `kms:DeleteKey` from `resources[]`, and S3's recorded names such
    as `PutBucketLifecycle` for `PutBucketLifecycleConfiguration`. The last also account for most
    of the 21 extra pairs.
  - **Calls that the provider does not make, about 20.** `CancelKeyDeletion`, `CreateKeyPair`, the
    older `TagLogGroup`, `DeleteParameters`, `CreateAssociationBatch`, `RunScheduledInstances`.
    The hand rules took them from AWS's list.
  - **Not explained yet, about 10:** `s3:CreateBucket`, `lambda:DeleteLayerVersion` and a few EC2 calls.
- Wrong pairs: the draft has three that are plainly wrong. They are side effects inside a Create or
  Update that follows a helper: `CreateSnapshot` on `aws_ebs_volume`, `ModifyVpcEndpoint` on
  `aws_subnet`, and `StopInstances` on `aws_volume_attachment`.
- No-identity lists: 119 of the 149 calls that the hand rules list as written by a type with no
  identity are listed so by the draft. All the other unmapped writes go under a TODO reason.

## The long tail

As a check of the drafter only (nothing committed), it was run on the 106 provider packages
other than the 16 most common services (EKS, ECS, ECR, RDS, load balancers, DynamoDB, SQS, SNS,
Secrets Manager, EventBridge, CloudWatch, Route 53, CloudFront, ACM, API Gateway, Auto Scaling). They
hold 378 types with an identity.

- 104 drafts: some packages share a service. Each compiles, and when added to `All` each one's
  synthetic test passes.
- 356 types (94%) get at least one rule with no TODO. 11 get only rules with a TODO, and 11 get
  none (a `Without` TODO). Of the 752 rules, 90 carry a TODO: 74 a format and 17 a path.
- 84 of the services have no copy of the service reference yet, so their write lists come from
  operation names. The first step for each service is `hack/service-reference.sh <event source>`. A
  service whose event source differs from its IAM prefix (`monitoring`/`cloudwatch`) needs the
  script's `prefix` taught the difference.
- Ten models name no event source or carry a placeholder (`CLOUDTRAILPLACEHOLDERREPLACEDBYCDK`
  and others). The drafter then uses the signing name and says so.

## How far to trust it

- **Which types and which of their own calls:** high. 106 of 107 types, and nearly every call the
  provider itself makes for a type. What it misses there is judgement that the hand rules added,
  not calls it failed to find.
- **Where the fields are:** high for the request and for a create's response (88% as drafted, 96%
  once the S3 trap is fixed). Every disagreement left is a known kind of special case. Review EC2's
  two list spellings and S3's bucket name by rule.
- **Formats:** medium. When the API reference says "name or ARN", the drafter flags it and is never
  wrong to (45 flagged, 0 needless). It misses the ARN formats of tag calls whose documentation is
  terse. A reviewer should still check every plain path that takes an identifier.
- **Lists:** low. The drafter separates "has no identity" calls well. It cannot tell an `Ignored`
  call (Decrypt, Invoke) from a write that no rule covers. Those all arrive under one TODO reason,
  and sorting them is most of the review work.
- **Not drafted, always by hand:** `GoesWith`, `When`/`Unless`/`Absent`, `Identities`, `Recorded`,
  `Internal`, `DatedNames`, `Unnamed`, and calls of one type mapped to another. For the long tail
  these are rare. For the common services they are where the review time goes.

## Fixed while drafting batch A

- A package whose name is not its API's (`elb` for Elastic Load Balancing) took the first API it
  imports as its own, which was EC2. It now takes the one with the most of its calls, and a call
  that two of its APIs have goes to that one (`ModifyCapacityReservation`).
- Two APIs with one event source (both kinds of load balancer) shared one draft and the first
  one's model. Each now has its own draft, named after its model, to be merged by hand.
- `Global` counted an identity without an account, such as SQS's `url`, as global. Such an
  identity is an ARN or a URL that says where it is, and is no longer counted either way.
- A part of a composite ID that the provider parses into a variable
  (`clusterName, nodeGroupName, err := nodeGroupParseResourceID(d.Id())`) was not traced, so
  most deletes and updates of EKS's two-part types had no fields. A field that the provider sets
  from such a variable is now read for the attribute of the same name (`NodegroupName` for
  `node_group_name`). EKS's TODOs went from 10 to 4. On the seven hand services the fields of
  350 of 397 calls by type agree (was 343 of 392), and none got worse.

The other three left the calibration numbers as they were.

## What the review of batch A changed

The sixteen services of batch A were drafted with the fixes above and reviewed by hand. They hold
98 types with an identity; the drafts had a rule for 88 of them, 77 with no TODO.

- **Types the drafts missed:** the `aws_lb` names of the five load balancer types that share their
  code with the `aws_alb` ones, the three SQS policies and SNS's topic policy (written by
  `SetQueueAttributes` and `SetTopicAttributes`, which the provider calls for another type), and
  ACM's certificate validation, which makes no call. The target group attachments were drafted with
  TODOs (their port is read back), and DynamoDB's table item has a reason and no rule: its writes
  are data events.
- **Formats:** nearly every tag call needed an ARN format that the draft did not flag, and so did
  RDS's lower-case names, Route 53's `/hostedzone/` prefix and record names, Secrets Manager's ARN
  suffix and SQS's URL spellings. Where an identity's spelling differs from a call's, the review
  added `Identities`.
- **Not drafted, as expected:** `GoesWith` (about 40 rules), `Defaults` (ECS's cluster,
  EventBridge's bus), `When` (Route 53's tag calls), `Unnamed` (calls of one name in two APIs).
- **Wrong pairs:** `UpdateIntegration` on `aws_api_gateway_method`, `cacheNamespace` read as a
  resource ID, and `UpdateContinuousDeploymentPolicy` on `aws_cloudfront_distribution`, all from
  helpers that the provider calls in passing.
- **Lists:** as on the hand services, every leftover write had to be sorted by hand.
- **Event sources:** the model gives API Gateway's second API `apigatewayv2.amazonaws.com`; AWS's
  documentation and its IAM prefix say `apigateway`. The drafter now warns of it, and of the calls
  that Elastic Load Balancing's two APIs and CloudWatch's IAM prefix share.

## Batch B

Twenty more services, picked by how much they are used: Application Auto Scaling, EFS, Kinesis Data
Streams, Data Firehose, Step Functions, Glue, WAF, Backup, Batch, CodeBuild, CodePipeline, CloudTrail,
RAM, EventBridge Scheduler, Global Accelerator, MSK, Organizations, IAM Identity Center, Security Hub
and OpenSearch Serverless. They hold 96 types with an identity. The drafts had a rule for 92 of them,
90 with a rule that had no TODO: 183 rules, 15 of them with a TODO. The reviewed rules are 206, 11 of
them `GoesWith`. Compared as above (`-calibrate`, Application Auto Scaling counted by hand, since its
draft has another source):

- Calls by type: the hand rules have 394, the drafts 314, and both 307. Fields agree on 284 of the 307
  (92%).
- Formats: 112 of the 307 need one, and the drafts flagged 18, none needlessly.
- No-identity lists: 123 of the 140 calls that the hand rules list as written by a type with no
  identity are listed so by the drafts.
- TODOs: 457, of which 401 are calls under the one TODO reason for lists.

What the review changed:

- **Event sources and regions:** CloudTrail records Application Auto Scaling's calls as
  autoscaling.amazonaws.com, with `application-autoscaling` in `additionalEventData`; its model
  says `applicationautoscaling.amazonaws.com`. Its rules joined EC2 Auto Scaling's, told apart by
  the fields that each API's calls have, and the service reference script now takes several IAM
  prefixes for one event source. The drafter warns of it. Global Accelerator records its calls in
  us-west-2, and its ARNs name no region: a new field of a service, `RecordedIn`, says so, for the aws
  partition, the only one with Global Accelerator. Organizations is `Global`, as drafted. The other nineteen event sources are their IAM
  prefixes.
- **Types the drafts missed:** Firehose's delivery stream (its calls name the stream, its identity
  has the ARN), the two exclusive policy lists of IAM Identity Center and Security Hub's standards
  control association (a list of updates, read element by element).
- **Identities:** 14 types needed one. Most have an ARN that calls name by a name or an ID in it
  (Firehose, CloudTrail, Batch, CodeBuild, CodePipeline, Glue's registry). Glue's schema and WAF's
  web ACL rule are split into the parts of an ARN that calls name. Glue keeps table and database
  names in lower case. An organization and a Security Hub hub are named by no call that changes
  them, and are compared by their account (and region) alone; a product subscription by its ARN.
- **Formats:** as in batch A, nearly every tag call needed an ARN format that the draft did not
  flag. So did calls that take a name or an ARN without saying so (Kinesis, Batch, CloudTrail), IDs
  of several kinds in one field (Organizations, EFS) and Step Functions' versions.
- **Not drafted, as expected:** `GoesWith` (11 rules), `Defaults` (Scheduler's group), `Unless`
  (Glue's resource policy), `Unnamed` (tags of objects with no identity, a consumer named by its
  stream, an account not made yet).
- **Wrong pairs:** `DeleteRecoveryPoint` on `aws_backup_vault` and `ProvisionPermissionSet` on
  `aws_ssoadmin_managed_policy_attachment`, both helper calls of the provider. `UpdateWebACL` on
  `aws_wafv2_web_acl_rule` became a `GoesWith`: it writes every rule of the ACL.
- **Calls the drafts missed:** mostly calls the provider does not make that write the object
  (`MergeShards`, `AddEndpoints`, `RestoreEventDataStore`), and the older tag calls of Kinesis and EFS.
  Fields read from a create's response were often moved to its request, where a name is.
- **Lists:** every leftover write was sorted by hand. Writes that are permissions and not calls are
  many here: 39 of Glue's 209.
- **New in the rules:** a path can read `account`, the account of the event. A Glue call that leaves
  out its catalog means the account's, so a table's `catalog_id` is the call's, else the account.
  No other rule of batch A or B has an argument that AWS documents as defaulting to the account.
- **A second review** found what the first had missed: Organizations, Route 53 and CloudFront are
  recorded in cn-northwest-1 in the China partition (`RecordedIn` now comes before `Global`), EFS
  calls take ARNs where they take IDs, Organizations' resource policy is deleted by a call that names
  nothing, a replication changes its destination's protection, and some tagged kinds had no
  `Unnamed` form; a `Form` can now be an ID's prefix.
- **Policy:** a call that changes a setting of an object that the provider does not manage
  (Kinesis's record distribution, CloudTrail's federation) is still matched to the object.
- **The live capture** of fifteen services found what neither review could: Batch's tag calls are
  recorded with `resource-arn`, a CodeBuild project's calls with its ARN for its name, and Step
  Functions, Glue and RAM record what they do by themselves in events of their own; RAM's name the
  resource or principal of an association in `additionalEventData`, which a path now reads as
  `additional`. CloudTrail Lake no longer accepts new customers, so the event data store could not
  be captured, and its rules are drawn from the model alone.
