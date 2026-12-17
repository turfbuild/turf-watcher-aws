# The IAM role that Turf watcher for AWS uses, in the account it watches. It may
# read CloudTrail's event history and nothing else.
#
# EKS with Pod Identity:
#   tofu apply -var trust=pod-identity -var cluster_name=prod
#
# EKS with IRSA:
#   tofu apply -var trust=oidc -var oidc_issuer_url=https://oidc.eks.us-west-2.amazonaws.com/id/EXAMPLE
#
# Any other cluster, whose issuer AWS can reach:
#   tofu apply -var trust=oidc -var oidc_issuer_url=https://issuer.example.com -var create_oidc_provider=true

terraform {
  required_version = ">= 1.9"
  required_providers {
    aws = {
      source = "hashicorp/aws"
      # 5.81 is the first that takes an OIDC provider without thumbprint_list.
      version = ">= 5.81"
    }
  }
}

locals {
  subject = "system:serviceaccount:${var.namespace}:${var.service_account}"

  # IAM spells an issuer without its scheme in an ARN and in a condition.
  issuer = var.trust == "oidc" ? trimprefix(var.oidc_issuer_url, "https://") : ""
}

data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}

data "aws_iam_policy_document" "trust" {
  # EKS Pod Identity. The association below says which service account, in
  # which cluster. This trust is as wide as the account: whoever may create an
  # association in any of its clusters can hand the role to a pod. To narrow
  # it, add conditions on the session tags that Pod Identity sets, as the EKS
  # user guide has them: aws:RequestTag/eks-cluster-arn,
  # aws:RequestTag/kubernetes-namespace and
  # aws:RequestTag/kubernetes-service-account. The cluster's ARN has its
  # region, which this example does not ask for.
  dynamic "statement" {
    for_each = var.trust == "pod-identity" ? [1] : []
    content {
      actions = ["sts:AssumeRole", "sts:TagSession"]
      principals {
        type        = "Service"
        identifiers = ["pods.eks.amazonaws.com"]
      }
      condition {
        test     = "StringEquals"
        variable = "aws:SourceAccount"
        values   = [data.aws_caller_identity.current.account_id]
      }
    }
  }

  # IRSA on EKS, and the chart's aws.roleArn on any other cluster: IAM trusts the
  # cluster's issuer, for this service account's tokens and no other's.
  dynamic "statement" {
    for_each = var.trust == "oidc" ? [1] : []
    content {
      actions = ["sts:AssumeRoleWithWebIdentity"]
      principals {
        type = "Federated"
        identifiers = [
          "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:oidc-provider/${local.issuer}",
        ]
      }
      condition {
        test     = "StringEquals"
        variable = "${local.issuer}:sub"
        values   = [local.subject]
      }
      condition {
        test     = "StringEquals"
        variable = "${local.issuer}:aud"
        values   = ["sts.amazonaws.com"]
      }
    }
  }
}

# LookupEvents takes no resource and no condition that would narrow it.
data "aws_iam_policy_document" "watch" {
  statement {
    actions   = ["cloudtrail:LookupEvents"]
    resources = ["*"]
  }
}

resource "aws_iam_role" "watcher" {
  name               = var.name
  description        = "Turf watcher for AWS: reads CloudTrail event history"
  assume_role_policy = data.aws_iam_policy_document.trust.json

  # The trust policy names the provider by ARN.
  depends_on = [aws_iam_openid_connect_provider.cluster]
}

resource "aws_iam_role_policy" "watch" {
  name   = "cloudtrail-event-history"
  role   = aws_iam_role.watcher.id
  policy = data.aws_iam_policy_document.watch.json
}

# The cluster's issuer in IAM. An EKS cluster that uses IRSA has it already.
resource "aws_iam_openid_connect_provider" "cluster" {
  count = var.trust == "oidc" && var.create_oidc_provider ? 1 : 0

  url            = var.oidc_issuer_url
  client_id_list = ["sts.amazonaws.com"]
}

resource "aws_eks_pod_identity_association" "watcher" {
  count = var.trust == "pod-identity" ? 1 : 0

  cluster_name    = var.cluster_name
  namespace       = var.namespace
  service_account = var.service_account
  role_arn        = aws_iam_role.watcher.arn
}

output "role_arn" {
  description = "For the chart: serviceAccount.annotations.\"eks.amazonaws.com/role-arn\" with IRSA, or aws.roleArn outside EKS. Pod Identity needs neither."
  value       = aws_iam_role.watcher.arn
}
