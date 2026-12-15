package strutil

import (
	"errors"
	"testing"
)

func TestRangeError(t *testing.T) {
	err := &RangeError{Msg: "test"}
	if err.Error() != "test" {
		t.Errorf("got %q", err.Error())
	}
}

func TestCheckBounds(t *testing.T) {
	tests := []struct {
		s          string
		start, end int
		incl, excl int
	}{
		{"", 0, 0, -1, 0},
		{"a", 0, 1, 1, 1},
		{"a", 0, -1, 1, 1},
		{"a", 0, 0, -1, 0},
		{"a", 1, 1, -1, 1},
		{"a", -1, 1, -1, -1},
		{"a", 0, 2, -1, -1},
	}
	for _, tt := range tests {
		if got := CheckBoundsIncl(tt.s, tt.start, tt.end); got != tt.incl {
			t.Errorf("CheckBoundsIncl(%q, %d, %d) = %d, want %d", tt.s, tt.start, tt.end, got, tt.incl)
		}
		if got := CheckBoundsExcl(tt.s, tt.start, tt.end); got != tt.excl {
			t.Errorf("CheckBoundsExcl(%q, %d, %d) = %d, want %d", tt.s, tt.start, tt.end, got, tt.excl)
		}
		got, err := CheckBoundsStrict(tt.s, tt.start, tt.end)
		if tt.excl >= 0 && (err != nil || got != tt.excl) {
			t.Errorf("CheckBoundsStrict(%q, %d, %d) = %d, %v, want %d", tt.s, tt.start, tt.end, got, err, tt.excl)
		}
	}
}

func TestCheckBoundsStrictErrors(t *testing.T) {
	tests := []struct {
		start, end int
		msg        string
	}{
		{-1, 1, "start -1 out of range <0; 1)"},
		{0, 2, "end 2 out of range <0; 1)"},
	}
	for _, tt := range tests {
		_, err := CheckBoundsStrict("a", tt.start, tt.end)
		var rerr *RangeError
		if !errors.As(err, &rerr) || rerr.Error() != tt.msg {
			t.Errorf("CheckBoundsStrict(\"a\", %d, %d) error = %v, want %q", tt.start, tt.end, err, tt.msg)
		}
	}
}
