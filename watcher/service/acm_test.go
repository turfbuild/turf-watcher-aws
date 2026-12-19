package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestACMEvents(t *testing.T) {
	testEvents(t, acm, map[string]string{
		"AddTagsToCertificate": "acm_certificate arn=arn:aws:acm:us-west-2:111122223333:certificate/11111111-2222-4333-8444-000000000002",
		"DeleteCertificate": lines(
			"acm_certificate arn=arn:aws:acm:us-west-2:111122223333:certificate/11111111-2222-4333-8444-000000000002",
			"acm_certificate_validation certificate_arn=arn:aws:acm:us-west-2:111122223333:certificate/11111111-2222-4333-8444-000000000002",
		),
		"RemoveTagsFromCertificate":       "acm_certificate arn=arn:aws:acm:us-west-2:111122223333:certificate/11111111-2222-4333-8444-000000000002",
		"RequestCertificate":              "acm_certificate arn=arn:aws:acm:us-west-2:111122223333:certificate/11111111-2222-4333-8444-000000000002",
		"UpdateCertificateOptions failed": "acm_certificate arn=arn:aws:acm:us-west-2:111122223333:certificate/11111111-2222-4333-8444-000000000002",
	})
}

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
		{"TagResource", `{"resourceArn":"arn:aws:acm:us-west-2:111122223333:acme-endpoint/e-1"}`, "", "unnamed"},
		{"ResendValidationEmail", `{"certificateArn":"` + cert + `"}`, "", "ignored"},
	})
}
