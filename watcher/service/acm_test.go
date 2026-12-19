package service

import "testing"

func TestACMModel(t *testing.T) {
	const cert = "arn:aws:acm:us-west-2:111122223333:certificate/0f2c5ba8-1111-2222-3333-444455556666"
	testModelled(t, acm, []modelled{
		{"RequestCertificate", `{"domainName":"example.com"}`, `{"certificateArn":"` + cert + `"}`, "acm_certificate arn=" + cert},
		{"ImportCertificate", `{}`, `{"certificateArn":"` + cert + `"}`, lines(
			"acm_certificate arn=" + cert,
		)},
		{"ImportCertificate", `{"certificateArn":"` + cert + `"}`, `{"certificateArn":"` + cert + `"}`, lines(
			"acm_certificate arn="+cert, "acm_certificate_validation certificate_arn="+cert,
		)},
		{"DeleteCertificate", `{"certificateArn":"` + cert + `"}`, "", lines(
			"acm_certificate arn="+cert, "acm_certificate_validation certificate_arn="+cert,
		)},
		{"UpdateCertificateOptions", `{"certificateArn":"` + cert + `"}`, "", "acm_certificate arn=" + cert},
		{"TagResource", `{"resourceArn":"` + cert + `"}`, "", "acm_certificate arn=" + cert},
		{"TagResource", `{"resourceArn":"arn:aws:acm:us-west-2:111122223333:acme-endpoint/e-1"}`, "", ""},
		{"ResendValidationEmail", `{"certificateArn":"` + cert + `"}`, "", "ignored"},
	})
}
