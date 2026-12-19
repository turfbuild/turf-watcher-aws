package service

// ACM names a certificate by its ARN. A certificate's validation has that
// ARN as its identity, and changes with the certificate: it is matched to
// the calls that replace, revoke or delete it.
var acm = Service{
	Source: "acm.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_acm_certificate",
			Identity: Fields{"arn": {{"response.certificateArn", ""}}},
			Calls:    []string{"RequestCertificate"},
			Seen:     []string{"RequestCertificate"},
		},
		{
			// A first import has the ARN in its response, a later one in its
			// request.
			Type:     "aws_acm_certificate",
			Identity: Fields{"arn": {{"request.certificateArn", ""}, {"response.certificateArn", ""}}},
			Calls: []string{
				"AddTagsToCertificate", "DeleteCertificate", "ImportCertificate", "RemoveTagsFromCertificate",
				"RenewCertificate", "RevokeCertificate", "UpdateCertificateOptions",
			},
			Seen: []string{"AddTagsToCertificate", "DeleteCertificate", "RemoveTagsFromCertificate"},
		},
		{
			Type:     "aws_acm_certificate",
			Identity: Fields{"arn": {{"request.resourceArn", CertificateARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_acm_certificate_validation",
			Identity: Fields{"certificate_arn": {{"request.certificateArn", ""}}},
			Calls:    []string{"DeleteCertificate", "ImportCertificate", "RevokeCertificate"},
			Seen:     []string{"DeleteCertificate"},
		},
	},

	Unnamed: map[string][]Form{
		"TagResource":   acme,
		"UntagResource": acme,
	},

	NotMapped: map[string][]string{
		"no resource type manages ACME": {
			"CreateAcmeDomainValidation", "CreateAcmeEndpoint", "CreateAcmeExternalAccountBinding", "DeleteAcmeDomainValidation",
			"DeleteAcmeEndpoint", "DeleteAcmeExternalAccountBinding", "RevokeAcmeAccount", "RevokeAcmeExternalAccountBinding",
			"UpdateAcmeDomainValidation", "UpdateAcmeEndpoint",
		},
		"no resource type manages the certificates of an organization's members": {
			"DeleteMemberCertificate", "DeleteMemberCertificateAuthority", "RenewMemberCertificate",
			"RestoreMemberCertificateAuthority", "RevokeMemberCertificate", "RevokeMemberIssuedCertificate",
			"UpdateMemberCertificateAuthority", "UpdateMemberCertificateOptions",
		},
		"no resource type manages the account's configuration or inventory": {"PutAccountConfiguration", "PutInventoryConfiguration"},
		"it is not in this API's model":                                     {"CreateTimeStamp", "UpdateCertificate"},
	},
	Ignored: map[string][]string{
		"it sends an email and configures nothing": {"ResendValidationEmail"},
	},
}

// acme are the ARNs of an ACME endpoint and of what it has, which ACM's tag
// calls take too.
var acme = kinds("request.resourceArn", "no resource type manages ACME", "acme-endpoint/")
