//go:build !functional && !integration

package ocpp16types

import (
	"fmt"
	"testing"
)

// securityParseEnumCases returns one parseEnumCase for each enumeration of
// section 6 of the Security Whitepaper. The values are literals copied from
// the spec.
//
//nolint:funlen,goconst,revive // Literals copied from the spec.
func securityParseEnumCases() []parseEnumCase {
	return []parseEnumCase{
		{
			typeName: "CertificateSignedStatusEnumType",
			section:  "Security 6.2",
			parse:    parseFunc(ParseCertificateSignedStatusEnumType),
			values: []string{
				"Accepted",
				"Rejected",
			},
		},
		{
			typeName: "CertificateStatusEnumType",
			section:  "Security 6.3",
			parse:    parseFunc(ParseCertificateStatusEnumType),
			values: []string{
				"Accepted",
				"Failed",
				"Rejected",
			},
		},
		{
			typeName: "CertificateUseEnumType",
			section:  "Security 6.4",
			parse:    parseFunc(ParseCertificateUseEnumType),
			values: []string{
				"CentralSystemRootCertificate",
				"ManufacturerRootCertificate",
			},
		},
		{
			typeName: "DeleteCertificateStatusEnumType",
			section:  "Security 6.7",
			parse:    parseFunc(ParseDeleteCertificateStatusEnumType),
			values: []string{
				"Accepted",
				"Failed",
				"NotFound",
			},
		},
		{
			typeName: "FirmwareStatusEnumType",
			section:  "Security 6.8",
			parse:    parseFunc(ParseFirmwareStatusEnumType),
			values: []string{
				"Downloaded",
				"DownloadFailed",
				"Downloading",
				"DownloadScheduled",
				"DownloadPaused",
				"Idle",
				"InstallationFailed",
				"Installing",
				"Installed",
				"InstallRebooting",
				"InstallScheduled",
				"InstallVerificationFailed",
				"InvalidSignature",
				"SignatureVerified",
			},
		},
		{
			typeName: "GenericStatusEnumType",
			section:  "Security 6.10",
			parse:    parseFunc(ParseGenericStatusEnumType),
			values: []string{
				"Accepted",
				"Rejected",
			},
		},
		{
			typeName: "GetInstalledCertificateStatusEnumType",
			section:  "Security 6.11",
			parse:    parseFunc(ParseGetInstalledCertificateStatusEnumType),
			values: []string{
				"Accepted",
				"NotFound",
			},
		},
		{
			typeName: "HashAlgorithmEnumType",
			section:  "Security 6.12",
			parse:    parseFunc(ParseHashAlgorithmEnumType),
			values: []string{
				"SHA256",
				"SHA384",
				"SHA512",
			},
		},
		{
			typeName: "LogEnumType",
			section:  "Security 6.13",
			parse:    parseFunc(ParseLogEnumType),
			values: []string{
				"DiagnosticsLog",
				"SecurityLog",
			},
		},
		{
			typeName: "LogStatusEnumType",
			section:  "Security 6.15",
			parse:    parseFunc(ParseLogStatusEnumType),
			values: []string{
				"Accepted",
				"Rejected",
				"AcceptedCanceled",
			},
		},
		{
			typeName: "MessageTriggerEnumType",
			section:  "Security 6.16",
			parse:    parseFunc(ParseMessageTriggerEnumType),
			values: []string{
				"BootNotification",
				"LogStatusNotification",
				"FirmwareStatusNotification",
				"Heartbeat",
				"MeterValues",
				"SignChargePointCertificate",
				"StatusNotification",
			},
		},
		{
			typeName: "TriggerMessageStatusEnumType",
			section:  "Security 6.17",
			parse:    parseFunc(ParseTriggerMessageStatusEnumType),
			values: []string{
				"Accepted",
				"Rejected",
				"NotImplemented",
			},
		},
		{
			typeName: "UpdateFirmwareStatusEnumType",
			section:  "Security 6.18",
			parse:    parseFunc(ParseUpdateFirmwareStatusEnumType),
			values: []string{
				"Accepted",
				"Rejected",
				"AcceptedCanceled",
				"InvalidCertificate",
				"RevokedCertificate",
			},
		},
		{
			typeName: "UploadLogStatusEnumType",
			section:  "Security 6.19",
			parse:    parseFunc(ParseUploadLogStatusEnumType),
			values: []string{
				"BadMessage",
				"Idle",
				"NotSupportedOperation",
				"PermissionDenied",
				"Uploaded",
				"UploadFailure",
				"Uploading",
			},
		},
	}
}

// TestSecurityEnum_String checks that String returns the spec value for
// the last value of each Security Whitepaper enumeration, in the order of
// securityParseEnumCases.
func TestSecurityEnum_String(t *testing.T) {
	t.Parallel()

	values := []fmt.Stringer{
		CertificateSignedStatusEnumTypeRejected,
		CertificateStatusEnumTypeRejected,
		CertificateUseEnumTypeManufacturerRootCertificate,
		DeleteCertificateStatusEnumTypeNotFound,
		FirmwareStatusEnumTypeSignatureVerified,
		GenericStatusEnumTypeRejected,
		GetInstalledCertificateStatusEnumTypeNotFound,
		HashAlgorithmEnumTypeSHA512,
		LogEnumTypeSecurityLog,
		LogStatusEnumTypeAcceptedCanceled,
		MessageTriggerEnumTypeStatusNotification,
		TriggerMessageStatusEnumTypeNotImplemented,
		UpdateFirmwareStatusEnumTypeRevokedCertificate,
		UploadLogStatusEnumTypeUploading,
	}

	for i, test := range securityParseEnumCases() {
		want := test.values[len(test.values)-oneItem]
		if got := values[i].String(); got != want {
			t.Errorf("%s.String() = %q, want %q", test.typeName, got, want)
		}
	}
}
