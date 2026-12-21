//go:build !functional && !integration

package ocpp16types //nolint:dupl // Each enumeration test has the same layout.

import (
	"testing"
)

const (
	remoteStartStopAcceptedStr = "Accepted"
	remoteStartStopRejectedStr = "Rejected"
	remoteStartStopMethodStr   = "RemoteStartStopStatus.String()"
)

func TestRemoteStartStopStatus_IsValid_Accepted(t *testing.T) {
	t.Parallel()

	if !RemoteStartStopStatusAccepted.IsValid() {
		t.Errorf(ErrorIsValidFalse, "RemoteStartStopStatusAccepted")
	}
}

func TestRemoteStartStopStatus_IsValid_Rejected(t *testing.T) {
	t.Parallel()

	if !RemoteStartStopStatusRejected.IsValid() {
		t.Errorf(ErrorIsValidFalse, "RemoteStartStopStatusRejected")
	}
}

func TestRemoteStartStopStatus_IsValid_Empty(t *testing.T) {
	t.Parallel()

	s := RemoteStartStopStatus("")
	if s.IsValid() {
		t.Errorf(ErrorIsValidTrue, "RemoteStartStopStatus(\"\")")
	}
}

func TestRemoteStartStopStatus_IsValid_Unknown(t *testing.T) {
	t.Parallel()

	s := RemoteStartStopStatus("Unknown")
	if s.IsValid() {
		t.Errorf(ErrorIsValidTrue, "RemoteStartStopStatus(\"Unknown\")")
	}
}

func TestRemoteStartStopStatus_IsValid_Lowercase(t *testing.T) {
	t.Parallel()

	s := RemoteStartStopStatus("accepted")
	if s.IsValid() {
		t.Errorf(ErrorIsValidTrue, "RemoteStartStopStatus(\"accepted\")")
	}
}

func TestRemoteStartStopStatus_String_Accepted(t *testing.T) {
	t.Parallel()

	got := RemoteStartStopStatusAccepted.String()
	if got != remoteStartStopAcceptedStr {
		t.Errorf(
			ErrorMethodMismatch,
			remoteStartStopMethodStr,
			got,
			remoteStartStopAcceptedStr,
		)
	}
}

func TestRemoteStartStopStatus_String_Rejected(t *testing.T) {
	t.Parallel()

	got := RemoteStartStopStatusRejected.String()
	if got != remoteStartStopRejectedStr {
		t.Errorf(
			ErrorMethodMismatch,
			remoteStartStopMethodStr,
			got,
			remoteStartStopRejectedStr,
		)
	}
}
