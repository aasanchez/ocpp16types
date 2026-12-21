//go:build !functional && !integration

package ocpp16types

import (
	"testing"
)

const (
	dtStatusAcceptedStr  = "Accepted"
	dtStatusRejectedStr  = "Rejected"
	dtStatusUnkMsgIdStr  = "UnknownMessageId"
	dtStatusUnkVendorStr = "UnknownVendorId"
	dtStatusMethodString = "DataTransferStatus.String()"
)

func TestDataTransferStatus_IsValid_Accepted(
	t *testing.T,
) {
	t.Parallel()

	if !DataTransferStatusAccepted.IsValid() {
		t.Errorf(
			ErrorIsValidFalse,
			"DataTransferStatusAccepted",
		)
	}
}

func TestDataTransferStatus_IsValid_Rejected(
	t *testing.T,
) {
	t.Parallel()

	if !DataTransferStatusRejected.IsValid() {
		t.Errorf(
			ErrorIsValidFalse,
			"DataTransferStatusRejected",
		)
	}
}

func TestDataTransferStatus_IsValid_UnkMsgId(
	t *testing.T,
) {
	t.Parallel()

	if !DataTransferStatusUnknownMessageId.IsValid() {
		t.Errorf(
			ErrorIsValidFalse,
			"DataTransferStatusUnknownMessageId",
		)
	}
}

func TestDataTransferStatus_IsValid_UnkVendor(
	t *testing.T,
) {
	t.Parallel()

	if !DataTransferStatusUnknownVendorId.IsValid() {
		t.Errorf(
			ErrorIsValidFalse,
			"DataTransferStatusUnknownVendorId",
		)
	}
}

func TestDataTransferStatus_IsValid_Empty(
	t *testing.T,
) {
	t.Parallel()

	s := DataTransferStatus("")
	if s.IsValid() {
		t.Errorf(
			ErrorIsValidTrue,
			"DataTransferStatus(\"\")",
		)
	}
}

func TestDataTransferStatus_IsValid_Unknown(
	t *testing.T,
) {
	t.Parallel()

	s := DataTransferStatus("Unknown")
	if s.IsValid() {
		t.Errorf(
			ErrorIsValidTrue,
			"DataTransferStatus(\"Unknown\")",
		)
	}
}

func TestDataTransferStatus_IsValid_Lowercase(
	t *testing.T,
) {
	t.Parallel()

	s := DataTransferStatus("accepted")
	if s.IsValid() {
		t.Errorf(
			ErrorIsValidTrue,
			"DataTransferStatus(\"accepted\")",
		)
	}
}

func TestDataTransferStatus_String_Accepted(
	t *testing.T,
) {
	t.Parallel()

	got := DataTransferStatusAccepted.String()
	if got != dtStatusAcceptedStr {
		t.Errorf(
			ErrorMethodMismatch,
			dtStatusMethodString,
			got,
			dtStatusAcceptedStr,
		)
	}
}

func TestDataTransferStatus_String_Rejected(
	t *testing.T,
) {
	t.Parallel()

	got := DataTransferStatusRejected.String()
	if got != dtStatusRejectedStr {
		t.Errorf(
			ErrorMethodMismatch,
			dtStatusMethodString,
			got,
			dtStatusRejectedStr,
		)
	}
}

func TestDataTransferStatus_String_UnkMsgId(
	t *testing.T,
) {
	t.Parallel()

	got := DataTransferStatusUnknownMessageId.String()
	if got != dtStatusUnkMsgIdStr {
		t.Errorf(
			ErrorMethodMismatch,
			dtStatusMethodString,
			got,
			dtStatusUnkMsgIdStr,
		)
	}
}

func TestDataTransferStatus_String_UnkVendor(
	t *testing.T,
) {
	t.Parallel()

	got := DataTransferStatusUnknownVendorId.String()
	if got != dtStatusUnkVendorStr {
		t.Errorf(
			ErrorMethodMismatch,
			dtStatusMethodString,
			got,
			dtStatusUnkVendorStr,
		)
	}
}

func TestDataTransferStatus_IsValid_OldUnknownVendor(
	t *testing.T,
) {
	t.Parallel()

	// Section 4.3 prose writes 'UnknownVendor', but section 7.23 and the
	// JSON schema define only "UnknownVendorId".
	s := DataTransferStatus("UnknownVendor")
	if s.IsValid() {
		t.Errorf(
			ErrorIsValidTrue,
			"DataTransferStatus(\"UnknownVendor\")",
		)
	}
}

func TestDataTransferStatus_IsValid_LowercaseVendorId(
	t *testing.T,
) {
	t.Parallel()

	s := DataTransferStatus("unknownvendorid")
	if s.IsValid() {
		t.Errorf(
			ErrorIsValidTrue,
			"DataTransferStatus(\"unknownvendorid\")",
		)
	}
}
