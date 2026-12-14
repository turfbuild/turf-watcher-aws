# tofu test, against a mock: nothing is called or created.
mock_provider "aws" {
  mock_data "aws_caller_identity" {
    defaults = { account_id = "111122223333" }
  }
  mock_data "aws_partition" {
    defaults = { partition = "aws" }
  }
  mock_data "aws_iam_policy_document" {
    defaults = { json = "{}" }
  }
  mock_resource "aws_iam_role" {
    defaults = { arn = "arn:aws:iam::111122223333:role/turf-watcher-aws" }
  }
}

run "pod_identity" {
  command = plan
  variables {
    trust        = "pod-identity"
    cluster_name = "prod"
  }
  assert {
    condition     = length(aws_eks_pod_identity_association.watcher) == 1 && length(aws_iam_openid_connect_provider.cluster) == 0
    error_message = "Pod Identity needs the association and no OIDC provider."
  }
}

run "irsa" {
  command = plan
  variables {
    trust           = "oidc"
    oidc_issuer_url = "https://oidc.eks.us-west-2.amazonaws.com/id/EXAMPLE"
  }
  assert {
    condition     = length(aws_eks_pod_identity_association.watcher) == 0 && length(aws_iam_openid_connect_provider.cluster) == 0
    error_message = "IRSA uses the cluster's existing OIDC provider."
  }
  assert {
    condition     = local.issuer == "oidc.eks.us-west-2.amazonaws.com/id/EXAMPLE"
    error_message = "IAM spells the issuer without its scheme."
  }
}

run "other_cluster" {
  command = plan
  variables {
    trust                = "oidc"
    oidc_issuer_url      = "https://issuer.example.com"
    create_oidc_provider = true
  }
  assert {
    condition     = length(aws_iam_openid_connect_provider.cluster) == 1
    error_message = "The OIDC provider is created when asked."
  }
}

run "issuer_required" {
  command = plan
  variables {
    trust = "oidc"
  }
  expect_failures = [var.oidc_issuer_url]
}
