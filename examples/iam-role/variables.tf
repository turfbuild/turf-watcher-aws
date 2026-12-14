variable "trust" {
  description = "How the watcher signs in: pod-identity (EKS Pod Identity), or oidc (IRSA on EKS, or any cluster whose issuer AWS can reach)."
  type        = string

  validation {
    condition     = contains(["pod-identity", "oidc"], var.trust)
    error_message = "trust is pod-identity or oidc."
  }
}

variable "name" {
  description = "The role's name."
  type        = string
  default     = "turf-watcher-aws"
}

variable "namespace" {
  description = "The namespace the chart is installed in."
  type        = string
  default     = "turf-system"
}

variable "service_account" {
  description = "The chart's service account, which is its release's name when that is turf-watcher."
  type        = string
  default     = "turf-watcher"
}

variable "cluster_name" {
  description = "With pod-identity: the EKS cluster. It needs the eks-pod-identity-agent add-on."
  type        = string
  default     = null

  validation {
    condition     = var.trust != "pod-identity" || var.cluster_name != null
    error_message = "cluster_name is required with pod-identity."
  }
}

variable "oidc_issuer_url" {
  description = "With oidc: the cluster's service account issuer, https://..., as kubectl get --raw /.well-known/openid-configuration answers it."
  type        = string
  default     = null

  validation {
    condition     = var.trust != "oidc" || can(regex("^https://[^/]", var.oidc_issuer_url))
    error_message = "oidc_issuer_url is an https URL and is required with oidc."
  }
}

variable "create_oidc_provider" {
  description = "With oidc: create the IAM OIDC provider for the issuer. False when the account already has it, as with most EKS clusters that use IRSA."
  type        = bool
  default     = false
}
