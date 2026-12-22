data "aws_subnets" "default" {
  filter {
    name   = "default-for-az"
    values = ["true"]
  }
  filter {
    name   = "availability-zone"
    values = ["us-west-2a", "us-west-2b", "us-west-2c"]
  }
}

resource "aws_iam_role" "cluster" {
  name = "twa-cap-eks-cluster"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "eks.amazonaws.com" }, Action = ["sts:AssumeRole", "sts:TagSession"] }]
  })
}

resource "aws_iam_role_policy_attachment" "cluster" {
  role       = aws_iam_role.cluster.name
  policy_arn = "arn:aws:iam::aws:policy/AmazonEKSClusterPolicy"
}

resource "aws_iam_role" "pod" {
  name = "twa-cap-eks-pod"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "pods.eks.amazonaws.com" }, Action = ["sts:AssumeRole", "sts:TagSession"] }]
  })
}

resource "aws_eks_cluster" "c" {
  name     = "twa-cap-eks"
  role_arn = aws_iam_role.cluster.arn
  version  = "1.33"
  access_config {
    authentication_mode = "API"
  }
  vpc_config {
    subnet_ids = data.aws_subnets.default.ids
  }
  enabled_cluster_log_types = var.phase == 1 ? [] : ["api"]
  depends_on                = [aws_iam_role_policy_attachment.cluster]
}

resource "aws_eks_addon" "kube_proxy" {
  cluster_name                = aws_eks_cluster.c.name
  addon_name                  = "kube-proxy"
  resolve_conflicts_on_update = var.phase == 1 ? "OVERWRITE" : "PRESERVE"
}

resource "aws_eks_pod_identity_association" "p" {
  cluster_name    = aws_eks_cluster.c.name
  namespace       = "default"
  service_account = var.phase == 1 ? "twa-cap" : "twa-cap"
  role_arn        = aws_iam_role.pod.arn
}

resource "aws_eks_access_entry" "e" {
  cluster_name      = aws_eks_cluster.c.name
  principal_arn     = aws_iam_role.pod.arn
  kubernetes_groups = var.phase == 1 ? ["twa-cap-a"] : ["twa-cap-b"]
}

resource "aws_eks_access_policy_association" "a" {
  cluster_name  = aws_eks_cluster.c.name
  principal_arn = aws_eks_access_entry.e.principal_arn
  policy_arn    = "arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy"
  access_scope {
    type       = "namespace"
    namespaces = var.phase == 1 ? ["default"] : ["default", "kube-system"]
  }
}
