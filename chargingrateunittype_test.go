//go:build !functional && !integration

package ocpp16types //nolint:dupl // Each enumeration test has the same layout.

import (
	"testing"
)

const (
	unitWattsStr         = "W"
	unitAmperesStr       = "A"
	rateUnitMethodString = "ChargingRateUnitType.String()"
)

func TestChargingRateUnitType_IsValid_W(t *testing.T) {
	t.Parallel()

	if !ChargingRateUnitTypeW.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ChargingRateUnitTypeW")
	}
}

func TestChargingRateUnitType_IsValid_A(t *testing.T) {
	t.Parallel()

	if !ChargingRateUnitTypeA.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ChargingRateUnitTypeA")
	}
}

func TestChargingRateUnitType_IsValid_Empty(t *testing.T) {
	t.Parallel()

	unit := ChargingRateUnitType("")
	if unit.IsValid() {
		t.Errorf(ErrorIsValidTrue, "ChargingRateUnitType(\"\")")
	}
}

func TestChargingRateUnitType_IsValid_Unknown(t *testing.T) {
	t.Parallel()

	unit := ChargingRateUnitType("Unknown")
	if unit.IsValid() {
		t.Errorf(ErrorIsValidTrue, "ChargingRateUnitType(\"Unknown\")")
	}
}

func TestChargingRateUnitType_IsValid_Lowercase(t *testing.T) {
	t.Parallel()

	unit := ChargingRateUnitType("w")
	if unit.IsValid() {
		t.Errorf(ErrorIsValidTrue, "ChargingRateUnitType(\"w\")")
	}
}

func TestChargingRateUnitType_String_W(t *testing.T) {
	t.Parallel()

	got := ChargingRateUnitTypeW.String()
	if got != unitWattsStr {
		t.Errorf(
			ErrorMethodMismatch,
			rateUnitMethodString,
			got,
			unitWattsStr,
		)
	}
}

func TestChargingRateUnitType_String_A(t *testing.T) {
	t.Parallel()

	got := ChargingRateUnitTypeA.String()
	if got != unitAmperesStr {
		t.Errorf(
			ErrorMethodMismatch,
			rateUnitMethodString,
			got,
			unitAmperesStr,
		)
	}
}
