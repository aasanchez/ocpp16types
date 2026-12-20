# ocpp16types

[![CI](https://github.com/evcorehq/ocpp16types/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp16types/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp16types.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp16types)
[![Go Report Card](https://goreportcard.com/badge/github.com/evcorehq/ocpp16types)](https://goreportcard.com/report/github.com/evcorehq/ocpp16types)
[![codecov](https://codecov.io/gh/evcorehq/ocpp16types/branch/main/graph/badge.svg)](https://codecov.io/gh/evcorehq/ocpp16types)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp16types?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Strictly validated Go types for chapter 7 (Types) of the **Open Charge Point
Protocol (OCPP) 1.6** specification, Edition 2 with errata v4.0. The types
teach the spec: each one carries the name, the rules and the section of the
spec in its godoc.

## Overview

`ocpp16types` holds the types of chapter 7 of OCPP 1.6 and their rules,
such as `CiString20Type`, `IdToken`, `DateTime`, `IdTagInfo` and
`ChargingProfile`, and every enumeration. It holds nothing else.

The OCPP 1.6 libraries split the spec by part. A rule belongs only to the
library of the part that states it:

| Library | Part of OCPP 1.6 Edition 2 |
|---|---|
| [`ocpp16types`](https://github.com/evcorehq/ocpp16types) | Chapter 7, Types, and their rules |
| [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages) | Chapter 6, Messages, and the rules of their fields |
| [`ocpp16j`](https://github.com/evcorehq/ocpp16j) | JSON encoding, schemas and `CallError` |

Every library follows OCPP 1.6 Edition 2 with errata v4.0. Where the
libraries and the spec disagree, the spec wins: open an issue.

`ocpp16types` also holds the datatypes of section 6 of the OCPP 1.6 Security
Whitepaper, "Improved security for OCPP 1.6-J", Edition 4. They keep the
whitepaper names, such as `FirmwareStatusEnumType`, next to the OCPP 1.6 names,
such as `FirmwareStatus`. The whitepaper numbers its sections from 1 too, so
the `Section` of a whitepaper rule in a `ValidationError` starts with
`Security`, for example `Security 6.9`, and `Error` prints
`OCPP 1.6 Security section 6.9`.

The package has **zero external dependencies**: it uses only the Go standard
library.

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI also tests the latest
  Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp16types
```

Up to v1.1.0, the module path was `github.com/aasanchez/ocpp16types`. From
v1.2.0 it is `github.com/evcorehq/ocpp16types`; the API is the same.

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/). v1.0.0
is the first stable release: a change that breaks code written for v1 needs
a new major version, with the module path
`github.com/evcorehq/ocpp16types/v2`.

## Usage

The examples below import the package with the `types` alias:

```go
import types "github.com/evcorehq/ocpp16types"
```

### Creating a CiString

```go
cistr, err := types.NewCiString20Type("ABC123")
if err != nil {
    log.Fatal(err)
}
fmt.Println(cistr.Value()) // "ABC123"

// The length is a maximum, not a required length (errata 3.58 to 3.62),
// so an empty CiString is valid.
empty, err := types.NewCiString20Type("")
fmt.Println(len(empty.Value()), err) // 0 <nil>
```

### Comparing CiStrings

A CiString is a "Case Insensitive String" (section 2.2). Compare with `Equal`,
not `==`:

```go
upper, _ := types.NewCiString20Type("RFID-ABC123")
lower, _ := types.NewCiString20Type("rfid-abc123")

fmt.Println(upper.Equal(lower)) // true
fmt.Println(upper == lower)     // false: == is case-sensitive
fmt.Println(lower.Value())      // "rfid-abc123": the case is kept

// IdToken (7.28) "is a case insensitive string" too.
fmt.Println(types.NewIdToken(upper).Equal(types.NewIdToken(lower))) // true
```

### Working with Enumerations

```go
status := types.AuthorizationStatusAccepted
fmt.Println(status.IsValid()) // true
fmt.Println(status.String())  // "Accepted"

// Parse a value received from the other party. Only the exact spec
// spelling (section 7.2) is accepted.
parsed, err := types.ParseAuthorizationStatus("Accepted")
fmt.Println(parsed == types.AuthorizationStatusAccepted, err) // true <nil>

_, err = types.ParseAuthorizationStatus("accepted")
fmt.Println(errors.Is(err, types.ErrInvalidValue)) // true
```

### Building an IdTagInfo with Optional Fields

```go
expiryDate, err := types.NewDateTime("2026-12-31T23:59:59Z")
if err != nil {
    log.Fatal(err)
}

parentStr, err := types.NewCiString20Type("ParentTag001")
if err != nil {
    log.Fatal(err)
}

parent := types.NewIdToken(parentStr)

info, err := types.NewIdTagInfo(types.IdTagInfoFields{
    ExpiryDate:  &expiryDate,
    ParentIdTag: &parent,
    Status:      types.AuthorizationStatusAccepted,
})
if err != nil {
    log.Fatal(err)
}

fmt.Println(info)
// IdTagInfo{expiryDate: 2026-12-31T23:59:59Z, parentIdTag: ParentTag001, status: Accepted}
```

### Reading Optional Fields

The accessor of an optional (0..1) field returns nil when the field is absent.
Check for nil before you read the value:

```go
info, err := types.NewIdTagInfo(types.IdTagInfoFields{
    ExpiryDate:  nil,
    ParentIdTag: nil,
    Status:      types.AuthorizationStatusAccepted,
})
if err != nil {
    log.Fatal(err)
}

if expiry := info.ExpiryDate(); expiry != nil {
    fmt.Println("expires at", expiry.String())
} else {
    // Section 7.27: "If expiryDate is not given, the status has no end date."
    fmt.Println("no end date")
}
// no end date
```

### Charging Rates with One Fraction Digit

The fields `limit` (7.14) and `minChargingRate` (7.13) have the field type
`decimal` and "Accepts at most one digit fraction (e.g. 8.1)". They are stored
as an exact `Decimal`, so 8.1 is exactly 8.1 and not a binary approximation:

```go
limit, err := types.NewDecimal("8.1")
if err != nil {
    log.Fatal(err)
}

period, err := types.NewChargingSchedulePeriod(types.ChargingSchedulePeriodFields{
    StartPeriod:  types.Integer{},
    Limit:        limit,
    NumberPhases: nil,
})
if err != nil {
    log.Fatal(err)
}

fmt.Println(period.Limit().String()) // "8.1"

limit, err = types.NewDecimal("8.15")
if err != nil {
    log.Fatal(err)
}

_, err = types.NewChargingSchedulePeriod(types.ChargingSchedulePeriodFields{
    StartPeriod:  types.Integer{},
    Limit:        limit,
    NumberPhases: nil,
})
fmt.Println(err)
// limit: invalid value (4 bytes): accepts at most one digit fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)
```

Build the `Decimal` from the wire text with `NewDecimal`. It keeps every digit
that was sent, so the rule is checked exactly. The package has no constructor
from `float64`: converting the text `8.10000000000000001` to a `float64` gives
8.1, which would pass the rule.

### Error Handling

Every constructor returns its validation failures as `*ValidationError`. Each
one tells you which rule of the spec the value breaks:

| Field | Meaning | Example |
|-------|---------|---------|
| `Field` | Path to the field, in spec spelling. Empty for a single value, such as `NewInteger`. | `chargingSchedulePeriod[0].startPeriod` |
| `Type` | OCPP type of the field | `decimal` |
| `Value` | Rejected value as text, exactly as received. Not part of the error text (see below). | `8.15` |
| `Rule` | Rule that the value breaks: the exact spec text where the spec states it, then any package note in square brackets, as in `<spec text> [errata v4.0 item 4.17]`. A package limit starts with `package limit:`. | `Accepts at most one digit fraction (e.g. 8.1).` |
| `Section` | Section of OCPP 1.6 Edition 2 that states the rule. Empty when no section states it: a package limit, such as a leap second, which `time.Time` cannot hold (`Rule` starts with `package limit:`), or the decimal notation of `NewDecimal` (`Rule` starts with `decimal notation:`). | `7.14` |
| `Err` | `ErrEmptyValue` or `ErrInvalidValue` (see the rule below) | `ErrInvalidValue` |

One rule decides which sentinel error wraps the failure:

- `ErrEmptyValue`: the input is empty and the spec does not allow an empty
  value. Examples: `NewDateTime("")`, `NewDecimal("")`,
  `ParseChargePointStatus("")`, and a required class field that is not set, such
  as the `status` of `IdTagInfo` (7.27).
- `ErrInvalidValue`: any other input that breaks a rule of the spec, or a
  package limit. A package limit is a value that the spec allows but that the
  package cannot hold or convert: a leap second, a fraction finer than a
  nanosecond or a year outside 0000 to 9999 in UTC in `NewDateTime`, an `int`
  outside the signed 32-bit range in `NewInteger`, and a value that
  `Decimal.Float64` cannot convert. Its `Section` is empty and its `Rule` starts
  with `package limit:`.

A CiString can be empty (7.15 to 7.19), so `NewCiString20Type("")` returns no
error.

```go
limit, _ := types.NewDecimal("8.15")

_, err := types.NewChargingSchedulePeriod(types.ChargingSchedulePeriodFields{
    StartPeriod:  types.Integer{},
    Limit:        limit,
    NumberPhases: nil,
})

// Read the details of the first error.
if validationErr, ok := errors.AsType[*types.ValidationError](err); ok {
    fmt.Println(validationErr.Field, validationErr.Section) // limit 7.14
}

// The sentinel errors still work.
if errors.Is(err, types.ErrInvalidValue) {
    // handle invalid value
}
```

The error text (`err.Error()`) never includes the rejected value. It gives the
length of the value in bytes, the rule and the section, for example `limit:
invalid value (4 bytes): accepts at most one digit fraction (e.g. 8.1) (decimal,
OCPP 1.6 section 7.14)` for the limit `8.15` above. The rule follows the Go
convention for error strings: the error text leaves out a leading `Required.` or
`Optional.` and the final period of the spec sentence, and starts in lower case,
so `Accepts at most one digit fraction (e.g. 8.1).` prints as `accepts at most
one digit fraction (e.g. 8.1)`. `validationErr.Rule` keeps the exact spec text.
The value can be an idTag, which is an RFID token, or an input of any size, so
the package keeps it out of your logs by default. Read `validationErr.Value`
only where your application decides it is safe to show or log it.

A constructor that checks many rules, such as `NewChargingProfile`, joins one
error for each rule that fails. `types.ValidationErrors(err)` returns all of
them, in order.

```go
_, err = types.ParseChargePointStatus("")
if errors.Is(err, types.ErrEmptyValue) {
    // handle empty input
}
```

### Example: Authorize.req

This shows how a message package, such as `ocpp16messages`, can use
`ocpp16types`. The message takes values that are already typed and checked.
Converting wire text, such as JSON, into these types is the work of the
transport library (OCPP-J); here `NewCiString20Type` stands in for it.

```go
import types "github.com/evcorehq/ocpp16types"

// AuthorizeReq is an OCPP 1.6 Authorize.req message (section 6.1).
type AuthorizeReq struct {
    IdTag types.IdToken // idTag, IdToken, 1..1
}

idTagText, err := types.NewCiString20Type("RFID-TAG-123")
if err != nil {
    return err // a *ValidationError: too long or not printable ASCII
}

req := AuthorizeReq{IdTag: types.NewIdToken(idTagText)}
```

### Example: Authorize.conf

The message field `idTagInfo` is an `IdTagInfo` class (section 7.27). Build it
with `NewIdTagInfo`, then pass it to the message. A message constructor that
receives an `IdTagInfo` from other code can reject the zero value, which has no
status. Return a `*types.ValidationError`, as the constructors of this package
do, so that `errors.As` and `types.ValidationErrors` work on the error:

```go
import types "github.com/evcorehq/ocpp16types"

// AuthorizeConf is an OCPP 1.6 Authorize.conf message (section 6.2).
type AuthorizeConf struct {
    IdTagInfo types.IdTagInfo // idTagInfo, IdTagInfo, 1..1
}

func NewAuthorizeConf(idTagInfo types.IdTagInfo) (AuthorizeConf, error) {
    // The zero IdTagInfo has no status, which section 7.27 requires.
    if !idTagInfo.Status().IsValid() {
        return AuthorizeConf{}, &types.ValidationError{
            Field: "idTagInfo.status",
            Type:  "AuthorizationStatus",
            Value: "",
            Rule: "Required. This contains whether the idTag has been " +
                "accepted or not by the Central System.",
            Section: "7.27",
            Err:     types.ErrEmptyValue,
        }
    }

    return AuthorizeConf{IdTagInfo: idTagInfo}, nil
}

expiryDate, err := types.NewDateTime("2026-12-31T23:59:59Z")
// handle err
parentText, err := types.NewCiString20Type("ParentTag001")
// handle err
parentIdTag := types.NewIdToken(parentText)

info, err := types.NewIdTagInfo(types.IdTagInfoFields{
    ExpiryDate:  &expiryDate,
    ParentIdTag: &parentIdTag,
    Status:      types.AuthorizationStatusAccepted,
})
// handle err

conf, err := NewAuthorizeConf(info)
```

### Example: BootNotification.req struct

Shows how types compose into a full OCPP message with required and optional
fields:

```go
import types "github.com/evcorehq/ocpp16types"

// BootNotificationReq is an OCPP 1.6 BootNotification.req message
// (section 6.3).
type BootNotificationReq struct {
    ChargePointVendor       types.CiString20Type
    ChargePointModel        types.CiString20Type
    ChargePointSerialNumber *types.CiString25Type // optional
    ChargeBoxSerialNumber   *types.CiString25Type // optional
    FirmwareVersion         *types.CiString50Type // optional
    Iccid                   *types.CiString20Type // optional
    Imsi                    *types.CiString20Type // optional
    MeterType               *types.CiString25Type // optional
    MeterSerialNumber       *types.CiString25Type // optional
}
```

The code in the Usage section is compiled and run by the Example tests in
[`example_readme_test.go`](example_readme_test.go). If you change a code block
here, change that file too.

## Design Principles

- **Printable ASCII strings (section 2.2).** The spec defines both `CiString`
  and `String` as "Only printable ASCII allowed". Every CiString type and every
  `String` field (`SampledValue.value`) rejects any character outside 32–126,
  including control characters and non-ASCII UTF-8. Section 2.2 is in chapter 2,
  which section 2.1 leaves out of the normative sections; the package checks the
  rule because section 2.2 is the only definition of `CiString` and `String`.
- **Case-insensitive comparison (sections 2.2 and 7.28).** A `CiString` is a
  "Case Insensitive String" and an `IdToken` "is a case insensitive string".
  Every CiString type and `IdToken` has an `Equal` method that ignores the case
  of the letters A–Z and a–z. `Value()` and `String()` keep the case as
  received. Use `Equal`, not `==`, to compare values: `==` is case-sensitive. A
  Go map key compares like `==`, so for a map keyed by idTag that ignores case,
  use `strings.ToLower(token.String())` as the key.
- **Validation at construction time.** Every type is validated by its
  constructor: `New<Type>` for the primitive types and classes, and
  `Parse<Type>` for the enumerations. A nil error means the value passed every
  rule of its chapter 7 section that the package checks. Rules that the spec
  states for a message (chapter 6), such as `connectorId` >= 0, are checked by
  the message library, not here. A constructor returns an error only when the
  spec gives it a rule to check: `NewIdToken` (7.28) and `NewKeyValue` (7.29)
  take values that are already checked and add no rule of their own, so they
  return no error.
- **One error layout in the godoc.** The godoc of every `New*` and `Parse*`
  function that returns an error has a sentence that starts "It returns",
  followed by a list of the rules it checks, each with its spec section and the
  sentinel error (`ErrInvalidValue` or `ErrEmptyValue`). Notes, such as the
  canonical form or the size of the input, follow the list.
- **Comparing values with `==`.** `==` is correct for `Integer`, `Decimal`,
  `DateTime` and every enumeration. `Decimal` and `DateTime` store one canonical
  form, so `"8.10"` and `"8.1"` are `==`, and so are
  `"2024-01-15T15:30:00+05:00"` and `"2024-01-15T10:30:00Z"`. On a CiString type
  and `IdToken`, `==` is case-sensitive: use `Equal`. Do not use `==` on a
  class. `IdTagInfo`, `AuthorizationData`, `KeyValue`, `SampledValue` and
  `ChargingSchedulePeriod` keep each optional field as a pointer to a private
  copy, so two values with the same fields are not `==` when an optional field
  is set. `MeterValue`, `ChargingSchedule` and `ChargingProfile` hold a list, so
  `==` does not compile. Compare the accessors one by one instead.
- **Optional fields.** A field with cardinality 0..1 is a pointer in the
  `<Class>Fields` struct, and its accessor returns a pointer to a copy, or nil
  when the field is absent. Check for nil before you read the value (see
  [Reading Optional Fields](#reading-optional-fields)).
- **Zero values.** A value that no constructor built is the Go zero value, such
  as `types.IdTagInfo{}`. Four zero values break the spec, because a required
  field has no value: `IdTagInfo` (status, 7.27), `MeterValue` (sampledValue,
  7.33), `ChargingSchedule` (chargingRateUnit and chargingSchedulePeriod, 7.13)
  and `ChargingProfile` (chargingProfilePurpose, chargingProfileKind and
  chargingSchedule, 7.8). Always build these types with their constructor. The
  zero value of every other struct type is a valid value under the spec, for
  example an empty `CiString20Type` (7.15) or the `Integer` 0. The zero value of
  an enumeration is the empty string, which is not a value of any enumeration:
  `IsValid()` returns false, so use `Parse<Type>` or a named constant. No method
  panics on a zero value. The zero `DateTime` is the valid value
  `0001-01-01T00:00:00Z`, so a required `dateTime` field that you do not set,
  such as `MeterValueFields.Timestamp`, passes validation with that value:
  always set it. To detect a zero class that another part of your code passed
  in, check a required field: `!info.Status().IsValid()`,
  `len(meterValue.SampledValue()) == 0`,
  `!schedule.ChargingRateUnit().IsValid()` or
  `!profile.ChargingProfileKind().IsValid()`.
- **Exact enumeration values.** Each enumeration has a `Parse<Type>` function
  that accepts only the case-sensitive spelling of a value in the spec, such as
  `"kWh"` for `UnitOfMeasure` (7.45). Use it for values that arrive from the
  other party, instead of a plain conversion such as `types.UnitOfMeasure(s)`,
  which accepts any string.
- **`Value()` returns the spec type.** A primitive spec type returns a Go value:
  `string` for each CiString type, `int32` for `Integer` and `time.Time` for
  `DateTime`. `IdToken` returns `CiString20Type`, its field type in section
  7.28, so the value keeps its type guarantee and its case-insensitive `Equal`.
  On the classes `KeyValue` (7.29) and `SampledValue` (7.43), `Value()` is the
  accessor of the spec field `value`, like every other field accessor.
  `NewIdToken` takes a `CiString20Type` for the same reason. `Decimal` has no
  `Value()`, because the field type `decimal` has no exact Go type: `String()`
  returns the exact value and `Float64()` converts it.
- **Immutability.** All struct fields are unexported and accessed via value
  receivers. Constructors defensively copy pointers and slices.
- **No size limits the spec does not state.** The spec gives no maximum length
  for the lists `chargingSchedulePeriod` (7.13) and `sampledValue` (7.33), or
  for `SampledValue.value` (7.43), so the constructors accept input of any size.
  They check every entry and return one error for each rule that fails, so time,
  memory and the number of errors grow with the input. Limits such as the
  configuration key `ChargingScheduleMaxPeriods` (9.4.3) are Charge Point
  settings, not type rules, and the package does not check them. Limit the size
  of untrusted input before you call a constructor, for example in the transport
  layer.
- **List getters return a copy.** `ChargingSchedule.ChargingSchedulePeriod()`
  and `MeterValue.SampledValue()` copy the whole list on each call. Call them
  once and keep the result. Calling one for each index in a loop costs time in
  proportion to the square of the list length.
- **Concurrency.** Values are immutable after construction: fields are
  unexported, methods have value receivers and accessors return copies. A value
  is safe for concurrent use by multiple goroutines.
- **Report, do not decide.** The package checks the chapter 7 rules and returns
  one error for each rule the input breaks. It never panics, logs, exits or
  retries. Your application decides what to do with the error. Two types store a
  canonical form of the input instead of its text: `DateTime` stores the same
  point in time in UTC, and `Decimal` stores the same number without a plus sign
  or redundant zeros (`"+08.10"` becomes `"8.1"`). `Decimal.Float64` returns an
  error when the value does not fit a float64.
- **Errors that cite the spec.** Every validation failure is a
  `*ValidationError` that names the field, the OCPP type, the rejected value,
  the rule and the spec section. The error text leaves out the rejected value,
  so idTags do not reach your logs by default. It wraps `ErrInvalidValue` or
  `ErrEmptyValue`, so `errors.Is()` still works.
- **Spec spelling for names.** Go names use the spelling of the OCPP 1.6 spec,
  even where Go style would write `ID`. For example: `IdToken` (7.28),
  `IdTagInfo` (7.27), `IdTag()`, `ParentIdTag()`, `TransactionId()` and
  `ChargingProfileId()`. A name you read in the spec is the name you type in Go.
  See [CONTRIBUTING.md](CONTRIBUTING.md#naming).
- **Godoc in the spec's words.** Every type, constructor and enumeration value
  cites its OCPP 1.6 Edition 2 section and quotes the spec text, for example
  `Spec: OCPP 1.6 Edition 2, section 7.13 ChargingSchedule.` Each constructor
  lists the spec rules it checks and the section of each rule. Run `go doc` on
  any type to read the spec next to the code.
- **`fmt.Stringer` on every value.** Every primitive type, enumeration and class
  implements `fmt.Stringer`, checked by compile-time interface assertions.
  `ValidationError` implements `error`, and the `<Class>Fields` structs are
  inputs with no `String` method.

## Spec Coverage

The package covers every type of chapter 7.

### Value Types

| Type | Section | Description | Constraints |
|------|---------|-------------|-------------|
| `CiString20Type` | 7.15 | Case-insensitive string; compare with `Equal` | Printable ASCII, max 20 chars, can be empty |
| `CiString25Type` | 7.16 | Case-insensitive string; compare with `Equal` | Printable ASCII, max 25 chars, can be empty |
| `CiString50Type` | 7.17 | Case-insensitive string; compare with `Equal` | Printable ASCII, max 50 chars, can be empty |
| `CiString255Type` | 7.18 | Case-insensitive string; compare with `Equal` | Printable ASCII, max 255 chars, can be empty |
| `CiString500Type` | 7.19 | Case-insensitive string; compare with `Equal` | Printable ASCII, max 500 chars, can be empty |
| `IdToken` | 7.28 | Identifier for authorization, such as an RFID token. Section 7.28 labels it "Type", not "Class": it holds one `CiString20Type`. Build it with `NewIdToken(CiString20Type)`; compare with `Equal` (case-insensitive, 7.28) | Same as `CiString20Type`; `NewIdToken` adds no rule |
| `DateTime` | 3.14, 3.15 | RFC 3339 timestamp, the ISO 8601 profile of the official JSON schemas (package policy: section 3.15 names no profile); from a `time.Time` use `NewDateTime(t.UTC().Format(time.RFC3339Nano))`; without `UTC()`, an offset with seconds (old local mean times) is cut to minutes and the point in time moves. A year before 0000 or after 9999 in UTC is rejected (package limit: `String` writes a four-digit year) | Exact shape `YYYY-MM-DDThh:mm:ss[.fraction]` then `Z` or `±hh:mm`, every field with its full digits, dot before the fraction. `t` and `z` can be lower case (RFC 3339 section 5.6). Any time zone offset (3.15); stored and printed in UTC. A leap second (`23:59:60` in UTC) is rejected: `time.Time` cannot hold it (package limit, not a spec rule, with an empty `Section`). Second 60 at any other UTC time, such as `2016-12-31T23:59:60+01:00` (22:59:60 UTC), is out of range (section 3.15). An input with any field out of range always gets the section 3.15 error, before a package limit is checked. Fraction digits after the 9th must be `0` |
| `Decimal` | 7.13, 7.14 (field type) | Exact base-10 number for the field type `decimal` (`limit`, `minChargingRate`) | Decimal notation, no NaN or infinity; no precision rule of its own. `Float64` returns an error when the value is outside the float64 range |
| `Integer` | 7.8, 7.13, 7.14 (field type) | OCPP `integer`, signed 32-bit (`int32`) | -2147483648 to 2147483647. Field rules such as `stackLevel` >= 0 (7.8) are checked on the field. |

### Enumeration Types

| Type | Section | Values |
|------|---------|--------|
| `AuthorizationStatus` | 7.2 | Accepted, Blocked, Expired, Invalid, ConcurrentTx |
| `AvailabilityStatus` | 7.3 | Accepted, Rejected, Scheduled |
| `AvailabilityType` | 7.4 | Inoperative, Operative |
| `CancelReservationStatus` | 7.5 | Accepted, Rejected |
| `ChargePointErrorCode` | 7.6 | ConnectorLockFailure, EVCommunicationError, GroundFailure, … (16 values) |
| `ChargePointStatus` | 7.7 | Available, Preparing, Charging, SuspendedEVSE, SuspendedEV, Finishing, Reserved, Unavailable, Faulted |
| `ChargingProfileKindType` | 7.9 | Absolute, Recurring, Relative |
| `ChargingProfilePurposeType` | 7.10 | ChargePointMaxProfile, TxDefaultProfile, TxProfile |
| `ChargingProfileStatus` | 7.11 | Accepted, Rejected, NotSupported |
| `ChargingRateUnitType` | 7.12 | W, A |
| `ClearCacheStatus` | 7.20 | Accepted, Rejected |
| `ClearChargingProfileStatus` | 7.21 | Accepted, Unknown |
| `ConfigurationStatus` | 7.22 | Accepted, Rejected, RebootRequired, NotSupported |
| `DataTransferStatus` | 7.23 | Accepted, Rejected, UnknownMessageId, UnknownVendorId |
| `DiagnosticsStatus` | 7.24 | Idle, Uploaded, UploadFailed, Uploading |
| `FirmwareStatus` | 7.25 | Downloaded, DownloadFailed, Downloading, Idle, InstallationFailed, Installing, Installed |
| `GetCompositeScheduleStatus` | 7.26 | Accepted, Rejected |
| `Location` | 7.30 | Body, Cable, EV, Inlet, Outlet |
| `Measurand` | 7.31 | Current.Export, Current.Import, Current.Offered, Energy.Active.Export.Register, … (22 values) |
| `MessageTrigger` | 7.32 | BootNotification, DiagnosticsStatusNotification, FirmwareStatusNotification, Heartbeat, MeterValues, StatusNotification |
| `Phase` | 7.34 | L1, L2, L3, N, L1-N, L2-N, L3-N, L1-L2, L2-L3, L3-L1 |
| `ReadingContext` | 7.35 | Interruption.Begin, Interruption.End, Other, Sample.Clock, Sample.Periodic, Transaction.Begin, Transaction.End, Trigger |
| `Reason` (stop reason) | 7.36 | DeAuthorized, EmergencyStop, EVDisconnected, HardReset, Local, Other, PowerLoss, Reboot, Remote, SoftReset, UnlockCommand |
| `RecurrencyKindType` | 7.37 | Daily, Weekly |
| `RegistrationStatus` | 7.38 | Accepted, Pending, Rejected |
| `RemoteStartStopStatus` | 7.39 | Accepted, Rejected (one type for RemoteStartTransaction.conf and RemoteStopTransaction.conf) |
| `ReservationStatus` | 7.40 | Accepted, Faulted, Occupied, Rejected, Unavailable |
| `ResetStatus` | 7.41 | Accepted, Rejected |
| `ResetType` | 7.42 | Hard, Soft |
| `TriggerMessageStatus` | 7.44 | Accepted, Rejected, NotImplemented |
| `UnitOfMeasure` | 7.45 | Wh, kWh, varh, kvarh, W, kW, VA, kVA, var, kvar, A, V, Celsius, Fahrenheit, K, Percent |
| `UnlockStatus` | 7.46 | Unlocked, UnlockFailed, NotSupported |
| `UpdateStatus` | 7.47 | Accepted, Failed, NotSupported, VersionMismatch |
| `UpdateType` | 7.48 | Differential, Full |
| `ValueFormat` | 7.49 | Raw, SignedData |

All 35 enumerations follow one pattern, so what you learn from one applies to
all: a string type, one typed constant for each value in its spec section (the
godoc of each constant quotes the spec text), an `IsValid() bool` method, a
`String() string` method and a `Parse<Type>(string)` function.

Every constant is the full type name followed by the spec value, for example
`ChargingProfileKindTypeAbsolute`, `ChargingRateUnitTypeW` and
`AuthorizationStatusAccepted`.

Each enumeration also has a `Parse<Type>(string)` function, for example
`ParseChargePointStatus`. It accepts only the exact spelling of a value in the
spec section of the type. The match is case-sensitive and the input is not
trimmed, so `"Accepted"` is an `AuthorizationStatus` and `"accepted"` or `"
Accepted"` is not. Any other input returns a `*ValidationError` that names the
type and its section. The empty string wraps `ErrEmptyValue`; any other text
that is not a value wraps `ErrInvalidValue`.

### Classes

| Type | Section | Description | Pattern |
|------|---------|-------------|---------|
| `IdTagInfo` | 7.27 | Authorization info (status + optional expiry/parent) | `NewIdTagInfo(IdTagInfoFields)` |
| `SampledValue` | 7.43 | Single meter value sample with optional context metadata (7.43). `value` is a `String`: printable ASCII only (2.2), no length limit, and may be empty. | `NewSampledValue(SampledValueFields)` |
| `MeterValue` | 7.33 | Timestamped meter reading containing sampled values | `NewMeterValue(MeterValueFields)` |
| `ChargingSchedulePeriod` | 7.14 | Single period within a charging schedule; `limit` accepts at most one digit fraction (7.14) | `NewChargingSchedulePeriod(...Fields)` |
| `ChargingSchedule` | 7.13 | Full schedule with rate unit and periods. The first period SHALL start at 0, and `minChargingRate` accepts at most one digit fraction (section 7.13) | `NewChargingSchedule(...Fields)` |
| `ChargingProfile` | 7.8 | Complete charging profile with nested schedule. Checks the linked-field rules of section 7.8: `transactionId` only with `TxProfile`, `recurrencyKind` only with `Recurring` (errata 3.56). These two rules run only when the purpose or the kind holds a value of its enumeration, and not for an empty `recurrencyKind`: an empty or unknown value gets one error only | `NewChargingProfile(...Fields)` |
| `AuthorizationData` | 7.1 | Entry of the Local Authorization List, sent in SendLocalList.req (not an Authorization Cache entry) | `NewAuthorizationData(...Fields)` |
| `KeyValue` | 7.29 | Configuration key–value pair | `NewKeyValue(KeyValueFields)` |

Every class has one constructor, `New<Class>(<Class>Fields)`. The fields are
values that are already validated: an `Integer`, a `DateTime`, a `Decimal`, an
enumeration value or another class, such as a `ChargingSchedule`, a
`[]SampledValue` or an `IdTagInfo`. Build each field with its own constructor
(`NewInteger`, `NewDateTime`, `NewDecimal`, `Parse<Type>`, the CiString
constructors), then the class. The class constructor checks the rules that its
section adds, such as "transactionId only with TxProfile" (7.8). It also checks
enumeration fields with `IsValid`, because a typed value can hold any string.

`String()` on a class is for debugging. It lists each field that is set, in spec
order, under its spec field name, for example
`ChargingSchedulePeriod{startPeriod: 0, limit: 16}`. A list shows only its
length. The format may change between releases; do not parse it.

The package does not parse a whole message from raw text. Converting wire data,
such as JSON, into these types is the work of the transport library (OCPP-J).

The package holds only the types of chapter 7 of the OCPP 1.6 specification. A
message field that chapter 6 defines as a plain `integer`, such as `listVersion`
in `GetLocalListVersion.conf` and `SendLocalList.req`, is not a chapter 7 type.
The message package, such as `ocpp16messages`, defines its own type and rules
for that field.

### Security Whitepaper

The package also covers section 6 (Datatypes) of the OCPP 1.6 Security
Whitepaper, "Improved security for OCPP 1.6-J", Edition 4. A section number in
this table is a section of the whitepaper.

| Type | Section | Description | Constraints |
|------|---------|-------------|-------------|
| `CiString40Type` | 6.5 | "Generic case insensitive string of 40 characters."; compare with `Equal` | Printable ASCII (OCPP 1.6 section 2.2), max 40 chars, can be empty |
| `CiString128Type` | 6.6 | "Generic case insensitive string of 128 characters."; compare with `Equal` | Printable ASCII (OCPP 1.6 section 2.2), max 128 chars, can be empty |

The 14 whitepaper enumerations follow the same pattern as the OCPP 1.6
enumerations: typed constants, `IsValid`, `String` and `Parse<Type>`. A
`Parse<Type>` error has the `Section` `Security 6.N`. Three of them sit next to
an OCPP 1.6 enumeration with other values: `FirmwareStatusEnumType` and
`FirmwareStatus`, `MessageTriggerEnumType` and `MessageTrigger`,
`TriggerMessageStatusEnumType` and `TriggerMessageStatus`.

| Type | Section | Values |
|------|---------|--------|
| `CertificateSignedStatusEnumType` | 6.2 | Accepted, Rejected |
| `CertificateStatusEnumType` | 6.3 | Accepted, Failed, Rejected |
| `CertificateUseEnumType` | 6.4 | CentralSystemRootCertificate, ManufacturerRootCertificate |
| `DeleteCertificateStatusEnumType` | 6.7 | Accepted, Failed, NotFound |
| `FirmwareStatusEnumType` | 6.8 | Downloaded, DownloadFailed, Downloading, DownloadScheduled, DownloadPaused, Idle, InstallationFailed, Installing, Installed, InstallRebooting, InstallScheduled, InstallVerificationFailed, InvalidSignature, SignatureVerified |
| `GenericStatusEnumType` | 6.10 | Accepted, Rejected |
| `GetInstalledCertificateStatusEnumType` | 6.11 | Accepted, NotFound |
| `HashAlgorithmEnumType` | 6.12 | SHA256, SHA384, SHA512 |
| `LogEnumType` | 6.13 | DiagnosticsLog, SecurityLog |
| `LogStatusEnumType` | 6.15 | Accepted, Rejected, AcceptedCanceled |
| `MessageTriggerEnumType` | 6.16 | BootNotification, LogStatusNotification, FirmwareStatusNotification, Heartbeat, MeterValues, SignChargePointCertificate, StatusNotification |
| `TriggerMessageStatusEnumType` | 6.17 | Accepted, Rejected, NotImplemented |
| `UpdateFirmwareStatusEnumType` | 6.18 | Accepted, Rejected, AcceptedCanceled, InvalidCertificate, RevokedCertificate |
| `UploadLogStatusEnumType` | 6.19 | BadMessage, Idle, NotSupportedOperation, PermissionDenied, Uploaded, UploadFailure, Uploading |

The three whitepaper classes follow the same pattern as the OCPP 1.6 classes:
`New<Class>(<Class>Fields)`, unexported fields, accessors, and an error that
joins one `ValidationError` for each failing rule. A field of field type
`string[0..N]` is a Go `string`; its constructor checks the maximum length in
characters, with the Type `string` and the field type as Rule, such as
`string[0..512]`. The whitepaper does not define `string`, so the value must
also be printable ASCII (OCPP 1.6 section 2.2). A field that holds a PEM
encoded certificate (`signingCertificate`) also accepts the line breaks CR
and LF, because requirement A00.FR.507 makes certificates PEM text.

| Type | Section | Description | Rules checked |
|------|---------|-------------|---------------|
| `CertificateHashDataType` | 6.1 | Identifies a certificate by its issuer hashes and serial number. Used by DeleteCertificate.req and GetInstalledCertificateIds.conf | `hashAlgorithm` required; `issuerNameHash` and `issuerKeyHash` in hexbinary format (hex digits, two per byte); `serialNumber` hexadecimal without leading zeroes |
| `FirmwareType` | 6.9 | The firmware of a SignedUpdateFirmware.req | `location` string[0..512], `signingCertificate` string[0..5500], `signature` string[0..800] |
| `LogParametersType` | 6.14 | The log of a GetLog.req and where to upload it | `remoteLocation` string[0..512] |

## Development

### Commands

The `Makefile` is the same in `ocpp16types` and `ocpp16messages`.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test               # Coverage run of every level, then the fuzzers
make check              # Lint, unit and functional tests, build: what CI checks
make test-unit          # Unit tests only (*_test.go)
make test-functional    # Functional tests only (*_functional_test.go)
make test-race          # Every level with the race detector
make test-coverage      # Every level under -race, each package held to its floor
make test-coverage-html # HTML coverage report, in reports/coverage.html
make test-example       # Example tests (the godoc examples)
make test-fuzz          # Each fuzz target for FUZZ_TIME (default 5s)
make test-bench         # Benchmarks, in reports/bench.txt
make lint               # golangci-lint, go vet (also GOARCH=386), test levels
make lint-md            # markdownlint on every Markdown file
make format             # gci, gofumpt, golines and gofmt
make api-diff           # Exported API changes compared with origin/main
make release-check      # Exported API changes since the latest release
make pkgsite            # Local documentation server on port 8080
```

### Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. The test level of a file
comes from its name and its build constraint:

- Unit tests: `*_test.go`, with `//go:build !functional && !integration`.
  Runnable examples, fuzz targets and benchmarks are unit tests.
- Functional tests: `*_functional_test.go`, with
  `//go:build !unit && !integration`. Here they read source or `testdata`
  files from disk.

Fuzz targets and benchmarks sit beside the code they test. Plain
`go test ./...` runs every level, and each fuzz target over its seeds and
over the crashers saved in `testdata/fuzz/`. `make test-fuzz` fuzzes each
target for `FUZZ_TIME`; `make test-bench` runs the benchmarks.

CI runs every level once under the race detector, holds each package to
90% statement coverage, and checks the level of each test file. The
Weekly workflow fuzzes and benchmarks.

### CI

GitHub Actions runs these workflows. They are the same in `ocpp16types` and
`ocpp16messages`, except for the module name.

| Workflow | When it runs |
|---|---|
| CI | Every pull request to `main` and every push to `main` |
| Dependency Review | Every pull request |
| Weekly Security (`govulncheck`, `go mod verify`) | Every pull request, every push to `main`, Sundays 06:00 UTC |
| Weekly (tests on Linux, macOS and Windows; fuzz and benchmarks) | Every push to `main`, Sundays 06:00 UTC, on demand |
| Go Report Card | Every tag |
| Release | Every pushed `v*` tag |

The CI workflow has these jobs:

1. Module hygiene: `go mod verify`, and `go mod tidy` must change nothing.
2. Test, with two Go versions: `oldstable` (the `go.mod` minimum) and `stable`.
   Every test level once under the race detector, each package held to its
   coverage floor (`make test-coverage`); Codecov upload on `stable`. Codecov
   requires 100% coverage of the project and of each patch.
3. `golangci-lint` v2.15.0. It runs staticcheck.
4. `go vet`, then again with `GOARCH=386`, so the code also compiles where `int`
   has 32 bits. Then the test-levels check (`make lint-levels`).
5. Docs smoke: the example tests and markdownlint.
6. API diff: compares the exported API with the base commit, using `apidiff`. An
   incompatible change fails the job unless a commit declares it breaking
   (`type!:` or a `BREAKING CHANGE:` footer).
7. Required checks: passes only when every job above passes.

A new push to a pull request cancels the runs that are still in progress for
the older commit. Runs on `main` are never cancelled. Every action is pinned
to a commit SHA, and golangci-lint and apidiff are pinned to fixed versions.

### Project Structure

```text
ocpp16types/
├── *.go                  # One file per type (source + _test.go)
├── doc.go                # Package-level godoc
├── enum.go               # Shared Parse<Type> logic for enumerations
├── errors.go             # ValidationError and sentinel errors
├── docs/testing.md       # Testing policy
├── docs/testing.md       # Testing policy
├── .github/workflows/    # CI configuration
├── scripts/              # CI helper scripts
├── Makefile              # Build, test, lint, format targets
├── golangci.yml          # Linter configuration
├── codecov.yml           # Coverage thresholds
├── CHANGELOG.md          # Changes in each release
├── CONTRIBUTING.md       # Contribution guidelines
├── CLA.md                # Contributor License Agreement
└── LICENSE               # MIT
```

## Documentation

The godoc is the main documentation. Read it on
[pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16types), or run a
local pkgsite server with `make pkgsite` and open
`http://localhost:8080/github.com/evcorehq/ocpp16types`.

## Security

Report a vulnerability in private, with [GitHub private vulnerability
reporting](https://github.com/evcorehq/ocpp16types/security). Do not open a
public issue for it.

The package checks every value when it is built, and its values are
immutable. It never panics, logs or exits: a constructor reports each rule
that the input breaks as an error, and your application decides what to do.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.
[AGENTS.md](AGENTS.md) lists the tools, the commands and the rules of the
project, for people and coding agents.

## Changelog

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release, with the
breaking changes and how to upgrade.

## License

[MIT](LICENSE). Copyright (c) 2026 Alexis Sánchez.

Contributions are accepted under the
[Contributor License Agreement](CLA.md).
