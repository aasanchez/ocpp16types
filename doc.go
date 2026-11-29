// Package ocpp16types provides Open Charge Point Protocol (OCPP) 1.6
// core data types with strict validation for EV charging systems.
//
// This package implements validated types for the OCPP 1.6 protocol including:
//   - CiString types: case-insensitive strings of printable ASCII with a
//     maximum length (CiString20Type, CiString25Type, CiString50Type,
//     CiString255Type, CiString500Type). The length is a maximum, not a
//     required length (errata 3.58 to 3.62), so an empty value is valid.
//     Each type has an Equal method that compares values ignoring case.
//   - DateTime: RFC 3339 timestamps, the ISO 8601 profile of the official
//     OCPP 1.6 JSON schemas. NewDateTime checks the exact shape (every field
//     has its full number of digits, a dot before the fraction); any time
//     zone offset is accepted (section 3.15) and the value is stored in
//     UTC.
//   - Decimal: exact base-10 numbers for the field type "decimal", used by
//     limit (7.14) and minChargingRate (7.13). Those two fields accept at
//     most one digit fraction (e.g. 8.1); ChargingSchedulePeriod and
//     ChargingSchedule check that rule.
//   - Integer: the OCPP integer type, stored as a signed int32
//     (-2147483648 to 2147483647)
//
// Enumeration types. All enumerations follow one pattern, so what is true
// for one is true for all. Each is a string type with one typed constant
// for each value of its section of chapter 7, an IsValid method, a String
// method and a Parse<Type> function, for example ParseChargePointStatus.
// The godoc of each constant quotes the spec text of its value. Parse<Type>
// accepts only the exact, case-sensitive spelling of a value in its section.
// The empty string returns an error that wraps ErrEmptyValue; any other text
// that is not a value returns an error that wraps ErrInvalidValue.
// Each constant is the full type name followed by the spec value, for
// example ChargingProfileKindTypeAbsolute and ChargingRateUnitTypeW:
//   - AuthorizationStatus, AvailabilityStatus, AvailabilityType
//   - CancelReservationStatus, ChargePointErrorCode, ChargePointStatus
//   - ChargingProfileKindType, ChargingProfilePurposeType
//   - ChargingProfileStatus, ChargingRateUnitType
//   - ClearCacheStatus, ClearChargingProfileStatus, ConfigurationStatus
//   - DataTransferStatus, DiagnosticsStatus, FirmwareStatus
//   - GetCompositeScheduleStatus, Location, Measurand, MessageTrigger
//   - Phase, ReadingContext, Reason, RecurrencyKindType
//   - RegistrationStatus, RemoteStartStopStatus (used by both
//     RemoteStartTransaction.conf and RemoteStopTransaction.conf)
//   - ReservationStatus, ResetStatus
//   - ResetType, TriggerMessageStatus, UnitOfMeasure, UnlockStatus
//   - UpdateStatus, UpdateType, ValueFormat
//
// Composite types:
//   - IdToken: wrapper around CiString20Type for identifier tokens; Equal
//     compares two IdTokens ignoring case (section 7.28)
//   - IdTagInfo: authorization information (status, optional expiryDate
//     and parentIdTag)
//   - SampledValue: single meter value sample with optional context metadata
//     (section 7.43); value is a String with no length limit and may be empty,
//     and accepts only printable ASCII (section 2.2)
//   - MeterValue: timestamped meter reading with sampled values
//   - AuthorizationData: entry in the local authorization list
//   - KeyValue: configuration key-value pair
//   - ChargingSchedulePeriod: single period within a charging schedule
//   - ChargingSchedule: schedule for charging with rate unit and periods;
//     the first period SHALL start at 0 (section 7.13)
//   - ChargingProfile: complete charging profile with schedule and metadata;
//     transactionId is only valid with TxProfile and recurrencyKind only
//     with Recurring (section 7.8, errata 3.56)
//
// String on a class is for debugging. It lists each field that is set, in
// spec order, under its spec field name, for example
// ChargingSchedulePeriod{startPeriod: 0, limit: 16}. The format may change
// between releases; do not parse it.
//
// Each class has one constructor, New<Class>(<Class>Fields). The fields are
// values that are already validated, such as an Integer, a DateTime, a
// Decimal, an enumeration value or another class (a ChargingSchedule, a
// []SampledValue, an IdTagInfo). Build each field with its own constructor,
// then the class. The class constructor checks the rules that its section
// adds and the enumeration fields. Converting wire data, such as JSON, into
// these types is the work of the transport library (OCPP-J).
//
// Optional fields: a field with cardinality 0..1 is a pointer in the
// <Class>Fields struct, and its accessor returns a pointer to a copy. Set
// the field to nil to leave it absent. The accessor returns nil when the
// field is absent, so check for nil before you read the value, for example
// "if expiry := info.ExpiryDate(); expiry != nil { ... }".
//
// Names follow the spelling of the OCPP 1.6 spec, not the Go initialism
// style. For example, the spec type IdToken (7.28) is IdToken here, not
// IDToken, and the field transactionId has the accessor TransactionId.
//
// Strings (section 2.2): the spec defines CiString as "Case Insensitive String.
// Only printable ASCII allowed." and String as "Case Sensitive String. Only
// printable ASCII allowed." Every CiString type and every String field, such
// as SampledValue.value (section 7.43), accepts only the characters 32-126.
// Any other character, including control characters and non-ASCII UTF-8,
// returns an error that wraps ErrInvalidValue.
//
// Value methods: Value returns the value in its spec type. A primitive spec
// type returns a Go value: a string for each CiString type, an int32 for
// Integer and a time.Time for DateTime. IdToken returns CiString20Type, its
// field type in section 7.28, so the type guarantee and Equal stay with the
// value. On the classes KeyValue (section 7.29) and SampledValue (section
// 7.43), Value is the accessor of the spec field named value, like every
// other field accessor: it returns *CiString500Type and string (String).
// Decimal has no Value method, because the field type decimal has no exact
// Go type: String returns the exact value and Float64 converts it.
//
// Case insensitive comparison: a CiString is a "Case Insensitive String"
// (section 2.2), and section 7.28 says an IdToken "is a case insensitive
// string". Value and String return the value with the case as received.
// Compare with Equal, not ==: Equal ignores the case of the letters A-Z and
// a-z, while == compares case-sensitively. For example, the idTags
// "RFID-ABC123" and "rfid-abc123" are Equal.
//
// Comparing values: == is correct for Integer, Decimal, DateTime and every
// enumeration. Decimal and DateTime store one canonical form, so == is true
// for the same number or the same point in time: "8.10" and "8.1" are ==,
// and so are "2024-01-15T15:30:00+05:00" and "2024-01-15T10:30:00Z". On a
// CiString type and IdToken, == compares case-sensitively, so use Equal. Do
// not use == on a class. IdTagInfo, AuthorizationData, KeyValue,
// SampledValue and ChargingSchedulePeriod keep each optional field as a
// pointer to a private copy, so == compares the pointers: two values with
// the same fields are not == when an optional field is set. MeterValue,
// ChargingSchedule and ChargingProfile hold a list, so == does not compile
// for them. To compare two values of a class, compare the accessors one by
// one; for an optional field, check for nil first, then compare the values.
// The package has no Equal method on classes, because the spec defines no
// equality of classes.
//
// Errors: a constructor returns an error only when the spec gives it a rule
// to check. NewIdToken (section 7.28) and NewKeyValue (section 7.29) take
// values that are already checked and add no rule of their own, so they
// return no error. Every other New<Type> function and every Parse<Type>
// function returns an error, and its godoc lists the errors in one layout: a
// sentence that starts "It returns", followed by a list of the rules it
// checks, each with its spec section. The sentence names the sentinel error
// that the errors wrap, or each rule names it when the rules differ. Notes,
// such as the canonical form or the size of the input, follow the list.
//
// Every constructor that returns an error reports its validation failures as
// *ValidationError. It names the field (Field), the OCPP type (Type), the
// rejected value (Value), the rule (Rule) and the spec section (Section), and
// wraps ErrInvalidValue or ErrEmptyValue, so errors.Is still works. One rule
// decides which: an empty input where the spec does not allow an empty value
// wraps ErrEmptyValue, and any other wrong input wraps ErrInvalidValue. This
// holds for every constructor and Parse function, for example
// NewDateTime(""), NewDecimal(""), ParseChargePointStatus("") and a required
// class field that is not set. A CiString can be empty, so
// NewCiString20Type("") returns no error. Use
// errors.AsType or errors.As to read one error, and ValidationErrors to read
// every error that a constructor such as NewChargingProfile joins. The
// package only reports errors: it never panics, logs, exits or changes a
// value, so the application decides what to do. The error text (Error) never
// includes the rejected value, only its length in bytes: the value can be an
// idTag (an RFID token) or an input of any size, and the application decides
// whether to show or log ValidationError.Value. Two types store one canonical
// form of the same value: DateTime stores the same point in time in UTC
// (fraction digits after the 9th must be zeros, so no value is rounded), and
// Decimal stores the same number without a plus sign or redundant zeros
// ("+08.10" becomes "8.1"). Decimal.Float64 returns the nearest float64,
// and an error instead of an infinity or 0 when the value is outside the
// float64 range.
//
// Cost and size: the spec states no maximum length for the lists
// chargingSchedulePeriod (7.13) and sampledValue (7.33), or for the String
// SampledValue.value (7.43). The constructors accept input of any size,
// check every entry and report one *ValidationError for each rule that
// fails, so time, memory and the number of errors grow with the input. The
// package adds no limit that the spec does not state: limits such as the
// configuration key ChargingScheduleMaxPeriods (9.4.3) are Charge Point
// settings, not rules of the types. Limit the size of untrusted input
// before you call a constructor, for example in the transport layer. The
// list getters ChargingSchedule.ChargingSchedulePeriod and
// MeterValue.SampledValue return a new copy on each call, so call them once
// and keep the result instead of calling them for each index in a loop.
//
// Zero values: a value that no constructor built is the Go zero value. The
// zero values of IdTagInfo, MeterValue, ChargingSchedule and ChargingProfile
// break the spec, because a required field has no value (sections 7.27,
// 7.33, 7.13 and 7.8). Always build these types with their constructor.
// The zero value of every other struct type is a valid value under the
// spec, for example an empty CiString20Type (section 7.15) or the Integer
// 0. The zero value of an enumeration is the empty string, which is not a
// value of any enumeration: IsValid returns false, so use Parse<Type> or a
// named constant. No method panics on a zero value.
//
// Spec citations: the godoc of every type, constructor and enumeration
// value cites the OCPP 1.6 Edition 2 section it implements and quotes the
// spec text in double quotes. Each type ends with a line such as
// "Spec: OCPP 1.6 Edition 2, section 7.13 ChargingSchedule." Each
// constructor lists the spec rules it checks, with the section of each
// rule. Where errata v4.0 changes the text, the godoc uses the errata text
// and names the errata item. Rules that the spec states for a message, not
// for a type, are named as not checked here.
//
// All types enforce validation at construction time and are designed for
// thread-safe concurrent use with immutable fields and value receivers.
// Zero external dependencies — uses only Go standard library.
package ocpp16types
