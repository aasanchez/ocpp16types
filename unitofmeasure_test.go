//go:build !functional && !integration

package ocpp16types

import (
	"testing"
)

const (
	unitOfMeasureWhStr      = "Wh"
	unitOfMeasureKWhStr     = "kWh"
	unitOfMeasureWStr       = "W"
	unitOfMeasureKWStr      = "kW"
	unitOfMeasureVAStr      = "VA"
	unitOfMeasureKVAStr     = "kVA"
	unitOfMeasureVARStr     = "var"
	unitOfMeasureKVARStr    = "kvar"
	unitOfMeasureAStr       = "A"
	unitOfMeasureVStr       = "V"
	unitOfMeasureKStr       = "K"
	unitOfMeasureCelsiusStr = "Celsius"
	unitOfMeasurePercentStr = "Percent"
	unitMethodString        = "UnitOfMeasure.String()"
)

func TestUnitOfMeasure_IsValid_Wh(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureWh.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureWh")
	}
}

func TestUnitOfMeasure_IsValid_KWh(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureKWh.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureKWh")
	}
}

func TestUnitOfMeasure_IsValid_W(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureW.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureW")
	}
}

func TestUnitOfMeasure_IsValid_KW(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureKW.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureKW")
	}
}

func TestUnitOfMeasure_IsValid_VA(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureVA.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureVA")
	}
}

func TestUnitOfMeasure_IsValid_KVA(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureKVA.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureKVA")
	}
}

func TestUnitOfMeasure_IsValid_VAR(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureVar.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureVAR")
	}
}

func TestUnitOfMeasure_IsValid_KVAR(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureKvar.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureKVAR")
	}
}

func TestUnitOfMeasure_IsValid_A(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureA.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureA")
	}
}

func TestUnitOfMeasure_IsValid_V(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureV.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureV")
	}
}

func TestUnitOfMeasure_IsValid_K(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureK.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureK")
	}
}

func TestUnitOfMeasure_IsValid_Celsius(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasureCelsius.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitOfMeasureCelsius")
	}
}

func TestUnitOfMeasure_IsValid_Percent(t *testing.T) {
	t.Parallel()

	if !UnitOfMeasurePercent.IsValid() {
		t.Errorf(ErrorIsValidFalse, "UnitPercent")
	}
}

func TestUnitOfMeasure_IsValid_Empty(t *testing.T) {
	t.Parallel()

	measure := UnitOfMeasure("")
	if measure.IsValid() {
		t.Errorf(ErrorIsValidTrue, "UnitOfMeasure(\"\")")
	}
}

func TestUnitOfMeasure_IsValid_Unknown(t *testing.T) {
	t.Parallel()

	measure := UnitOfMeasure("Unknown")
	if measure.IsValid() {
		t.Errorf(ErrorIsValidTrue, "UnitOfMeasure(\"Unknown\")")
	}
}

func TestUnitOfMeasure_IsValid_Lowercase(t *testing.T) {
	t.Parallel()

	measure := UnitOfMeasure("wh")
	if measure.IsValid() {
		t.Errorf(ErrorIsValidTrue, "UnitOfMeasure(\"wh\")")
	}
}

func TestUnitOfMeasure_String_Wh(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureWh.String()
	if got != unitOfMeasureWhStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureWhStr,
		)
	}
}

func TestUnitOfMeasure_String_KWh(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureKWh.String()
	if got != unitOfMeasureKWhStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureKWhStr,
		)
	}
}

func TestUnitOfMeasure_String_W(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureW.String()
	if got != unitOfMeasureWStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureWStr,
		)
	}
}

func TestUnitOfMeasure_String_KW(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureKW.String()
	if got != unitOfMeasureKWStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureKWStr,
		)
	}
}

func TestUnitOfMeasure_String_VA(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureVA.String()
	if got != unitOfMeasureVAStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureVAStr,
		)
	}
}

func TestUnitOfMeasure_String_KVA(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureKVA.String()
	if got != unitOfMeasureKVAStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureKVAStr,
		)
	}
}

func TestUnitOfMeasure_String_VAR(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureVar.String()
	if got != unitOfMeasureVARStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureVARStr,
		)
	}
}

func TestUnitOfMeasure_String_KVAR(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureKvar.String()
	if got != unitOfMeasureKVARStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureKVARStr,
		)
	}
}

func TestUnitOfMeasure_String_A(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureA.String()
	if got != unitOfMeasureAStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureAStr,
		)
	}
}

func TestUnitOfMeasure_String_V(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureV.String()
	if got != unitOfMeasureVStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureVStr,
		)
	}
}

func TestUnitOfMeasure_String_K(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureK.String()
	if got != unitOfMeasureKStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureKStr,
		)
	}
}

func TestUnitOfMeasure_String_Celsius(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasureCelsius.String()
	if got != unitOfMeasureCelsiusStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasureCelsiusStr,
		)
	}
}

func TestUnitOfMeasure_String_Percent(t *testing.T) {
	t.Parallel()

	got := UnitOfMeasurePercent.String()
	if got != unitOfMeasurePercentStr {
		t.Errorf(
			ErrorMethodMismatch,
			unitMethodString,
			got,
			unitOfMeasurePercentStr,
		)
	}
}
