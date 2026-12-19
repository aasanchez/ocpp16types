// Package ocpp16types implements the data types of OCPP 1.6 Edition 2,
// chapter 7 (Types), with the validation rules that the spec states for
// them.
//
// Each type is built by a constructor that checks the spec rules and
// returns a [*ValidationError] that cites the spec section of each rule
// that the input breaks. The godoc quotes the spec, so the documentation
// of a type is also a guide to its part of the spec. The package uses only
// the Go standard library.
//
// The package also implements the datatypes of the OCPP 1.6 Security
// Whitepaper, "Improved security for OCPP 1.6-J", Edition 4, section 6
// (Datatypes). See "Security Whitepaper" below.
//
// # Primitive types
//
//   - [CiString20Type], [CiString25Type], [CiString50Type],
//     [CiString255Type] and [CiString500Type] (sections 7.15 to 7.19):
//     case-insensitive strings of printable ASCII with a maximum length.
//     The length is a maximum, not a required length (errata 3.58 to
//     3.62), so an empty value is valid.
//   - [IdToken] (section 7.28): the identifier to use for authorization,
//     such as an RFID token. Section 7.28 labels it "Type", not "Class":
//     it holds one [CiString20Type] and has no fields. "In future releases
//     this may become a complex type to support multiple forms of
//     identifiers." [NewIdToken] takes the CiString20Type and returns no
//     error; compare two IdToken values with Equal, because "IdToken is
//     case insensitive."
//   - [DateTime] (sections 3.14 and 3.15): RFC 3339 timestamps, the
//     ISO 8601 profile of the official OCPP 1.6 JSON schemas. [NewDateTime]
//     checks the exact shape (every field has its full number of digits, a
//     dot before the fraction). Any time zone offset is accepted (section
//     3.15), and the value is stored in UTC. Section 3.15 names no profile
//     of ISO 8601, so the RFC 3339 profile is a package policy, and its
//     errors say so. To build one from a [time.Time], call
//     NewDateTime(t.UTC().Format(time.RFC3339Nano)).
//   - [Decimal]: exact base-10 numbers for the field type "decimal", used
//     by limit (section 7.14) and minChargingRate (section 7.13). Those
//     two fields accept at most one fraction digit (for example 8.1);
//     [ChargingSchedulePeriod] and [ChargingSchedule] check that rule.
//   - [Integer]: the OCPP integer type, stored as a signed int32
//     (-2147483648 to 2147483647).
//
// # Enumerations
//
// All enumerations follow one pattern, so what is true for one is true
// for all. Each is a string type with one typed constant for each value of
// its section of chapter 7, an IsValid method, a String method and a
// Parse<Type> function, for example [ParseChargePointStatus]. The godoc of
// each constant quotes the spec text of its value. Each constant is the
// full type name followed by the spec value, for example
// [ChargingProfileKindTypeAbsolute] and [ChargingRateUnitTypeW].
//
// Parse<Type> accepts only the exact, case-sensitive spelling of a value
// in its section. Use it for values that arrive from the other party,
// instead of a conversion such as UnitOfMeasure(s), which accepts any
// string. The empty string returns an error that wraps [ErrEmptyValue];
// any other text that is not a value returns an error that wraps
// [ErrInvalidValue].
//
// The enumerations are:
//   - [AuthorizationStatus], [AvailabilityStatus], [AvailabilityType]
//   - [CancelReservationStatus], [ChargePointErrorCode], [ChargePointStatus]
//   - [ChargingProfileKindType], [ChargingProfilePurposeType]
//   - [ChargingProfileStatus], [ChargingRateUnitType]
//   - [ClearCacheStatus], [ClearChargingProfileStatus], [ConfigurationStatus]
//   - [DataTransferStatus], [DiagnosticsStatus], [FirmwareStatus]
//   - [GetCompositeScheduleStatus], [Location], [Measurand], [MessageTrigger]
//   - [Phase], [ReadingContext], [Reason], [RecurrencyKindType]
//   - [RegistrationStatus], [RemoteStartStopStatus] (used by both
//     RemoteStartTransaction.conf and RemoteStopTransaction.conf)
//   - [ReservationStatus], [ResetStatus], [ResetType]
//   - [TriggerMessageStatus], [UnitOfMeasure], [UnlockStatus]
//   - [UpdateStatus], [UpdateType], [ValueFormat]
//
// # Classes
//
// The classes are the eight types that chapter 7 labels "Class". Each one
// holds fields:
//   - [IdTagInfo] (section 7.27): authorization information (status, and
//     the optional expiryDate and parentIdTag).
//   - [AuthorizationData] (section 7.1): an entry of the local
//     authorization list.
//   - [KeyValue] (section 7.29): a configuration key and its value.
//   - [SampledValue] (section 7.43): one meter sample with optional context
//     fields. Its value is a String with no length limit, may be empty and
//     accepts only printable ASCII (section 2.2).
//   - [MeterValue] (section 7.33): a timestamp with one or more sampled
//     values.
//   - [ChargingSchedulePeriod] (section 7.14): one period of a charging
//     schedule.
//   - [ChargingSchedule] (section 7.13): a charging rate unit and a list of
//     periods. The first period SHALL start at 0.
//   - [ChargingProfile] (section 7.8): a charging profile with its
//     schedule. transactionId is only valid with TxProfile, and
//     recurrencyKind only with Recurring (section 7.8, errata 3.56).
//     These two rules run only when the purpose or the kind holds a value
//     of its enumeration, and not for an empty recurrencyKind: an empty
//     or unknown value gets its own error only.
//
// Each class has one constructor, New<Class>(<Class>Fields), for example
// [NewChargingProfile] with [ChargingProfileFields]. The fields are values
// that are already validated, such as an [Integer], a [DateTime], a
// [Decimal], an enumeration value or another class. Build each field with
// its own constructor, then the class. The class constructor checks the
// enumeration fields and the rules that its section adds. Converting wire
// data, such as JSON, into these types is the work of the transport
// library (OCPP-J).
//
// A field with cardinality 0..1 is a pointer in the <Class>Fields struct,
// and its accessor returns a pointer to a copy. Set the field to nil to
// leave it absent. The accessor returns nil when the field is absent, so
// check for nil before you read the value:
//
//	if expiry := info.ExpiryDate(); expiry != nil {
//		fmt.Println(expiry.String())
//	}
//
// String on a class is for debugging. It lists each field that is set, in
// spec order, under its spec field name, for example
// ChargingSchedulePeriod{startPeriod: 0, limit: 16}. The format may change
// between releases; do not parse it.
//
// # Names
//
// Names follow the spelling of the OCPP 1.6 spec, not the Go initialism
// style. For example, the spec type IdToken (section 7.28) is [IdToken]
// here, not IDToken, and the field transactionId has the accessor
// [ChargingProfile.TransactionId].
//
// # Strings and case
//
// Section 2.2 defines CiString as "Case Insensitive String. Only printable
// ASCII allowed." and String as "Case Sensitive String. Only printable
// ASCII allowed." Every CiString type and every String field, such as
// SampledValue.value (section 7.43), accepts only the characters 32 to
// 126. Any other character, including control characters and non-ASCII
// UTF-8, returns an error that wraps [ErrInvalidValue]. Section 2.2 is in
// chapter 2, which section 2.1 leaves out of the normative sections; the
// package checks the rule because section 2.2 is the only definition of
// CiString and String.
//
// A CiString is a "Case Insensitive String" (section 2.2), and section 7.28
// says an IdToken "is a case insensitive string". Value and String return
// the value with the case as received. Compare with Equal, for example
// [CiString20Type.Equal] or [IdToken.Equal], not with ==: Equal ignores the
// case of the letters A-Z and a-z, while == compares case-sensitively. For
// example, the idTags "RFID-ABC123" and "rfid-abc123" are Equal.
//
// For the same reason, a Go map with a CiString type or [IdToken] as its
// key, such as map[IdToken]IdTagInfo for a Local Authorization List, keeps
// "RFID-ABC123" and "rfid-abc123" as two keys. For a key that ignores case,
// use strings.ToLower(token.String()) as the map key.
//
// # Value methods
//
// Value returns the value in its spec type. A primitive spec type returns a
// Go value: a string for each CiString type, an int32 for [Integer] and a
// [time.Time] for [DateTime]. [IdToken.Value] returns CiString20Type, its
// field type in section 7.28, so the type guarantee and Equal stay with the
// value. On the classes KeyValue (section 7.29) and SampledValue (section
// 7.43), Value is the accessor of the spec field named value, like every
// other field accessor: [KeyValue.Value] returns *CiString500Type and
// [SampledValue.Value] returns string (String). [Decimal] has no Value
// method, because the field type decimal has no exact Go type:
// [Decimal.String] returns the exact value and [Decimal.Float64] converts
// it.
//
// # Comparing values
//
// == is correct for [Integer], [Decimal], [DateTime] and every
// enumeration. Decimal and DateTime store one canonical form, so == is
// true for the same number or the same point in time: "8.10" and "8.1" are
// ==, and so are "2024-01-15T15:30:00+05:00" and "2024-01-15T10:30:00Z". On
// a CiString type and IdToken, == compares case-sensitively, so use Equal.
//
// Do not use == on a class. IdTagInfo, AuthorizationData, KeyValue,
// SampledValue and ChargingSchedulePeriod keep each optional field as a
// pointer to a private copy, so == compares the pointers: two values with
// the same fields are not == when an optional field is set. MeterValue,
// ChargingSchedule and ChargingProfile hold a list, so == does not compile
// for them. To compare two values of a class, compare the accessors one by
// one; for an optional field, check for nil first, then compare the
// values. The package has no Equal method on classes, because the spec
// defines no equality of classes.
//
// # Errors
//
// A constructor returns an error only when the spec gives it a rule to check,
// or when the value hits a package limit (see [ErrInvalidValue]). [NewIdToken]
// (section 7.28) and [NewKeyValue] (section 7.29) take values that are already
// checked and add no rule of their own, so they return no error. Every other
// New<Type> function and every Parse<Type> function returns an error, and its
// godoc lists the errors in one layout: a sentence that starts "It returns",
// followed by a list of the rules it checks, each with its spec section. The
// sentence names the sentinel error that the errors wrap, or each rule names it
// when the rules differ. Notes, such as the canonical form or the size of the
// input, follow the list.
//
// Each validation failure is a [*ValidationError]. It names the field
// (Field), the OCPP type (Type), the rejected value (Value), the rule
// (Rule) and the spec section (Section), and wraps [ErrInvalidValue] or
// [ErrEmptyValue], so [errors.Is] works. One rule decides which: an empty
// input where the spec does not allow an empty value wraps ErrEmptyValue,
// and any other wrong input wraps ErrInvalidValue. A package limit, a
// value that the spec allows but that the package cannot hold, such as a
// leap second (second 60 at 23:59 UTC), also wraps ErrInvalidValue: its
// Section is empty and its Rule starts with "package limit: ". The decimal
// notation of [NewDecimal] also has an empty Section, because no section
// defines it; its Rule starts with "decimal notation: ". This holds for every
// constructor and Parse function, for example NewDateTime(""),
// NewDecimal(""), ParseChargePointStatus("") and a required class field
// that is not set. A CiString can be empty, so NewCiString20Type("")
// returns no error. Use [errors.AsType] or [errors.As] to read one error,
// and [ValidationErrors] to read every error that a constructor such as
// [NewChargingProfile] joins.
//
// The error text ([ValidationError.Error]) follows the Go convention for error
// strings: it starts in lower case and has no final period. It drops a leading
// "Required." or "Optional." from the rule, because the error already says the
// value is empty or invalid. ValidationError.Rule keeps the exact spec text,
// with any package note after it in square brackets, as in "<spec text> [errata
// v4.0 item 4.17]". The error text never includes the rejected value, only its
// length in bytes: the value can be an idTag (an RFID token) or an input of any
// size, and the application decides whether to show or log
// ValidationError.Value.
//
// The package only reports errors: it never panics, logs or exits, so the
// application decides what to do. A nil error means that the value passed
// every rule that the package checks; rules that the spec states for a
// message, not for a type, are checked by the message library. Two types
// store one canonical form of the input: DateTime stores the same point in
// time in UTC (fraction digits after the 9th must be zeros, so no value is
// rounded), and Decimal stores the same number without a plus sign or
// redundant zeros ("+08.10" becomes "8.1"). [Decimal.Float64] returns the
// nearest float64, and an error instead of an infinity or 0 when the value
// is outside the float64 range.
//
// # Zero values
//
// A value that no constructor built is the Go zero value. The zero values
// of [IdTagInfo], [MeterValue], [ChargingSchedule] and [ChargingProfile]
// break the spec, because a required field has no value (sections 7.27,
// 7.33, 7.13 and 7.8). Always build these types with their constructor.
// The zero value of every other struct type is a valid value under the
// spec, for example an empty CiString20Type (section 7.15) or the Integer
// 0. The zero value of an enumeration is the empty string, which is not a
// value of any enumeration: IsValid returns false, so use Parse<Type> or a
// named constant. No method panics on a zero value.
//
// A function that receives one of these four classes from other code, and
// cannot be sure a constructor built it, can detect the zero value from a
// required field. A value from the constructor never matches:
//   - [IdTagInfo]: !info.Status().IsValid()
//   - [MeterValue]: len(meterValue.SampledValue()) == 0
//   - [ChargingSchedule]: !schedule.ChargingRateUnit().IsValid()
//   - [ChargingProfile]: !profile.ChargingProfileKind().IsValid()
//
// The zero value of [DateTime] is a valid value: 0001-01-01T00:00:00Z, the
// zero value of [time.Time]. So a required dateTime field that is not set,
// such as MeterValueFields.Timestamp (section 7.33), passes the check of
// its constructor with that point in time. Always set it.
//
// # Size of input
//
// The spec states no maximum length for the lists chargingSchedulePeriod
// (section 7.13) and sampledValue (section 7.33), or for the String
// SampledValue.value (section 7.43). The constructors accept input of any
// size, check every entry and report one *ValidationError for each rule
// that fails, so time, memory and the number of errors grow with the
// input. The package adds no limit that the spec does not state: limits
// such as the configuration key ChargingScheduleMaxPeriods (section 9.4.3)
// are Charge Point settings, not rules of the types. Limit the size of
// untrusted input before you call a constructor, for example in the
// transport layer.
//
// The list getters [ChargingSchedule.ChargingSchedulePeriod] and
// [MeterValue.SampledValue] return a new copy on each call, so call them
// once and keep the result instead of calling them for each index in a
// loop.
//
// # Concurrency
//
// Values are immutable after construction: fields are unexported, methods
// have value receivers, and accessors return copies. A value is therefore
// safe for concurrent use by multiple goroutines.
//
// # Spec citations
//
// The godoc of every type, constructor and enumeration value cites the
// OCPP 1.6 Edition 2 section it implements and quotes the spec text in
// double quotes, exactly as the spec prints it. Each type ends with a line
// such as "Spec: OCPP 1.6 Edition 2, section 7.13 ChargingSchedule." Each
// constructor lists the spec rules it checks, with the section of each
// rule. Where errata v4.0 changes the text, the godoc uses the errata text
// and names the errata item. Rules that the spec states for a message, not
// for a type, are named as not checked here.
//
// # Security Whitepaper
//
// "Improved security for OCPP 1.6-J", Edition 4, adds security to OCPP
// 1.6-J: certificate management, security events, secure firmware update
// and log upload. Its section 6 (Datatypes) defines types that this package
// also implements. The whitepaper takes most of them from OCPP 2.0.1, so
// their names end in "EnumType", like FirmwareStatusEnumType. The package
// keeps those names, which differ from the OCPP 1.6 names, such as
// [FirmwareStatus].
//
// The whitepaper numbers its sections from 1, like OCPP 1.6 Edition 2.
// The godoc of a whitepaper type ends with a line such as "Spec: Improved
// security for OCPP 1.6-J, Edition 4, section 6.9 FirmwareType." In a
// [ValidationError], the Section of a whitepaper rule starts with
// "Security ", for example "Security 6.9", and Error prints it as "OCPP 1.6
// Security section 6.9". A Section without that prefix is a section of OCPP
// 1.6 Edition 2.
//
// The whitepaper types:
//
//   - [CiString40Type] and [CiString128Type] (sections 6.5 and 6.6):
//     "Generic case insensitive string" of 40 and 128 characters. They
//     follow the same rules as the OCPP 1.6 CiString types: printable ASCII
//     (OCPP 1.6 section 2.2), a maximum length, and an empty value is
//     valid.
//   - 14 enumerations, with the same pattern as the OCPP 1.6
//     enumerations: [CertificateSignedStatusEnumType],
//     [CertificateStatusEnumType], [CertificateUseEnumType],
//     [DeleteCertificateStatusEnumType], [FirmwareStatusEnumType],
//     [GenericStatusEnumType], [GetInstalledCertificateStatusEnumType],
//     [HashAlgorithmEnumType], [LogEnumType], [LogStatusEnumType],
//     [MessageTriggerEnumType], [TriggerMessageStatusEnumType],
//     [UpdateFirmwareStatusEnumType] and [UploadLogStatusEnumType]
//     (sections 6.2 to 6.19). Their Parse<Type> errors have the Section
//     "Security 6.N".
//   - [CertificateHashDataType] (section 6.1), [FirmwareType] (section
//     6.9) and [LogParametersType] (section 6.14): the classes, built like
//     the OCPP 1.6 classes with New<Class>(<Class>Fields). A field of field
//     type string[0..N], such as location of FirmwareType, is a Go string;
//     its constructor checks the maximum length in characters, and the
//     error has the Type "string" and the field type, such as
//     "string[0..512]", as Rule. The value must also be printable ASCII
//     (section 2.2); a PEM certificate field also accepts CR and LF.
//     CertificateHashDataType also checks the
//     hex format that section 6.1 states for its hashes and serial number.
package ocpp16types
