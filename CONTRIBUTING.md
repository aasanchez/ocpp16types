# Contributing

Thanks for your interest in improving `ocpp16types`.

## Quick start

- Install the prerequisites listed in `AGENTS.md`.
- Run formatting and quality checks before opening a PR:
  - `make format`
  - `make lint`
  - `make lint-md` (when you change a Markdown file)
  - `make test`

### Lint configuration

`golangci.yml` is shared with `ocpp16messages`: it enables every linter
(`default: all`) and every revive rule. Only the module names in the
`depguard` and `wrapcheck` settings differ. Change a rule in both
repositories in the same way. Fix a finding instead of excluding it; add a
`//nolint:<linter> // <reason>` comment only where the spec or the layout of
the code needs it, and give the reason.

## What to include in PRs

### OCPP compliance changes

When changing validation or type definitions, include:

- The OCPP 1.6 type name and section reference.
- The spec reference (section/page) or a short excerpt.
- A minimal failing test demonstrating the previous behavior.
- Updated tests proving the new behavior (and no regressions).

### Adding new public API

- Add public API tests in `tests/` subdirectory using `package ocpp16types_test`.
- Add examples only when they improve discoverability.
- An example imports the package as `types`, as the README does:
  `types "github.com/aasanchez/ocpp16types"`. It builds every value inline,
  with no helper or constant of its file, so pkg.go.dev shows all of its
  code.
- Follow the constructor + validation pattern (`New*`).
- Give every class one constructor, `New<Class>(<Class>Fields)`. Its fields
  are validated values (for example `Integer`, `DateTime`, `Decimal`, an
  enumeration type or another class). It checks only the rules that its
  section adds, and every enumeration field with `IsValid`, because a typed
  value can still hold any string. Do not add a constructor that takes raw
  strings or numbers: each field type already has one, and parsing wire data
  belongs to the transport library. Copy pointers and slices from the
  fields (`copyPointer`, `slices.Clone`), so a class never shares memory with
  the caller. Keep the public API to the minimum the spec needs.
- Give every enumeration type an `IsValid` method, a `String` method and a
  `Parse<Type>(input string)` function that calls `parseEnum` with the type
  name and its spec section. Give every constant the enumeration type
  itself, not a short alias such as `type m = Measurand`: `go doc` and
  pkg.go.dev list a constant under its type only when the declaration names
  that type. Add the values to the table in `enum_test.go`
  and the function to `tests_fuzz/fuzz_parseenum_test.go`.
- If the zero value of a new class breaks the spec, for example because a
  required (1..1 or 1..*) field is empty, and another class of chapter 7
  takes it as a field, give the class an unexported `validate() error`
  method. A class that no other class takes as a field, such as
  `ChargingProfile`, needs none: its constructor checks its fields. It
  returns nil for every value from the constructor and one
  `*ValidationError` for each missing required field of the zero value. A
  constructor that takes the class as a field calls it to reject the zero
  value. Use `requiredEnum` for a required enumeration
  field. Document the zero value in README.md and doc.go. Do not add a
  public method for it: the public API is the minimum the spec needs. No
  method may panic on a zero value.
- Validate every `CiString` and `String` field with `isPrintableASCII`.
  Section 2.2 allows only printable ASCII (32-126) in both.

### Naming

Go names use the spelling of the OCPP 1.6 Edition 2 spec. The spec is the
source of every name, so a developer who reads the spec finds the same name in
the code.

- Type names copy the spec type name: `IdToken` (7.28), `IdTagInfo` (7.27),
  `ChargingProfile` (7.8).
- Accessors and `*Fields` fields copy the spec field name with
  the first letter in upper case: `idTag` becomes `IdTag`, `parentIdTag`
  becomes `ParentIdTag`, `transactionId` becomes
  `TransactionId`, `chargingProfileId` becomes `ChargingProfileId`.
- `Value()` returns the value in its spec type. A primitive spec type returns
  a Go value: `string` for a CiString type, `int32` for `Integer`, `time.Time`
  for `DateTime`. A type defined on another spec type returns that type, for
  example `IdToken.Value()` returns `CiString20Type` (7.28). On a class,
  `Value()` exists only for a spec field named `value` (`KeyValue`,
  `SampledValue`) and returns that field, like every other accessor.
  `Decimal` has no `Value()`: the field type decimal has no exact Go type, so
  `String()` returns the exact value and `Float64()` converts it.
- Enumeration constants are the full type name followed by the spec value:
  `ChargingProfileKindTypeAbsolute` (7.9), `ChargingRateUnitTypeW` (7.12),
  `DataTransferStatusUnknownMessageId` for `UnknownMessageId` (7.23). Keep a
  `Type` suffix when the type name has one. Drop the characters that Go does
  not allow (`Current.Export` becomes `MeasurandCurrentExport`, `L1-N`
  becomes `PhaseL1N`) and write a lower-case first letter in upper case
  (`kWh` becomes `UnitOfMeasureKWh`).
