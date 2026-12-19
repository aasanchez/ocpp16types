//go:build bench

package benchmark

import (
	"strconv"
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

// Benchmarks are opt-in; run with `make test-bench`.

const (
	// ciString255Length and ciString500Length are the maximum lengths of
	// CiString255Type and CiString500Type.
	ciString255Length = 255
	ciString500Length = 500
	// ciString128Length is the maximum length of CiString128Type (Security
	// Whitepaper section 6.6).
	ciString128Length = 128
	integerRange      = 1 << 20
	integerSample     = 12345
	ciStringSample    = "RFID-ABC123"
	sampleTimestamp   = "2025-01-02T15:00:00Z"
)

func BenchmarkNewCiString20Type(b *testing.B) {
	b.ReportAllocs()

	const sample = "RFID-ABC1234567890"

	for b.Loop() {
		_, err := st.NewCiString20Type(sample)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewCiString20Type_InvalidNonASCII(b *testing.B) {
	b.ReportAllocs()

	const sample = "bad\x01value"

	for b.Loop() {
		_, _ = st.NewCiString20Type(sample)
	}
}

func BenchmarkNewCiString25Type(b *testing.B) {
	b.ReportAllocs()

	const sample = "RFID-ABC1234567890123"

	for b.Loop() {
		_, err := st.NewCiString25Type(sample)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewCiString50Type(b *testing.B) {
	b.ReportAllocs()

	const sample = "RFID-ABC12345678901234567890123456789012"

	for b.Loop() {
		_, err := st.NewCiString50Type(sample)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewCiString255Type(b *testing.B) {
	b.ReportAllocs()

	long := make([]byte, ciString255Length)
	for i := range long {
		long[i] = 'A'
	}

	for b.Loop() {
		_, err := st.NewCiString255Type(string(long))
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewCiString500Type(b *testing.B) {
	b.ReportAllocs()

	long := make([]byte, ciString500Length)
	for i := range long {
		long[i] = 'B'
	}

	for b.Loop() {
		_, err := st.NewCiString500Type(string(long))
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkNewCiString128Type builds a SHA-512 hash in hexbinary format,
// the longest issuerNameHash (Security Whitepaper section 6.1).
func BenchmarkNewCiString128Type(b *testing.B) {
	b.ReportAllocs()

	long := make([]byte, ciString128Length)
	for i := range long {
		long[i] = 'F'
	}

	for b.Loop() {
		_, err := st.NewCiString128Type(string(long))
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCiString20TypeString(b *testing.B) {
	b.ReportAllocs()

	cs, _ := st.NewCiString20Type(ciStringSample)

	for b.Loop() {
		_ = cs.String()
	}
}

func BenchmarkCiString20TypeValue(b *testing.B) {
	b.ReportAllocs()

	cs, _ := st.NewCiString20Type(ciStringSample)

	for b.Loop() {
		_ = cs.Value()
	}
}

func BenchmarkCiString20TypeEqual(b *testing.B) {
	b.ReportAllocs()

	upper, _ := st.NewCiString20Type("RFID-ABC123")
	lower, _ := st.NewCiString20Type("rfid-abc123")

	for b.Loop() {
		_ = upper.Equal(lower)
	}
}

func BenchmarkNewInteger(b *testing.B) {
	b.ReportAllocs()

	var value int

	for b.Loop() {
		_, err := st.NewInteger(value % integerRange)
		if err != nil {
			b.Fatal(err)
		}

		value++
	}
}

func BenchmarkIntegerString(b *testing.B) {
	b.ReportAllocs()

	val, _ := st.NewInteger(integerSample)

	for b.Loop() {
		_ = val.String()
	}
}

func BenchmarkIntegerValue(b *testing.B) {
	b.ReportAllocs()

	val, _ := st.NewInteger(integerSample)

	for b.Loop() {
		_ = val.Value()
	}
}

func BenchmarkNewInteger_ParseStrings(b *testing.B) {
	b.ReportAllocs()

	inputs := []string{
		"0",
		"123",
		"65535",
		"86400",
		"2147483647",
		"2147483648",
		"-1",
		"-2147483648",
		"-2147483649",
	}

	var index int

	for b.Loop() {
		number, _ := strconv.Atoi(inputs[index%len(inputs)])
		_, _ = st.NewInteger(number)

		index++
	}
}

func BenchmarkNewDateTime(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_, err := st.NewDateTime(sampleTimestamp)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDateTimeString(b *testing.B) {
	b.ReportAllocs()

	dt, _ := st.NewDateTime(sampleTimestamp)

	for b.Loop() {
		_ = dt.String()
	}
}

func BenchmarkNewIdToken(b *testing.B) {
	b.ReportAllocs()

	ci, _ := st.NewCiString20Type(ciStringSample)

	for b.Loop() {
		_ = st.NewIdToken(ci)
	}
}

func BenchmarkNewIdTagInfo(b *testing.B) {
	b.ReportAllocs()

	fields := st.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      st.AuthorizationStatusAccepted,
	}

	for b.Loop() {
		_, err := st.NewIdTagInfo(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewIdTagInfoAllFields(b *testing.B) {
	b.ReportAllocs()

	expiry, _ := st.NewDateTime(sampleTimestamp)
	ci, _ := st.NewCiString20Type("PARENT-1")
	parent := st.NewIdToken(ci)

	fields := st.IdTagInfoFields{
		ExpiryDate:  &expiry,
		ParentIdTag: &parent,
		Status:      st.AuthorizationStatusAccepted,
	}

	for b.Loop() {
		_, err := st.NewIdTagInfo(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
