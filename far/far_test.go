package far

import "testing"

func TestConvert(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"من", "mn"},
		{"پدر", "pdr"},
		{"سلام", "sl’m"},
		{"", ""},
	} {
		if got, err := Convert(tc.input); err != nil || got != tc.want {
			t.Errorf("Convert(%q) = %q, %v; want %q", tc.input, got, err, tc.want)
		}
	}
}

func TestUnmappedRune(t *testing.T) {
	if _, err := Convert("من🙂"); err == nil {
		t.Error("expected an error for an unmapped rune")
	}
}
