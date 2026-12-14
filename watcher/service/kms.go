package service

var kms = Service{
	Source:   "kms.amazonaws.com",
	Internal: []string{"DeleteKey", "RotateKey"},

	Rules: []Rule{
		{
			Type:     "aws_kms_key",
			Identity: Fields{"id": {{"response.keyMetadata.keyId", ""}}},
			Calls:    []string{"CreateKey"},
		},
		{
			Type:     "aws_kms_key",
			Identity: Fields{"id": {{"request.keyId", KeyID}}},
			Calls: []string{
				"CancelKeyDeletion", "DisableKey", "DisableKeyRotation", "EnableKey", "EnableKeyRotation", "PutKeyPolicy",
				"ScheduleKeyDeletion", "TagResource", "UntagResource", "UpdateKeyDescription",
			},
		},
		{
			// KMS deletes a key when its waiting period ends.
			Type:     "aws_kms_key",
			Identity: Fields{"id": {{"resources[].ARN", KeyID}}},
			Calls:    []string{"DeleteKey"},
		},
		{
			Type:     "aws_kms_alias",
			Identity: Fields{"name": {{"request.aliasName", ""}}},
			Calls:    []string{"CreateAlias", "DeleteAlias", "UpdateAlias"},
		},
	},

	NotMapped: map[string][]string{
		"aws_kms_custom_key_store has no identity": []string{
			"ConnectCustomKeyStore", "CreateCustomKeyStore", "DeleteCustomKeyStore", "DisconnectCustomKeyStore",
			"UpdateCustomKeyStore",
		},
		"aws_kms_external_key has no identity": []string{"DeleteImportedKeyMaterial", "ImportKeyMaterial"},
		"aws_kms_grant has no identity":        []string{"CreateGrant", "RetireGrant", "RevokeGrant"},
		"aws_kms_replica_key has no identity":  []string{"ReplicateKey", "SynchronizeMultiRegionKey"},
		"no resource type manages it":          []string{"UpdatePrimaryRegion"},
	},
	Ignored: map[string][]string{
		"it uses a key and changes nothing": []string{
			"Decapsulate", "Decrypt", "DeriveSharedSecret", "Encapsulate", "Encrypt", "GenerateDataKey", "GenerateDataKeyPair",
			"GenerateDataKeyPairWithoutPlaintext", "GenerateDataKeyWithoutPlaintext", "GenerateMac", "GenerateRandom", "ReEncrypt",
			"Sign", "Verify", "VerifyMac",
		},
		"the key keeps its ID and its settings": []string{"RotateKey", "RotateKeyOnDemand"},
	},
}
