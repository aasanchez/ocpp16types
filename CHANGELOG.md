# Changelog

This file lists the changes in each release of `ocpp16types`. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the
version numbers follow [Semantic Versioning](https://semver.org/). Before
v1.0.0, a minor version (v0.x.0) can break the API.

Every pull request that changes the public API or a validation rule adds a
line to the `Unreleased` section, under the heading that fits. A line names the
type or function, says what changed, and cites the OCPP 1.6 Edition 2 section.

## [Unreleased]

These changes are planned for v0.2.0. The version is not tagged yet. Most of
them make the package follow the OCPP 1.6 Edition 2 spec and its errata v4.0
more closely, and many of them break code written for v0.1.0.

### Upgrading from v0.1.0

1. Set `go 1.26` or later in your `go.mod`.
2. Rename the identifiers in the "Renamed" list below. There are no aliases
   for the old names.
3. Replace the removed bare constants with the typed constants, for example
   `UpdateStatusAccepted` for `Accepted`.
4. Update the code that reads `Integer.Value()`,
   `ChargingSchedulePeriod.Limit()`, `ChargingSchedule.MinChargingRate()`,
   `ChargingSchedule.ChargingRateUnit()` and `SampledValue.Value()`. Their
   return types changed (see "Changed signatures").
5. Check errors with `errors.Is` and `errors.As` (or `ValidationErrors`), not
   with the error text. The text has a new format.
6. Build each class from validated values: build every field with its own
   constructor, then call `New<Class>(<Class>Fields)`. See "Changed
   signatures".
7. Read "Changed behaviour". Some input that v0.1.0 rejected is now valid, and
   some input that v0.1.0 accepted is now rejected.

### Removed

- `ListVersionNumber`, `NewListVersionNumber`, `ListVersionEmpty` and
  `ListVersionUnsupported`. `listVersion` is a field of the chapter 6 messages
  `GetLocalListVersion.conf` and `SendLocalList.req`, not a chapter 7 type. The
  message package, such as `ocpp16messages`, defines it.
- The bare constants `Accepted`, `Failed`, `NotSupported`, `VersionMismatch`,
  `Differential`, `Full`, `Hard` and `Soft`. Use the typed constants, for
  example `UpdateStatusAccepted`, `UpdateTypeFull` and `ResetTypeHard`.
- The test format constants `ErrorExpectedError`, `ErrorFieldFormat`,
  `ErrorIsValidFalse`, `ErrorIsValidTrue`, `ErrorMethodMismatch`,
  `ErrorMismatch`, `ErrorMismatchValue`, `ErrorUnexpectedError`,
  `ErrorWantContains`, `ErrorWantNil`, `ErrorWantNonNil` and `ErrorWrapping`.
  They were test helpers, not part of the OCPP types.
- The raw input structs `AuthorizationDataInput`, `IdTagInfoInput`,
  `ChargingProfileInput`, `ChargingScheduleInput`,
  `ChargingSchedulePeriodInput`, `KeyValueInput`, `MeterValueInput` and
  `SampledValueInput`. Converting wire data, such as JSON, into the types is
  the work of the transport library (OCPP-J).
- `CiString20Max`, `CiString25Max`, `CiString50Max`, `CiString255Max` and
  `CiString500Max`. The maximum length is the number in the type name
  (7.15-7.19), and no other type exports its limits.
- `IdTagInfo.WithExpiryDate` and `IdTagInfo.WithParentIdTag`. Set
  `ExpiryDate` and `ParentIdTag` in `IdTagInfoFields` (7.27).

### Renamed

The new names use the spelling of the spec.

- `ChargingRateUnit`, `ChargingRateUnitWatts` and `ChargingRateUnitAmperes`
  are now `ChargingRateUnitType`, `ChargingRateUnitTypeW` and
  `ChargingRateUnitTypeA` (7.12).
- `RemoteStartTransactionStatus` and `RemoteStopTransactionStatus`, with
  their constants, are now one type: `RemoteStartStopStatus`, with
  `RemoteStartStopStatusAccepted` and `RemoteStartStopStatusRejected` (7.39).
- `DataTransferStatusUnknownVendor` with the value `"UnknownVendor"` is now
  `DataTransferStatusUnknownVendorId` with the value `"UnknownVendorId"`
  (7.23).
- The `ErrCode...` constants are now `ChargePointErrorCode...`, for example
  `ErrCodeNoError` is now `ChargePointErrorCodeNoError` (7.6).
- The `Unit...` constants are now `UnitOfMeasure...`, for example `UnitKWh`
  is now `UnitOfMeasureKWh` (7.45).
- `ChargePointMaxProfile`, `TxDefaultProfile` and `TxProfile` are now
  `ChargingProfilePurposeTypeChargePointMaxProfile`,
  `ChargingProfilePurposeTypeTxDefaultProfile` and
  `ChargingProfilePurposeTypeTxProfile` (7.10).
- `ChargingProfileKindAbsolute`, `ChargingProfileKindRecurring` and
  `ChargingProfileKindRelative` are now `ChargingProfileKindTypeAbsolute`,
  `ChargingProfileKindTypeRecurring` and `ChargingProfileKindTypeRelative`
  (7.9).
- `RecurrencyKindDaily` and `RecurrencyKindWeekly` are now
  `RecurrencyKindTypeDaily` and `RecurrencyKindTypeWeekly` (7.37).
- Every enumeration constant is now the full type name followed by the spec
  value, as in `ChargingRateUnitTypeW`. The three renames above complete
  this rule.

### Changed signatures

- `Integer.Value()` returns `int32`, not `uint16`.
- `ChargingSchedulePeriod.Limit()` returns `Decimal`, not `float64`.
- `ChargingSchedule.MinChargingRate()` returns `*Decimal`, not `*float64`.
- `ChargingSchedule.ChargingRateUnit()` returns `ChargingRateUnitType`, not
  `ChargingRateUnit`.
- `SampledValue.Value()` returns `string`, not `CiString500Type`.
- Every class constructor takes a struct of validated values:
  `NewAuthorizationData(AuthorizationDataFields)` (7.1),
  `NewChargingProfile(ChargingProfileFields)` (7.8),
  `NewChargingSchedule(ChargingScheduleFields)` (7.13),
  `NewChargingSchedulePeriod(ChargingSchedulePeriodFields)` (7.14),
  `NewIdTagInfo(IdTagInfoFields)` (7.27), `NewKeyValue(KeyValueFields)`
  (7.29), `NewMeterValue(MeterValueFields)` (7.33) and
  `NewSampledValue(SampledValueFields)` (7.43). A class field takes the class
  value, for example a `ChargingSchedule`, a `[]SampledValue` or an
  `*IdTagInfo`. `limit` and `minChargingRate` take a `Decimal`: build it from
  the wire text with `NewDecimal`.
- `NewKeyValue` returns only a `KeyValue`, without an error. Section 7.29 adds
  no rule to the types of its fields.

### Changed behaviour

- **Go version.** The minimum Go version is 1.26. v0.1.0 needed Go 1.23.
- **Errors.** Every validation failure is a `*ValidationError` that wraps
  `ErrInvalidValue` or `ErrEmptyValue`. Its `Section` field names the spec
  section that states the rule. A
  constructor reports every failing rule, joined with `errors.Join`, not only
  the first. The error text has a new format. It never contains the rejected
  value, only its length in bytes.
- **Empty input.** One rule for every constructor and `Parse` function: an
  empty input where the spec does not allow an empty value wraps
  `ErrEmptyValue`, and any other wrong input wraps `ErrInvalidValue`.
  `NewDecimal("")`, every `Parse<Enum>("")` (sections 7.2 to 7.49) and an
  optional enumeration field of `SampledValue` (7.43) or `ChargingProfile`
  (7.8) that points to `""` now wrap `ErrEmptyValue`. Before this change they
  wrapped `ErrInvalidValue`. A CiString can still be empty (7.15 to 7.19).
  The `Rule` of that error reads "the empty string is not a value of the
  `<Type>` enumeration".
- **`Integer`.** Accepts the full signed 32-bit range, -2147483648 to
  2147483647. v0.1.0 accepted only 0 to 65535. Field rules, such as
  `stackLevel` >= 0 (7.8), are checked on the field.
- **`DateTime` (3.15).** Accepts any time zone offset from -23:59 to +23:59
  and stores the value in UTC. v0.1.0 rejected every offset other than UTC.
  The input must have the exact RFC 3339 shape
  `YYYY-MM-DDThh:mm:ss[.fraction]` then `Z` or `±hh:mm`: v0.1.0 accepted a
  one-digit field, such as `T1:30:00`, and a comma before the fraction. A
  leap second (`23:59:60`) is rejected, as in v0.1.0: `time.Time` cannot
  hold it, so this is a package limit, not a spec rule. Fraction digits
  after the 9th must be `0`; v0.1.0 cut them silently.
  The letters `t` and `z` can be lower case, as RFC 3339 section 5.6
  allows; `String` writes them in upper case.
- **CiString types (7.15 to 7.19, errata v4.0 items 3.58 to 3.62).** Accept an
  empty value. v0.1.0 returned `ErrEmptyValue`.
- **`SampledValue.value` (7.43, 2.2).** Is a `String`, not a `CiString500Type`.
  It can be empty and has no length limit, but every character must be
  printable ASCII (32 to 126).
- **`ChargingSchedulePeriod` (7.14).** `numberPhases` is no longer limited to
  1 to 3. A negative `limit` is accepted. `limit` must have at most one
  fraction digit. `limit` is a `Decimal` built from text, so it cannot hold
  NaN or infinity.
- **`ChargingSchedule` (7.13, errata v4.0 item 4.17).** The `startPeriod` of
  the first period must be 0. `minChargingRate` follows the same rules as
  `limit`.
- **`ChargingProfile` (7.8, errata v4.0 item 3.56).** `transactionId` is
  rejected unless the purpose is `TxProfile`. `recurrencyKind` is rejected
  unless the kind is `Recurring`.
- **Required enumeration fields.** An empty `status` (7.27),
  `chargingRateUnit` (7.13), `chargingProfilePurpose` or
  `chargingProfileKind` (7.8) wraps `ErrEmptyValue`. A value that is not in
  the enumeration wraps `ErrInvalidValue`.
- **`String()` on classes.** Every class prints its fields under their spec
  field names, in spec order, for example
  `ChargingSchedulePeriod{startPeriod: 0, limit: 16}`. v0.1.0 mixed Go names
  (`Status`) and short names (`Id`, `Purpose`, `RateUnit`, `Periods`).
  `ChargingProfile` now also prints its `chargingSchedule`. A list prints its
  length, as `[1 item]` or `[2 items]`. The format is for debugging and may
  change; do not parse it.
- **Class fields.** A class constructor checks a class field that no
  constructor built, such as `ChargingSchedule{}` or `&IdTagInfo{}`, and
  reports each failing rule with a path such as
  `chargingSchedule.chargingRateUnit`.
- **CiString length.** The length rule of the CiString types (7.15 to 7.19)
  counts characters, as the spec says, not bytes. Only non-ASCII input,
  which the printable ASCII rule (2.2) already rejects, is affected: for
  example, 20 times "é" now returns only the printable ASCII error, not also
  a length error.

- **Error text.** `Error()` follows the Go convention for error strings.
  It drops a leading "Required. " or "Optional. " and a final period from
  the rule, and starts it in lower case unless the first word is in
  capitals ("RFC", "SHALL"). For example, `... expressed in. (ChargingRateUnitType, ...)`
  becomes `... the unit of measure Limit is expressed in (ChargingRateUnitType, ...)`.
  `ValidationError.Rule` keeps the exact spec text.
- **DateTime errors.** Section 3.15 asks for ISO 8601 and names no profile.
  The package checks the RFC 3339 profile, which the official OCPP 1.6 JSON
  schemas use. This is a package policy, and the errors now say so: the
  `Rule` of every shape, range, offset and year error starts "RFC 3339
  date-time, the ISO 8601 profile of the OCPP 1.6 JSON schemas", and its
  `Section` is 3.15. Before, some of these errors had no section and others
  quoted the ISO 8601 sentence. A leap second and a fraction finer than a
  nanosecond stay package limits with no section.
- **`Rule` text.** `ValidationError.Rule` is the exact spec text, with any
  package note after it in square brackets. Seven Rules changed:
  the CiString length rule (7.15 to 7.19) now starts with a capital letter
  and ends with a period, the `stackLevel` rule is `integer >=0` (7.8), the
  `limit` rule ends with a period (7.14), and the `recurrencyKind` (errata
  v4.0 item 3.56), first `startPeriod` (errata v4.0 item 4.17),
  `chargingSchedulePeriod` (7.13) and `sampledValue` (7.33) rules put their
  note in square brackets, such as `[cardinality 1..*]`.
- **Package limits.** The four errors for a value that the spec allows but
  the package cannot hold (a leap second, a fraction finer than a
  nanosecond, an `int` outside the signed 32-bit range, and a value that
  `Decimal.Float64` cannot convert) have a `Rule` that starts with
  "package limit: " and an empty `Section`.

### Added

- `Decimal` and `NewDecimal` for the field type `decimal` (7.13, 7.14).
  `NewDecimal` takes the text of the value, so the rule "Accepts at most one
  digit fraction" sees every digit that was sent. There is no constructor
  from `float64`. `Decimal.Float64` returns an error when the value is
  outside the float64 range.
- A `Parse<Type>` function for each of the 35 enumerations, for example
  `ParseChargePointStatus`.
- `Equal` on `CiString20Type`, `CiString25Type`, `CiString50Type`,
  `CiString255Type`, `CiString500Type` and `IdToken`. It ignores the case of
  the letters, because section 2.2 defines CiString as a "Case Insensitive
  String" and section 7.28 says an IdToken "is a case insensitive string".
- `ValidationError` and `ValidationErrors`.

### Documentation

- Every godoc cites the OCPP 1.6 Edition 2 section.
- doc.go, README and the godoc of each class say where `==` is correct
  (`Integer`, `Decimal`, `DateTime`, enumerations) and where it is not
  (CiString types and `IdToken` compare case-sensitively; classes with a
  pointer or slice field). The package adds no `Equal` on classes.
- doc.go and README state when a constructor returns an error: only when the
  spec gives it a rule to check. `NewIdToken` (7.28) and `NewKeyValue` (7.29)
  return no error.
- Every `New*` and `Parse*` function documents its errors in one layout: a
  sentence that starts "It returns", then a list of the rules with their
  sections. `godoc_spec_test.go` checks it.
- The godoc of `NewIdTagInfo` and `NewAuthorizationData` now says that an
  empty status wraps `ErrEmptyValue` (7.27). It said `ErrInvalidValue`. The
  behaviour did not change.
- The constants of `ChargingProfilePurposeType`, `Location`, `Measurand`,
  `MessageTrigger`, `Phase`, `ReadingContext`, `UnitOfMeasure` and
  `ValueFormat` are now declared with their own type instead of a short
  alias, so `go doc` and pkg.go.dev list them under their type, like the
  other enumerations. The names and values did not change.
- doc.go, README and a new example (`ExampleIdTagInfo_ExpiryDate`) show how
  to read an optional field: check the accessor result for nil.
- `CHANGELOG.md` (this file).
- The rule for `Value()`: it returns the value in its spec type. For example,
  `IdToken.Value()` returns `CiString20Type`, the field type of section 7.28,
  and `NewIdToken` takes a `CiString20Type` for the same reason. On
  `KeyValue` (7.29) and `SampledValue` (7.43), `Value()` is the accessor of
  the spec field `value`.
- Parameter names follow one rule: `value` in the constructor of a field
  type (for example `NewDateTime(value string)` and
  `NewIdToken(value CiString20Type)`), `input` in `Parse<Type>` and
  `fields` in a class constructor. Receivers are one letter.
- `AGENTS.md` lists the tools, the commands and the rules of the project for
  people and coding agents. CONTRIBUTING.md pointed to it before it existed.
- The godoc of every class field accessor starts "X returns x (section N)"
  and says "a copy of" and "or nil if the field is absent" where they apply.
  `godoc_spec_test.go` checks it.
- doc.go, README and CONTRIBUTING say that `Decimal` has no `Value()`:
  `String()` returns the exact value and `Float64()` converts it.
- The `NewDecimal` godoc and `Rule` say that "5." and ".5" are decimal
  notation, as the code always accepted (the lexical form of `xs:decimal`).
- README: build a `DateTime` from a `time.Time` with
  `t.UTC().Format(time.RFC3339Nano)`. Without `UTC()`, an offset with
  seconds is cut to minutes and the point in time moves.
- `./tests_fuzz` builds only with the `fuzz` tag, so it is no longer a
  package of the module.
- Godoc uses doc links (`[Name]`, `[Type.Method]`, `[errors.Is]`), so
  pkg.go.dev links each name to its declaration. `godoc_links_test.go`
  checks that every link resolves.
- doc.go has `# Heading` sections (Primitive types, Enumerations, Classes,
  Names, Strings and case, Value methods, Comparing values, Errors, Zero
  values, Size of input, Concurrency, Spec citations), so pkg.go.dev shows a
  table of contents. A test checks that the headings exist.
- doc.go and README no longer say that a nil error makes a value
  "guaranteed to be spec-compliant" or that the package never "changes a
  value". They say that a nil error means the value passed the chapter 7
  rules that the package checks, and that `DateTime` and `Decimal` store a
  canonical form of the input.
- A package example (`Example`) shows the pattern of every type. The README
  examples are renamed by task, for example `Example_createCiString` instead
  of `Example_readmeCiString`.
- The `ChargePointStatus` constants are in spec order: `SuspendedEVSE`
  before `SuspendedEV` (7.7). The values did not change.
- The godoc quotes of `ChargePointStatusFaulted` (7.7) and
  `ChargingProfilePurposeTypeTxDefaultProfile` (7.10) now copy the spec
  text exactly. CONTRIBUTING says how to quote: exact text, and the spec's
  own quotation marks as single quotes.
- The godoc names the rules that the spec does not state, and that the
  package therefore does not check: `SampledValue.value` against its
  format (7.43), the order of the periods after the first and a negative
  duration (7.13), a negative startPeriod (7.14), startSchedule against the
  kind of profile and validFrom later than validTo (7.8). It also says that
  the 1..* rules come from the spec tables (the JSON schemas have no
  `minItems`) and that section 2.2 is outside the normative sections but is
  the only definition of CiString and String.
- `make lint` no longer runs staticcheck a second time: golangci-lint
  already runs it. AGENTS.md and README no longer list it as a separate
  tool.
- The godoc of `ErrInvalidValue`, `ValidationError` and doc.go, and the
  README, say that `ErrInvalidValue` also covers the four package limits.
- The tests compile and pass where `int` has 32 bits (`GOARCH=386`, `arm`,
  `mips`, `mipsle`). The test cases for an `int` outside the signed 32-bit
  range build only where `int` has 64 bits. CI and `make lint` run `go vet`
  with `GOARCH=386`.

## [0.1.0] - 2026-03-29

First tagged release.

[Unreleased]: https://github.com/aasanchez/ocpp16types/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/aasanchez/ocpp16types/releases/tag/v0.1.0
