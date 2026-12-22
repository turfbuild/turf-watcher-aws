data "aws_vpc" "default" {
  default = true
}

resource "aws_route53_zone" "z" {
  name          = "twa-cap.internal"
  comment       = var.phase == 1 ? "one" : "two"
  force_destroy = true
  vpc {
    vpc_id = data.aws_vpc.default.id
  }
}

resource "aws_route53_record" "a" {
  zone_id = aws_route53_zone.z.zone_id
  name    = "a.twa-cap.internal"
  type    = "A"
  ttl     = 60
  records = [var.phase == 1 ? "192.0.2.10" : "192.0.2.11"]
}

resource "aws_route53_record" "wild" {
  zone_id = aws_route53_zone.z.zone_id
  name    = "*.w.twa-cap.internal"
  type    = "TXT"
  ttl     = 60
  records = [var.phase == 1 ? "one" : "two"]
}
