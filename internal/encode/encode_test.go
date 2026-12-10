package encode

import (
	"errors"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	if Version != 1 {
		t.Errorf("Version = %d, want 1", Version)
	}
	if MaxComponentLength != 200 {
		t.Errorf("MaxComponentLength = %d, want 200", MaxComponentLength)
	}
}

func TestEncodeExamples(t *testing.T) {
	cases := map[string]string{
		"freebsd:14.5-RELEASE@sha256:0000": "freebsd_3A14.5-RELEASE_40sha256_3A0000",
		"a_b:1.0":                          "a_5Fb_3A1.0",
		"a/b@c#d":                          "a_2Fb_40c_23d",
		"café:1":                           "caf_C3_A9_3A1",
	}
	for identity, want := range cases {
		got, err := Encode(identity)
		if err != nil {
			t.Fatalf("Encode(%q) error: %v", identity, err)
		}
		if got != want {
			t.Errorf("Encode(%q) = %q, want %q", identity, got, want)
		}
	}
}

func TestEncodeLeavesWhitelistedBytesAlone(t *testing.T) {
	identity := "AZaz09.-"
	got, err := Encode(identity)
	if err != nil {
		t.Fatalf("Encode error: %v", err)
	}
	if got != identity {
		t.Errorf("Encode(%q) = %q, want it unchanged", identity, got)
	}
}

func TestEncodeRejectsEmptyIdentity(t *testing.T) {
	if _, err := Encode(""); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("Encode(\"\") error = %v, want ErrInvalidIdentity", err)
	}
}

func TestEncodeRejectsInvalidUTF8(t *testing.T) {
	if _, err := Encode(string([]byte{0xC3})); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("Encode(invalid UTF-8) error = %v, want ErrInvalidIdentity", err)
	}
}

func TestEncodeRejectsDotComponents(t *testing.T) {
	for _, identity := range []string{".", ".."} {
		if _, err := Encode(identity); !errors.Is(err, ErrInvalidIdentity) {
			t.Errorf("Encode(%q) error = %v, want ErrInvalidIdentity", identity, err)
		}
	}
}

func TestEncodeBudget(t *testing.T) {
	identity := strings.Repeat("a", MaxComponentLength)
	encoded, err := Encode(identity)
	if err != nil {
		t.Fatalf("Encode at the budget error: %v", err)
	}
	if len(encoded) != MaxComponentLength {
		t.Errorf("encoded length = %d, want %d", len(encoded), MaxComponentLength)
	}

	over := strings.Repeat("a", MaxComponentLength+1)
	if _, err := Encode(over); !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("Encode over the budget error = %v, want ErrBudgetExceeded", err)
	}
}

func TestEncodeBudgetCountsExpansion(t *testing.T) {
	identity := strings.Repeat(":", 67)
	if _, err := Encode(identity); !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("Encode(67 colons) error = %v, want ErrBudgetExceeded", err)
	}
}

func TestRoundTrip(t *testing.T) {
	identities := []string{
		"freebsd:14.5-RELEASE@sha256:0000",
		"a_b:1.0",
		"a/b@c#d",
		"café:1",
		"localhost:5000/team/image:tag@sha256:deadbeef",
		"UPPER_and.lower-9",
		"日本語:latest",
	}
	for _, identity := range identities {
		encoded, err := Encode(identity)
		if err != nil {
			t.Fatalf("Encode(%q) error: %v", identity, err)
		}
		decoded, err := Decode(encoded)
		if err != nil {
			t.Fatalf("Decode(%q) error: %v", encoded, err)
		}
		if decoded != identity {
			t.Errorf("round trip = %q, want %q", decoded, identity)
		}
	}
}

func TestEncodeIsCollisionFree(t *testing.T) {
	identities := []string{
		"a:b", "a_3Ab", "a_5Fb", "a_3ab", "a_-b", "a/b", "a.b",
		"café:1", "caf_C3_A9_3A1", "_", "__", "_5F",
	}
	seen := make(map[string]string, len(identities))
	for _, identity := range identities {
		encoded, err := Encode(identity)
		if err != nil {
			t.Fatalf("Encode(%q) error: %v", identity, err)
		}
		if other, clash := seen[encoded]; clash && other != identity {
			t.Errorf("identities %q and %q share the encoding %q", other, identity, encoded)
		}
		seen[encoded] = identity
	}
}

func TestDecodeNonCanonicalInput(t *testing.T) {
	decoded, err := Decode("_41")
	if err != nil {
		t.Fatalf("Decode(_41) error: %v", err)
	}
	if decoded != "A" {
		t.Errorf("Decode(_41) = %q, want %q", decoded, "A")
	}
}

func TestDecodeMalformedInput(t *testing.T) {
	cases := []string{
		"",
		"_",
		"_4",
		"_G4",
		"_4G",
		"_4g",
		"a_3a",
		"a/b",
		"_C3",
		".",
		"..",
	}
	for _, component := range cases {
		if _, err := Decode(component); !errors.Is(err, ErrInvalidIdentity) {
			t.Errorf("Decode(%q) error = %v, want ErrInvalidIdentity", component, err)
		}
	}
}
