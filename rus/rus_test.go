package rus

import "testing"

func TestOutputModes(t *testing.T) {
	for _, tc := range []struct{ input, international, swedish string }{
		{"Москва", "Moskva", "Moskva"},
		{"Жук", "Zhuk", "Zjuk"},
		{"Яков", "Yakov", "Jakov"},
		{"Чай", "Chay", "Tjaj"},
		{"Шах", "Shakh", "Sjach"},
	} {
		for _, mode := range []struct {
			swedish bool
			want    string
		}{{false, tc.international}, {true, tc.swedish}} {
			got, err := NewTranslit(mode.swedish).Convert(tc.input)
			if err != nil || got != mode.want {
				t.Errorf("Convert(%q), Swedish=%t: got %q, %v; want %q", tc.input, mode.swedish, got, err, mode.want)
			}
		}
	}
}
