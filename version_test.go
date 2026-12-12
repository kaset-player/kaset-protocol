package protocol

import "testing"

func TestParseAndCompareVersion(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"0.2.0", "0.2.1", -1},
		{"v0.2.2", "0.2.2", 0},
		{"0.2.2", "0.2.1", 1},
		{"0.2.0-preview.1", "0.2.0", -1},
		{"1.0.0", "0.9.9", 1},
	} {
		got, err := CompareVersion(tc.a, tc.b)
		if err != nil || got != tc.want {
			t.Fatalf("CompareVersion(%q, %q) = (%d, %v), want %d", tc.a, tc.b, got, err, tc.want)
		}
	}

	for _, bad := range []string{"", "dev", "0.2", "01.2.3", "0.2.x", "0.2.0-"} {
		if _, err := ParseVersion(bad); err == nil {
			t.Fatalf("ParseVersion(%q) unexpectedly succeeded", bad)
		}
	}

	if !IsBelowVersion("0.1.9", "0.2.0") || !IsBelowVersion("", "0.2.0") {
		t.Fatal("expected old and missing versions to be below 0.2.0")
	}
	if IsBelowVersion("0.2.0", "0.2.0") || IsBelowVersion("0.2.2", "0.2.0") || IsBelowVersion("dev", "0.2.0") {
		t.Fatal("unexpected IsBelowVersion true result")
	}
}
