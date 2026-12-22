resource "aws_acm_certificate" "c" {
  domain_name       = "twa-cap.turf-capture-example.com"
  validation_method = "DNS"
  # UpdateCertificateOptions on a pending certificate fails (InvalidStateException); the change is a tag.
  tags = var.phase == 1 ? {} : { "twa-phase" = "2" }
}
