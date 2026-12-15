package strutil

import (
	"strings"
	"testing"
)

func newBuilder(s string) *strings.Builder {
	var b strings.Builder
	b.WriteString(s)
	return &b
}

func TestStrWithin(t *testing.T) {
	tests := []struct {
		s          string
		start, end int
		want       string
	}{
		{"", 0, 0, ""},
		{"", -1, 0, ""},
		{"", 1, 0, ""},
		{" a ", 1, 2, "a"},
		{" a ", 1, -1, "a "},
	}
	for _, tt := range tests {
		b := newBuilder(tt.s)
		if got := StrWithin(b, tt.start, tt.end); got != tt.want {
			t.Errorf("StrWithin(%q, %d, %d) = %q, want %q", tt.s, tt.start, tt.end, got, tt.want)
		}
	}
}

func TestStrWithout(t *testing.T) {
	tests := []struct {
		name string
		fn   func(*strings.Builder) string
		s    string
		want string
	}{
		{"both", StrWithoutWhitespace, "", ""},
		{"both", StrWithoutWhitespace, " ", ""},
		{"both", StrWithoutWhitespace, " a ", "a"},
		{"leading", StrWithoutLeadingWhitespace, "", ""},
		{"leading", StrWithoutLeadingWhitespace, " ", ""},
		{"leading", StrWithoutLeadingWhitespace, " a ", "a "},
		{"trailing", StrWithoutTrailingWhitespace, "", ""},
		{"trailing", StrWithoutTrailingWhitespace, " ", ""},
		{"trailing", StrWithoutTrailingWhitespace, " a ", " a"},
	}
	for _, tt := range tests {
		if got := tt.fn(newBuilder(tt.s)); got != tt.want {
			t.Errorf("%s(%q) = %q, want %q", tt.name, tt.s, got, tt.want)
		}
	}
}

func TestStrWithinResetsBuilder(t *testing.T) {
	b := newBuilder(" a ")
	s := StrWithin(b, 1, 2)
	b.WriteString("xyz")
	if s != "a" || b.String() != "xyz" {
		t.Errorf("got %q and builder %q", s, b.String())
	}
}
