# Changelog

This file lists the changes in each release of `ocpp16types`. The version
numbers follow [Semantic Versioning](https://semver.org/). From v1.0.0, the
exported API is stable: a change that breaks code written for v1 needs a new
major version, with the module path `github.com/evcorehq/ocpp16types/v2`.

From v1.0.0, each release groups its changes the [Conventional
Changelog](https://github.com/conventional-changelog/conventional-changelog)
way: breaking changes first, then features, bug fixes, documentation, and build
and CI. Each line links the pull request that made the change. The v0.1.0 entry
keeps its original form.

Every pull request that changes the public API or a validation rule adds a
line to the `Unreleased` section, under the heading that fits. A line names the
type or function, says what changed, cites the OCPP 1.6 Edition 2 section and
links the pull request.

## [Unreleased]

### Build System and CI

- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- Fix `scripts/release.sh`: it ran `make test-all`, a target that the
  testing policy removed, so every release stopped at the quality gates.
  It now runs `make check test`.
- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit or functional) set by its name and build
  constraint. Fuzz targets and benchmarks move from `tests_fuzz/` and
  `tests_benchmark/` to beside the code, without build tags, so plain
  `go test ./...` runs every fuzz seed. CI runs every level under `-race`,
  holds each package to 90% coverage and checks the level of each test file.
  New `make` targets: `check`, `test-unit`, `test-functional`,
  `test-coverage-html`, `lint-levels`. `make test-all` is gone; `make test`
  replaces it. No API change.
  ([#115](https://github.com/evcorehq/ocpp16types/pull/115))
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
  ([#117](https://github.com/evcorehq/ocpp16types/pull/117))

## [1.2.0](https://github.com/evcorehq/ocpp16types/compare/v1.1.0...v1.2.0) (2026-12-20)

v1.2.0 moves the module to the `evcorehq` GitHub organization. The API does
not change.

### ⚠ Module path change

- The module path is now `github.com/evcorehq/ocpp16types`. It was
  `github.com/aasanchez/ocpp16types`. To upgrade, replace the old path with
  the new one in your imports and run `go get
  github.com/evcorehq/ocpp16types@v1.2.0`. Versions up to v1.1.0 stay
  available at the old path. ([#114])

## [1.1.0](https://github.com/evcorehq/ocpp16types/compare/v1.0.1...v1.1.0) (2026-12-19)

v1.1.0 adds the datatypes of the OCPP 1.6 Security Whitepaper ("Improved
security for OCPP 1.6-J", Edition 4, section 6). The new names do not clash
with the OCPP 1.6 types, and the existing API does not change.

### Features

- `ValidationError` can cite the OCPP 1.6 Security Whitepaper ("Improved
  security for OCPP 1.6-J", Edition 4). The `Section` of a whitepaper rule
  starts with `Security`, for example `Security 6.9`, and `Error` prints
  `OCPP 1.6 Security section 6.9`. Sections without the prefix print as
  before. This prepares the whitepaper datatypes of section 6. ([#105])
- New `CiString40Type` and `CiString128Type`, with `NewCiString40Type`,
  `NewCiString128Type`, `Value`, `String` and `Equal`: the CiString types of
  the Security Whitepaper, sections 6.5 and 6.6. Same rules as the OCPP 1.6
  CiString types: printable ASCII (section 2.2) and a maximum length.
  ([#106])
- The 14 enumerations of the Security Whitepaper, section 6, each with typed
  constants, `IsValid`, `String` and `Parse<Type>`:
  `CertificateSignedStatusEnumType`, `CertificateStatusEnumType`,
  `CertificateUseEnumType`, `DeleteCertificateStatusEnumType`,
  `FirmwareStatusEnumType`, `GenericStatusEnumType`,
  `GetInstalledCertificateStatusEnumType`, `HashAlgorithmEnumType`,
  `LogEnumType`, `LogStatusEnumType`, `MessageTriggerEnumType`,
  `TriggerMessageStatusEnumType`, `UpdateFirmwareStatusEnumType` and
  `UploadLogStatusEnumType`. The names are the whitepaper names, so they do
  not clash with `FirmwareStatus`, `MessageTrigger` and
  `TriggerMessageStatus`. ([#107])
- The 3 classes of the Security Whitepaper, section 6, each with
  `New<Class>(<Class>Fields)`, accessors and `String`:
  `CertificateHashDataType` (6.1), `FirmwareType` (6.9) and
  `LogParametersType` (6.14). `NewCertificateHashDataType` checks that
  `hashAlgorithm` is set and valid, that `issuerNameHash` and `issuerKeyHash`
  are in hexbinary format, and that `serialNumber` is hexadecimal without
  leading zeroes. `NewFirmwareType` and `NewLogParametersType` check the
  maximum length of each `string[0..N]` field, in characters, and that it
  is printable ASCII (section 2.2). `signingCertificate`, a PEM
  certificate, also accepts CR and LF (requirement A00.FR.507). ([#108])

### Documentation

- `README.md`, `AGENTS.md` and `CONTRIBUTING.md` follow the same structure
  as in `ocpp16messages`. The README has the same badge set and sections:
  Overview (with the split of the spec between the OCPP 1.6 libraries),
  Requirements, Installation, Versioning, Usage, Design Principles, Spec
  Coverage, Development, Documentation, Security, Contributing, Changelog
  and License. `CONTRIBUTING.md` gains a "Lint configuration" and a
  "Code of Conduct" section.
- Every Markdown file passes markdownlint. New target `make lint-md`; the
  Docs smoke job of CI runs it. `.markdownlint.json` allows the same heading
  under different releases of `CHANGELOG.md`.
- `.gitignore` and `.vscode/settings.json` are the same files as in
  `ocpp16messages`.

### Build System and CI

- The `Makefile` is the same file as in `ocpp16messages`: the module path
  comes from `go.mod`. `make lint` now fails on a finding (before, `tee`
  hid the exit status) and runs `go vet` with every build tag;
  `make test-all` also runs the benchmarks; `make test-race` adds the
  `race` build tag. `LICENSE` names the holder as in `ocpp16messages`.
- The default branch is `main`, as in `ocpp16messages`. CI, Weekly
  Security, `make api-diff`, the codecov badge and the docs use `main`.
  GitHub redirects links to `master`.
- `golangci.yml` is now the shared configuration of `ocpp16messages`: every
  linter and every revive rule is on, lines are at most 80 columns, and the
  fuzz and bench files are linted. The code, tests and examples are changed
  to pass it; `make lint` now uses the same build tags as CI. The exported
  API does not change.
- CI has the same jobs as in `ocpp16messages`: module hygiene, test,
  race detector, golangci-lint, go vet, docs smoke, API diff and a
  "Required checks" job. The API diff job now fails on an incompatible
  change that no commit declares breaking; before, it only warned. The
  Weekly, Weekly Security and Go Report Card workflows are the same files
  as in `ocpp16messages`. Weekly also runs on every push to `main` and
  tests on Linux, macOS and Windows.
- Release tooling and repository files from `ocpp16messages`:
  `scripts/release.sh` and `scripts/release-notes.sh`, the Release workflow
  (checks that a tag is annotated and that `git tag -v` accepts its signature
  with a GPG key of the repository owner on GitHub, then publishes the notes
  from this file, with the link definitions they use), `.editorconfig`,
  `.gitattributes`, `.markdownlint.json`, `CODEOWNERS`, `CODE_OF_CONDUCT.md`,
  issue templates and a pull request template. Dependabot opens at most 10 pull
  requests per ecosystem.

## [1.0.1](https://github.com/evcorehq/ocpp16types/compare/v1.0.0...v1.0.1) (2026-11-30)

v1.0.1 fixes five validation bugs and improves the documentation. The
exported API does not change.

### Bug Fixes

- `NewDateTime` checks the range of every field before the leap-second and
  fraction package limits, so a value such as "2024-02-30T23:59:60Z" gets
  the range error of section 3.15, not a package limit. Second 60 is a leap
  second only at 23:59 UTC (RFC 3339 section 5.7); at any other time it is
  out of range. ([#69])
- `NewChargingProfile` returns one error only, which wraps `ErrEmptyValue`,
  for a `RecurrencyKind` that points to an empty string. The rules that link
  `transactionId` to `chargingProfilePurpose` and `recurrencyKind` to
  `chargingProfileKind` (section 7.8, errata v4.0 item 3.56) run only when
  the purpose or kind holds a value of its enumeration. ([#70])
- `NewDateTime` reports a year outside 0000 to 9999 in UTC as a package
  limit: its `Rule` starts with "package limit: " and its `Section` is
  empty. RFC 3339 allows values such as "0000-01-01T00:00:00+01:00"; only
  the UTC form that `DateTime` stores cannot be written with a four-digit
  year. The `Rule` no longer holds the year that was found. ([#71])
- `ValidationError.Rule` holds the exact spec text in three more rules: the
  final period of "Only printable ASCII allowed." (2.2) and of
  "Implementations MUST use ISO 8601 date time notation." (3.15), and the
  full `transactionId` sentence of section 7.8. The CiString length rule
  ends with its errata note, for example "[errata v4.0 item 3.58]", so the
  error text of a too-long CiString shows it too. ([#72])
- `ValidationErrors` skips a nil `*ValidationError` held in an `error`
  (a typed nil), so every element of the result is non-nil. Before, the
  result held a nil element, and reading its fields panicked. ([#73])

### Documentation

- The constants of `UpdateType` (7.48) and the fields and accessors of
  `IdTagInfo` (7.27) follow the order of their spec sections. ([#74])
- The godoc of `NewSampledValue` quotes section 7.49 on Raw and SignedData
  values, and lists the links the spec describes without a rule: Value
  against Format, Phase against Measurand, and Unit against Measurand.
  ([#76])
- The godoc calls `IdToken` a type, not a class, as section 7.28 does.
  ([#77])
- The godoc of `ParseReason` lists the errors it returns. ([#78])
- `ValidationError.Section` is empty in two cases: a package limit, and a
  `NewDecimal` error, whose `Rule` starts with "decimal notation: ". The
  godoc, doc.go and the README name both cases and say to check the `Rule`
  prefix. ([#79])
- An example shows how to build a `DateTime` from a `time.Time` with
  `NewDateTime`. ([#80])
- The zero `DateTime` is the valid value 0001-01-01T00:00:00Z, so a
  `MeterValueFields` without a `Timestamp` passes `NewMeterValue`. doc.go,
  the godoc and the README say so, show how to detect a zero class, and
  how to use a case-insensitive value as a map key. ([#81])
- The godoc of `NewInteger` explains that on 32-bit platforms it cannot
  fail, and that a caller must check the range before converting an
  `int64` to `int`. ([#82])
- Godoc quotes match the spec and errata text word for word. ([#83])
- The README fixes what it teaches about OCPP: `AuthorizationData` (7.1) is
  an entry of the Local Authorization List, the error text example shows
  the real text, and the Authorize.req and Authorize.conf examples take
  typed values and return a `*ValidationError`. ([#84])
- Every example shows all of its code on pkg.go.dev, uses real OCPP field
  values, shows the real `DateTime` error and the `SampledValue` defaults,
  and imports the package as `types`. ([#85], [#86], [#87], [#88])

### Code Refactoring

- Remove the unused unexported `ChargingProfile.validate`. ([#75])

## [1.0.0](https://github.com/evcorehq/ocpp16types/compare/v0.1.0...v1.0.0) (2026-11-29)

v1.0.0 is the first stable release. `ocpp16types` holds the types of chapter 7
of the OCPP 1.6 Edition 2 spec, with the errata v4.0, as Go types that are
checked when they are built. Each type, constructor and rule cites its spec
section. Most changes since v0.1.0 make the package follow the spec more
closely, and many of them break code written for v0.1.0. Read "Upgrading from
v0.1.0" first.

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

### ⚠ BREAKING CHANGES

#### Removed

- `ListVersionNumber`, `NewListVersionNumber`, `ListVersionEmpty` and
  `ListVersionUnsupported`. `listVersion` is a field of the chapter 6 messages
  `GetLocalListVersion.conf` and `SendLocalList.req`, not a chapter 7 type.
  Migrate: use the type of the message package, such as `ocpp16messages`.
  ([#28])
- The bare constants `Accepted`, `Failed`, `NotSupported`, `VersionMismatch`,
  `Differential`, `Full`, `Hard` and `Soft`. Migrate: use the typed
  constants, for example `UpdateStatusAccepted`, `UpdateTypeFull` and
  `ResetTypeHard`. ([#21])
- The test format constants `ErrorExpectedError`, `ErrorFieldFormat`,
  `ErrorIsValidFalse`, `ErrorIsValidTrue`, `ErrorMethodMismatch`,
  `ErrorMismatch`, `ErrorMismatchValue`, `ErrorUnexpectedError`,
  `ErrorWantContains`, `ErrorWantNil`, `ErrorWantNonNil` and `ErrorWrapping`.
  They were test helpers, not OCPP types. Migrate: define your own test
  messages. ([#21])
- The raw input structs `AuthorizationDataInput`, `IdTagInfoInput`,
  `ChargingProfileInput`, `ChargingScheduleInput`,
  `ChargingSchedulePeriodInput`, `KeyValueInput`, `MeterValueInput` and
  `SampledValueInput`. Converting wire data, such as JSON, into the types is
  the work of the transport library (OCPP-J). Migrate: use the
  `<Class>Fields` structs (see "Changed signatures"). ([#53])
- `CiString20Max`, `CiString25Max`, `CiString50Max`, `CiString255Max` and
  `CiString500Max`. The maximum length is the number in the type name
  (7.15-7.19), and no other type exports its limits. Migrate: use the number
  in the type name. ([#58])
- `IdTagInfo.WithExpiryDate` and `IdTagInfo.WithParentIdTag`. Migrate: set
  `ExpiryDate` and `ParentIdTag` in `IdTagInfoFields` (7.27). ([#53])

#### Renamed

The new names use the spelling of the spec. Migrate: replace each old name
with the new one.

- `ChargingRateUnit`, `ChargingRateUnitWatts` and `ChargingRateUnitAmperes`
  are now `ChargingRateUnitType`, `ChargingRateUnitTypeW` and
  `ChargingRateUnitTypeA` (7.12). ([#36], [#60])
- `RemoteStartTransactionStatus` and `RemoteStopTransactionStatus`, with
  their constants, are now one type: `RemoteStartStopStatus`, with
  `RemoteStartStopStatusAccepted` and `RemoteStartStopStatusRejected` (7.39).
  ([#36])
- `DataTransferStatusUnknownVendor` with the value `"UnknownVendor"` is now
  `DataTransferStatusUnknownVendorId` with the value `"UnknownVendorId"`
  (7.23). A peer that sends `"UnknownVendorId"` is now accepted. ([#25])
- The `ErrCode...` constants are now `ChargePointErrorCode...`, for example
  `ErrCodeNoError` is now `ChargePointErrorCodeNoError` (7.6). ([#21])
- The `Unit...` constants are now `UnitOfMeasure...`, for example `UnitKWh`
  is now `UnitOfMeasureKWh` (7.45). ([#21])
- `ChargePointMaxProfile`, `TxDefaultProfile` and `TxProfile` are now
  `ChargingProfilePurposeTypeChargePointMaxProfile`,
  `ChargingProfilePurposeTypeTxDefaultProfile` and
  `ChargingProfilePurposeTypeTxProfile` (7.10). ([#21], [#60])
- `ChargingProfileKindAbsolute`, `ChargingProfileKindRecurring` and
  `ChargingProfileKindRelative` are now `ChargingProfileKindTypeAbsolute`,
  `ChargingProfileKindTypeRecurring` and `ChargingProfileKindTypeRelative`
  (7.9). ([#60])
- `RecurrencyKindDaily` and `RecurrencyKindWeekly` are now
  `RecurrencyKindTypeDaily` and `RecurrencyKindTypeWeekly` (7.37). ([#60])
- Every enumeration constant is now the full type name followed by the spec
  value, as in `ChargingRateUnitTypeW`. The renames above complete this
  rule. ([#60])

#### Changed signatures

- `Integer.Value()` returns `int32`, not `uint16`. ([#19], [#20], [#31])
- `ChargingSchedulePeriod.Limit()` returns `Decimal`, not `float64`.
  Migrate: call `String()` for the exact value or `Float64()` to convert it.
  ([#38], [#55])
- `ChargingSchedule.MinChargingRate()` returns `*Decimal`, not `*float64`.
  ([#38], [#55])
- `ChargingSchedule.ChargingRateUnit()` returns `ChargingRateUnitType`, not
  `ChargingRateUnit`. ([#36])
- `SampledValue.Value()` returns `string`, not `CiString500Type`. ([#22])
- Every class constructor takes a struct of validated values:
  `NewAuthorizationData(AuthorizationDataFields)` (7.1),
  `NewChargingProfile(ChargingProfileFields)` (7.8),
  `NewChargingSchedule(ChargingScheduleFields)` (7.13),
  `NewChargingSchedulePeriod(ChargingSchedulePeriodFields)` (7.14),
  `NewIdTagInfo(IdTagInfoFields)` (7.27), `NewKeyValue(KeyValueFields)`
  (7.29), `NewMeterValue(MeterValueFields)` (7.33) and
  `NewSampledValue(SampledValueFields)` (7.43). A class field takes the class
  value, for example a `ChargingSchedule`, a `[]SampledValue` or an
  `*IdTagInfo`. `limit` and `minChargingRate` take a `Decimal`. Migrate:
  build every field with its own constructor, and build a `Decimal` from the
  wire text with `NewDecimal`. ([#53], [#55])
- `NewKeyValue` returns only a `KeyValue`, without an error. Section 7.29 adds
  no rule to the types of its fields. ([#53])

#### Changed behaviour

- **Go version.** The minimum Go version is 1.26. v0.1.0 needed Go 1.23.
  ([#16])
- **Errors.** Every validation failure is a `*ValidationError` that wraps
  `ErrInvalidValue` or `ErrEmptyValue`. Its `Section` field names the spec
  section that states the rule. A constructor reports every failing rule,
  joined with `errors.Join`, not only the first. Migrate: check errors with
  `errors.Is` and `errors.As`. ([#43], [#44])
- **Error text.** The error text has a new format. It never contains the
  rejected value, only its length in bytes, so idTags do not reach logs by
  default. `Error()` follows the Go convention for error strings: it drops a
  leading "Required. " or "Optional. " and a final period from the rule, and
  starts it in lower case unless the first word is in capitals ("RFC",
  "SHALL"). `ValidationError.Rule` keeps the spec text. Migrate: do not
  parse the error text. ([#45], [#66])
- **Empty input.** One rule for every constructor and `Parse` function: an
  empty input where the spec does not allow an empty value wraps
  `ErrEmptyValue`, and any other wrong input wraps `ErrInvalidValue`.
  `NewDecimal("")`, every `Parse<Enum>("")` (sections 7.2 to 7.49) and an
  optional enumeration field of `SampledValue` (7.43) or `ChargingProfile`
  (7.8) that points to `""` wrap `ErrEmptyValue`. A CiString can still be
  empty (7.15 to 7.19). The `Rule` of that error reads "the empty string is
  not a value of the `<Type>` enumeration". ([#59])
- **Required enumeration fields.** An empty `status` (7.27),
  `chargingRateUnit` (7.13), `chargingProfilePurpose` or
  `chargingProfileKind` (7.8) wraps `ErrEmptyValue`. A value that is not in
  the enumeration wraps `ErrInvalidValue`. ([#59])
- **`Integer`.** Accepts the full signed 32-bit range, -2147483648 to
  2147483647. v0.1.0 accepted only 0 to 65535. Field rules, such as
  `stackLevel` >= 0 (7.8), are checked on the field. ([#19], [#20], [#31])
- **`DateTime` (3.15).** Accepts any time zone offset from -23:59 to +23:59
  and stores the value in UTC. v0.1.0 rejected every offset other than UTC.
  The input must have the exact RFC 3339 shape
  `YYYY-MM-DDThh:mm:ss[.fraction]` then `Z` or `±hh:mm`: v0.1.0 accepted a
  one-digit field, such as `T1:30:00`, and a comma before the fraction. A
  leap second (`23:59:60`) is rejected, as in v0.1.0: `time.Time` cannot
  hold it, so this is a package limit, not a spec rule. Fraction digits
  after the 9th must be `0`; v0.1.0 cut them silently. The letters `t` and
  `z` can be lower case, as RFC 3339 section 5.6 allows; `String` writes
  them in upper case. ([#26], [#51], [#54], [#56])
- **DateTime errors.** Section 3.15 asks for ISO 8601 and names no profile.
  The package checks the RFC 3339 profile, which the official OCPP 1.6 JSON
  schemas use. The `Rule` of every shape, range, offset and year error starts
  "RFC 3339 date-time, the ISO 8601 profile of the OCPP 1.6 JSON schemas",
  and its `Section` is 3.15. A leap second and a fraction finer than a
  nanosecond stay package limits with no section. ([#66])
- **CiString types (7.15 to 7.19, errata v4.0 items 3.58 to 3.62).** Accept an
  empty value. v0.1.0 returned `ErrEmptyValue`. ([#35])
- **CiString length.** The length rule of the CiString types (7.15 to 7.19)
  counts characters, as the spec says, not bytes. Only non-ASCII input,
  which the printable ASCII rule (2.2) already rejects, is affected: for
  example, 20 times "é" now returns only the printable ASCII error, not also
  a length error. ([#65])
- **`SampledValue.value` (7.43, 2.2).** Is a `String`, not a `CiString500Type`.
  It can be empty and has no length limit, but every character must be
  printable ASCII (32 to 126). ([#22], [#27], [#34])
- **`ChargingSchedulePeriod` (7.14).** `numberPhases` is no longer limited to
  1 to 3. A negative `limit` is accepted. `limit` must have at most one
  fraction digit. `limit` is a `Decimal` built from text, so it cannot hold
  NaN or infinity. ([#23], [#29], [#30], [#38])
- **`ChargingSchedule` (7.13, errata v4.0 item 4.17).** The `startPeriod` of
  the first period must be 0. `minChargingRate` follows the same rules as
  `limit`. ([#30], [#32], [#38])
- **`ChargingProfile` (7.8, errata v4.0 item 3.56).** `transactionId` is
  rejected unless the purpose is `TxProfile`. `recurrencyKind` is rejected
  unless the kind is `Recurring`. ([#24], [#33])
- **Class fields.** A class constructor checks a class field that no
  constructor built, such as `ChargingSchedule{}` or `&IdTagInfo{}`, and
  reports each failing rule with a path such as
  `chargingSchedule.chargingRateUnit`. ([#47], [#53])
- **`Rule` text.** `ValidationError.Rule` is the exact spec text, with any
  package note after it in square brackets. Seven Rules changed: the
  CiString length rule (7.15 to 7.19) now starts with a capital letter and
  ends with a period, the `stackLevel` rule is `integer >=0` (7.8), the
  `limit` rule ends with a period (7.14), and the `recurrencyKind` (errata
  v4.0 item 3.56), first `startPeriod` (errata v4.0 item 4.17),
  `chargingSchedulePeriod` (7.13) and `sampledValue` (7.33) rules put their
  note in square brackets, such as `[cardinality 1..*]`. Migrate: compare
  `Rule` with the new text, or better, use `Field` and `Section`. ([#68])
- **Package limits.** The four errors for a value that the spec allows but
  the package cannot hold (a leap second, a fraction finer than a
  nanosecond, an `int` outside the signed 32-bit range, and a value that
  `Decimal.Float64` cannot convert) wrap `ErrInvalidValue`, have an empty
  `Section` and a `Rule` that starts with "package limit: ". ([#68])
- **`String()` on classes.** Every class prints its fields under their spec
  field names, in spec order, for example
  `ChargingSchedulePeriod{startPeriod: 0, limit: 16}`. v0.1.0 mixed Go names
  (`Status`) and short names (`Id`, `Purpose`, `RateUnit`, `Periods`).
  `ChargingProfile` now also prints its `chargingSchedule`. A list prints its
  length, as `[1 item]` or `[2 items]`. The format is for debugging and may
  change; do not parse it. ([#60])

### Features

- `Decimal` and `NewDecimal` for the field type `decimal` (7.13, 7.14).
  `NewDecimal` takes the text of the value, so the rule "Accepts at most one
  digit fraction" sees every digit that was sent. There is no constructor
  from `float64`. `Decimal.Float64` returns an error when the value is
  outside the float64 range. ([#38], [#44], [#58])
- A `Parse<Type>` function for each of the 35 enumerations, for example
  `ParseChargePointStatus`. ([#41])
- `Equal` on `CiString20Type`, `CiString25Type`, `CiString50Type`,
  `CiString255Type`, `CiString500Type` and `IdToken`. It ignores the case of
  the letters, because section 2.2 defines CiString as a "Case Insensitive
  String" and section 7.28 says an IdToken "is a case insensitive string".
  ([#40])
- `ValidationError` and `ValidationErrors`. ([#43])
- `<Class>Fields` structs for the eight classes. ([#53])

### Bug Fixes

- `CiString` constructors report every failing rule, not only the first.
  ([#44])
- `Decimal.Float64` no longer changes a value it cannot hold: it returns an
  error instead. ([#44])
- The README examples compile and run as `Example` functions. ([#18])
- The fuzz and benchmark packages build and pass the linters. ([#15], [#17],
  [#48])
- The godoc of `NewIdTagInfo` and `NewAuthorizationData` says that an empty
  status wraps `ErrEmptyValue` (7.27). It said `ErrInvalidValue`. The
  behaviour did not change. ([#61])

### Documentation

- Every godoc cites the OCPP 1.6 Edition 2 section, and tests check the
  quotes against the spec text. ([#42])
- doc.go has `# Heading` sections (Primitive types, Enumerations, Classes,
  Names, Strings and case, Value methods, Comparing values, Errors, Zero
  values, Size of input, Concurrency, Spec citations), so pkg.go.dev shows a
  table of contents. Godoc uses doc links (`[Name]`, `[Type.Method]`,
  `[errors.Is]`), and `godoc_links_test.go` checks that every link resolves.
  ([#64])
- A package example (`Example`) shows the pattern of every type, and every
  type that has `Value()` has a `Value` example. The README examples are
  named by task, for example `Example_createCiString`. ([#57], [#64])
- doc.go, README and the godoc of each class say where `==` is correct
  (`Integer`, `Decimal`, `DateTime`, enumerations) and where it is not
  (CiString types and `IdToken` compare case-sensitively; classes with a
  pointer or slice field). ([#61])
- Every `New*` and `Parse*` function documents its errors in one layout: a
  sentence that starts "It returns", then a list of the rules with their
  sections. `godoc_spec_test.go` checks it. ([#61])
- doc.go and README state when a constructor returns an error: only when the
  spec gives it a rule to check. `NewIdToken` (7.28) and `NewKeyValue` (7.29)
  return no error. ([#62])
- The rule for `Value()`: it returns the value in its spec type. For example,
  `IdToken.Value()` returns `CiString20Type`, the field type of section 7.28.
  `Decimal` has no `Value()`: `String()` returns the exact value and
  `Float64()` converts it. ([#57], [#62])
- Parameter names follow one rule: `value` in the constructor of a field
  type, `input` in `Parse<Type>` and `fields` in a class constructor.
  Receivers are one letter. ([#60])
- The godoc of every class field accessor starts "X returns x (section N)"
  and says "a copy of" and "or nil if the field is absent" where they apply.
  doc.go, README and an example (`ExampleIdTagInfo_ExpiryDate`) show how to
  read an optional field. ([#61], [#62])
- Zero values: doc.go and README say which zero values break the spec and
  that no method panics on a zero value. ([#47])
- The cost of the list getters and the lack of size limits that the spec does
  not state are documented. ([#46])
- The godoc names the rules that the spec does not state, and that the
  package therefore does not check, such as the order of the periods after
  the first (7.13) and validFrom later than validTo (7.8). It also says that
  the 1..* rules come from the spec tables (the JSON schemas have no
  `minItems`) and that section 2.2 is outside the normative sections but is
  the only definition of CiString and String. ([#62], [#66])
- The `NewDecimal` godoc and `Rule` say that "5." and ".5" are decimal
  notation, as the code always accepted (the lexical form of `xs:decimal`).
  ([#62])
- The godoc quotes of `ChargePointStatusFaulted` (7.7) and
  `ChargingProfilePurposeTypeTxDefaultProfile` (7.10) copy the spec text
  exactly. CONTRIBUTING says how to quote: exact text, and the spec's own
  quotation marks as single quotes. ([#42], [#64])
- The enumeration constants are declared with their own type, so `go doc`
  and pkg.go.dev list them under their type. The `ChargePointStatus`
  constants are in spec order. ([#42], [#64])
- README: build a `DateTime` from a `time.Time` with
  `t.UTC().Format(time.RFC3339Nano)`. ([#62])
- doc.go and README say that a nil error means the value passed the chapter
  7 rules that the package checks, and that `DateTime` and `Decimal` store a
  canonical form of the input. ([#64])
- `CHANGELOG.md` (this file) and `AGENTS.md`, which lists the tools,
  commands and rules of the project for people and coding agents. ([#50],
  [#62])

- The godoc of `ErrInvalidValue` and `ValidationError`, doc.go and the
  README say that `ErrInvalidValue` also covers the four package limits.
  ([#68])

### Build System and CI

- The tests compile and pass where `int` has 32 bits (`GOARCH=386`, `arm`,
  `mips`, `mipsle`). The test cases for an `int` outside the signed 32-bit
  range build only where `int` has 64 bits. CI and `make lint` run
  `go vet` with `GOARCH=386`. ([#68])
- CI tests on the Go versions `oldstable` and `stable`. ([#16])
- CI lists the exported API changes of every pull request in the job
  summary. ([#48])
- Fewer GitHub Actions runs per pull request update. ([#39])
- Local and CI tools are pinned and safe to run. `./tests_fuzz` builds only
  with the `fuzz` tag. `make lint` runs staticcheck once, through
  golangci-lint. ([#63])
- The Weekly workflow runs the security job with the latest stable Go.
  ([#15])

## [0.1.0] - 2026-03-29

First tagged release.

[Unreleased]: https://github.com/evcorehq/ocpp16types/compare/v1.2.0...HEAD
[0.1.0]: https://github.com/evcorehq/ocpp16types/releases/tag/v0.1.0
[#15]: https://github.com/evcorehq/ocpp16types/pull/15
[#16]: https://github.com/evcorehq/ocpp16types/pull/16
[#17]: https://github.com/evcorehq/ocpp16types/pull/17
[#18]: https://github.com/evcorehq/ocpp16types/pull/18
[#19]: https://github.com/evcorehq/ocpp16types/pull/19
[#20]: https://github.com/evcorehq/ocpp16types/pull/20
[#21]: https://github.com/evcorehq/ocpp16types/pull/21
[#22]: https://github.com/evcorehq/ocpp16types/pull/22
[#23]: https://github.com/evcorehq/ocpp16types/pull/23
[#24]: https://github.com/evcorehq/ocpp16types/pull/24
[#25]: https://github.com/evcorehq/ocpp16types/pull/25
[#26]: https://github.com/evcorehq/ocpp16types/pull/26
[#27]: https://github.com/evcorehq/ocpp16types/pull/27
[#28]: https://github.com/evcorehq/ocpp16types/pull/28
[#29]: https://github.com/evcorehq/ocpp16types/pull/29
[#30]: https://github.com/evcorehq/ocpp16types/pull/30
[#31]: https://github.com/evcorehq/ocpp16types/pull/31
[#32]: https://github.com/evcorehq/ocpp16types/pull/32
[#33]: https://github.com/evcorehq/ocpp16types/pull/33
[#34]: https://github.com/evcorehq/ocpp16types/pull/34
[#35]: https://github.com/evcorehq/ocpp16types/pull/35
[#36]: https://github.com/evcorehq/ocpp16types/pull/36
[#38]: https://github.com/evcorehq/ocpp16types/pull/38
[#39]: https://github.com/evcorehq/ocpp16types/pull/39
[#40]: https://github.com/evcorehq/ocpp16types/pull/40
[#41]: https://github.com/evcorehq/ocpp16types/pull/41
[#42]: https://github.com/evcorehq/ocpp16types/pull/42
[#43]: https://github.com/evcorehq/ocpp16types/pull/43
[#44]: https://github.com/evcorehq/ocpp16types/pull/44
[#45]: https://github.com/evcorehq/ocpp16types/pull/45
[#46]: https://github.com/evcorehq/ocpp16types/pull/46
[#47]: https://github.com/evcorehq/ocpp16types/pull/47
[#48]: https://github.com/evcorehq/ocpp16types/pull/48
[#50]: https://github.com/evcorehq/ocpp16types/pull/50
[#51]: https://github.com/evcorehq/ocpp16types/pull/51
[#53]: https://github.com/evcorehq/ocpp16types/pull/53
[#54]: https://github.com/evcorehq/ocpp16types/pull/54
[#55]: https://github.com/evcorehq/ocpp16types/pull/55
[#56]: https://github.com/evcorehq/ocpp16types/pull/56
[#57]: https://github.com/evcorehq/ocpp16types/pull/57
[#58]: https://github.com/evcorehq/ocpp16types/pull/58
[#59]: https://github.com/evcorehq/ocpp16types/pull/59
[#60]: https://github.com/evcorehq/ocpp16types/pull/60
[#61]: https://github.com/evcorehq/ocpp16types/pull/61
[#62]: https://github.com/evcorehq/ocpp16types/pull/62
[#63]: https://github.com/evcorehq/ocpp16types/pull/63
[#64]: https://github.com/evcorehq/ocpp16types/pull/64
[#65]: https://github.com/evcorehq/ocpp16types/pull/65
[#66]: https://github.com/evcorehq/ocpp16types/pull/66
[#68]: https://github.com/evcorehq/ocpp16types/pull/68
[#69]: https://github.com/evcorehq/ocpp16types/pull/69
[#70]: https://github.com/evcorehq/ocpp16types/pull/70
[#71]: https://github.com/evcorehq/ocpp16types/pull/71
[#72]: https://github.com/evcorehq/ocpp16types/pull/72
[#73]: https://github.com/evcorehq/ocpp16types/pull/73
[#74]: https://github.com/evcorehq/ocpp16types/pull/74
[#75]: https://github.com/evcorehq/ocpp16types/pull/75
[#76]: https://github.com/evcorehq/ocpp16types/pull/76
[#77]: https://github.com/evcorehq/ocpp16types/pull/77
[#78]: https://github.com/evcorehq/ocpp16types/pull/78
[#79]: https://github.com/evcorehq/ocpp16types/pull/79
[#80]: https://github.com/evcorehq/ocpp16types/pull/80
[#81]: https://github.com/evcorehq/ocpp16types/pull/81
[#82]: https://github.com/evcorehq/ocpp16types/pull/82
[#83]: https://github.com/evcorehq/ocpp16types/pull/83
[#84]: https://github.com/evcorehq/ocpp16types/pull/84
[#85]: https://github.com/evcorehq/ocpp16types/pull/85
[#86]: https://github.com/evcorehq/ocpp16types/pull/86
[#87]: https://github.com/evcorehq/ocpp16types/pull/87
[#88]: https://github.com/evcorehq/ocpp16types/pull/88
[#105]: https://github.com/evcorehq/ocpp16types/pull/105
[#106]: https://github.com/evcorehq/ocpp16types/pull/106
[#107]: https://github.com/evcorehq/ocpp16types/pull/107
[#108]: https://github.com/evcorehq/ocpp16types/pull/108
[#114]: https://github.com/evcorehq/ocpp16types/pull/114
