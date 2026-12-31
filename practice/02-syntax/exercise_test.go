package syntax

import "testing"

func TestParseInt(t *testing.T) {
	for _, tc := range []struct {
		text    string
		want    int
		wantErr bool
	}{
		{"0", 0, false},
		{"  +42\t", 42, false},
		{"-17", -17, false},
		{"008", 8, false},
		{"", 0, true},
		{"  ", 0, true},
		{"12a", 0, true},
		{"1 2", 0, true},
		{"999999999999999999999999", 0, true},
	} {
		got, err := ParseInt(tc.text)
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("ParseInt(%q) = (%d, %v), want (%d, error=%t)", tc.text, got, err, tc.want, tc.wantErr)
		}
	}
}