- Parameters are named `value` in the constructor of a field type
  (`NewCiString20Type(value string)`, `NewDecimal(value string)`,
  `NewDateTime(value string)`, `NewIdToken(value CiString20Type)`), `input`
  in a `Parse<Type>` function and `fields` in a class constructor.
- Receivers are one letter, the first letter of the type name in lower case:
  `(c ChargingProfile)`, `(d Decimal)`, `(i IdToken)`.
- `String()` on a class lists each field that is set, in the order of the
  spec table, under its spec field name, and prints a list only by its
  length: `ChargingSchedulePeriod{startPeriod: 0, limit: 16}`,
  `MeterValue{timestamp: ..., sampledValue: [1 item]}`. The format is for
  debugging; the godoc says it may change.
- Do not change `Id` to `ID`, even though Go style
  ([Initialisms](https://go.dev/wiki/CodeReviewComments#initialisms)) asks for
  it. Do not add aliases with the Go spelling.

`golangci.yml` tells the revive `var-naming` rule not to check the `ID`
initialism, so the linter accepts the spec spelling. The rule still checks all
other initialisms. Write initialisms that the spec does not name, such as
`RFID` in test data, in the Go style. (The staticcheck check `ST1003` is off by
default in golangci-lint.)

### Errors

This package enforces the spec and reports what breaks it. It never decides
what the application does next. A constructor or `Parse<Type>` function only
returns an error: it does not panic, log, print, exit, retry or change a
value to make it pass. The application decides how to handle the error.

A canonical form of the same value is not a change: `DateTime` stores the
same point in time in UTC, and `Decimal` stores the same number without a
plus sign or redundant zeros. A conversion that cannot keep the value, such
as `Decimal.Float64` for a value outside the float64 range, returns an
error.

Every validation failure is a `*ValidationError` (`errors.go`). Do not return
an ad-hoc `fmt.Errorf` or `errors.New` error from a constructor.

- Check every field and report every rule that fails, joined with
  `errors.Join`. Do not stop at the first error. This also applies to the
  rules of one field: a CiString that is too long and not printable ASCII
  reports both rules.

- Use one rule for empty input: an empty input where the spec does not allow
  an empty value wraps `ErrEmptyValue` (`emptyValue`, or `emptyEnum` for an
  enumeration). Any other wrong input wraps `ErrInvalidValue`. Check for the
  empty input first, so that it never reaches the `ErrInvalidValue` path.
- Build the error with `invalidValue`, `emptyValue`, `invalidEnum` or
  `emptyEnum`. Set
  `Type` to the OCPP type name, `Rule` to the spec wording of the rule, and
  `Section` to the section that states it. When the rule does not come from
  the spec (for example RFC 3339), leave `Section` empty and name the source
  in `Rule`.
- A constructor of a single value, such as `NewInteger`, leaves `Field` empty.
- A constructor of a class wraps the error of each field with
  `inField("<specFieldName>", err)`, using the spec field name. Use
  `inField("list[<i>]", err)` for a list item. This builds the full path, for
  example `chargingSchedule.chargingSchedulePeriod[0].limit`.
- Pass the rejected input as `value`. `Error()` never prints it, only its
  length in bytes, because it can be an idTag or an input of any size. Do not
  add the value to `Rule` or to any other text of the error.
- Test the error with `requireValidationError` (`helpers_test.go`), not by
  matching the message text.

### Godoc: cite the spec

Every exported type, constructor, enumeration value and `*Fields` field cites
the OCPP 1.6 Edition 2 section it implements and uses the spec's own words.
Quote the spec text in double quotes, so a reader can tell spec text from our
text.

- Copy the spec text exactly, with its spelling, spacing and punctuation,
  even where it looks wrong (for example `delivery . (Inoperative).` in 7.7
  and `Default profile *that` in 7.10). The spec wins over our taste.
- Write the spec's own quotation marks (“Raw”) as single quotes ('Raw')
  inside a quote, so the quote keeps one pair of double quotes.
- Write a doc link (`[Name]`, `[Type.Method]`, `[errors.Is]`) at the first
  mention of an exported name in each comment, but not inside quoted spec
  text. `godoc_links_test.go` checks that every link resolves.

- Type: one sentence that quotes the spec description, the list of fields
  with their type and cardinality (for classes), and a last line
  `// Spec: OCPP 1.6 Edition 2, section 7.N Name.` Add the errata item when
  an errata sheet changes the text, for example
  `section 7.15 CiString20Type, as corrected by errata v4.0 item 3.58`.
  A type of the Security Whitepaper ends with
  `// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.N Name.`
  and its `*ValidationError` values use the `Section` `Security 6.N`.
- Enumeration value: `// NameValue is "Value": "<spec description>"`.
- Constructor (`New*` and `Parse*`): use one layout. First the purpose.
  Then the errors: a sentence that starts `It returns a [*ValidationError]`
  (or `It returns an error that joins one [*ValidationError]` when the
  constructor reports every failing rule), followed by a bullet list of the
  rules it checks. Each rule cites its section. The sentence names the
  sentinel error (`ErrInvalidValue` or `ErrEmptyValue`), or each rule names
  it when the rules differ. Notes, such as the canonical form or the size of
  the input, come last. A constructor without a rule of its own returns no
  error and says that it "cannot fail". `godoc_spec_test.go` checks the
  sentence and the list.
- Field accessor of a class: start with `X returns x (section N)`, where `x`
  is the spec field name, then quote the spec text. An accessor that returns
  a pointer or a slice says `a copy of`; one that returns a pointer also says
  `or nil if the field is absent`. `godoc_spec_test.go` checks the start.
- Class type: say whether `==` is correct for it (see doc.go, "Comparing
  values"). A class with a pointer or slice field is not comparable with
  `==` in a useful way.
- A rule that the spec states for a message (chapter 6) or for a series of
  messages, not for the type, is named in the godoc as not checked here.
- Errata v4.0 text replaces the Edition 2 text. Say so where you use it.

### Concurrency / immutability

If your change touches pointers or slices:

- Ensure constructors do not store caller-owned references.
- Verify defensive copies in getters for pointer and slice fields.
- A getter that returns a slice copies the whole list on each call. Say so in
  its godoc: call it once and keep the result.

### Size limits

Do not add a size limit that chapter 7 does not state. Limits such as the
configuration key `ChargingScheduleMaxPeriods` (9.4.3) are Charge Point
settings, not type rules. A constructor that takes a list or a String with no
maximum length says in its godoc that the caller must limit the size of
untrusted input.

## Opt-in suites

This repo has opt-in suites. CI runs the race detector on every pull request
and compiles the fuzz and benchmark suites; the Weekly workflow runs all of
them. Run them locally with:

- Fuzz: `make test-fuzz` (`./tests_fuzz`, build tag `fuzz`)
- Race: `make test-race` (every test with the race detector)
- Bench: `make test-bench` (`./tests_benchmark`, build tag `bench`)

## API changes

The "API diff" job of CI compares the exported API of every pull request with
its base commit. An incompatible change fails the job, unless a commit of the
pull request declares it breaking, in the Conventional Commits form
(`type!:` in the subject or a `BREAKING CHANGE:` footer). From v1.0.0, the API is
stable: an incompatible change needs a new major version, with the module
path `github.com/aasanchez/ocpp16types/v2`. Run it locally before you open a
pull request:

- `make api-diff` compares your working tree with `origin/main`
  (set `API_BASE` to compare with another git ref).
- `make release-check` compares a clean tree with the latest release tag and
  suggests the next version. Run it before you tag a release and copy the
  incompatible changes into the release notes.

Name every incompatible change in the pull request description.

## Contributor License Agreement

By opening a pull request you accept the
[Contributor License Agreement](CLA.md). It assigns the copyright of your
contribution to Alexis Sánchez, the copyright holder, so that the project can
stay under one license holder and be relicensed in the future.

## Pull requests

- Keep PRs focused and small where possible.
- Ensure Markdown changes pass `make lint-md`.
- Prefer atomic tests (one behavior per test function).
- Add a line to the `Unreleased` section of `CHANGELOG.md` for every change
  to the public API or to a validation rule, under the heading that fits:
  `⚠ BREAKING CHANGES`, `Features`, `Bug Fixes`, `Documentation` or
  `Build System and CI` (the Conventional Changelog groups). Name the type or
  function, say what changed, cite the spec section and link the pull
  request. Say when the change breaks code written for an earlier version.

## Releasing

Releases follow the same steps as in `ocpp16messages`. Only the maintainer
releases, from a machine with GPG set up, because every tag is signed and
annotated.

1. Move the `Unreleased` lines of `CHANGELOG.md` to a new section for the
   version, in a pull request, and merge it.
2. Run `make release-check` on `main` and check the suggested version.
3. Run `scripts/release.sh vX.Y.Z` on an up-to-date `main`. The script checks
   the tree, finds the `CHANGELOG.md` section of the version, runs
   `make test-all`, creates the signed tag, pushes it and publishes the
   GitHub release with that section as notes.

The Release workflow checks that a pushed `v*` tag is annotated and that
`git tag -v` accepts its signature, using the GPG keys of the repository owner
on GitHub (`https://github.com/aasanchez.gpg`). It then creates the GitHub
release from `CHANGELOG.md` if the script did not.

## Code of Conduct

This project follows [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
