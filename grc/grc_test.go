package grc

import "testing"

func TestConvert(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"Αθήνα", "Athína"},
		{"Μπάλα", "Bála"},
		{"ά", "á"},
		{"α\u0301", "á"},
		{"", ""},
	} {
		if got, err := Convert(tc.input); err != nil || got != tc.want {
			t.Errorf("Convert(%q) = %q, %v; want %q", tc.input, got, err, tc.want)
		}
	}
}
