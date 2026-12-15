package strutil

import "testing"

func TestIsSpace(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"", true}, {" ", true}, {"  ", true}, {"a", false}, {" a", false},
	}
	for _, tt := range tests {
		if got := IsSpace(tt.s); got != tt.want {
			t.Errorf("IsSpace(%q) = %v", tt.s, got)
		}
	}
}

func TestIsWhitespace(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"", true}, {" ", true}, {" \t\r\n", true}, {"a", false}, {" \t\r\na", false},
	}
	for _, tt := range tests {
		if got := IsWhitespace(tt.s); got != tt.want {
			t.Errorf("IsWhitespace(%q) = %v", tt.s, got)
		}
	}
}

func TestStrLen(t *testing.T) {
	tests := []struct {
		s    []byte
		end  int
		want int
	}{
		{nil, -1, 0},
		{[]byte("ab\x00c"), -1, 2},
		{[]byte("ab\x00c"), 1, 1},
		{[]byte("abc"), -1, 3},
		{[]byte("abc"), 10, 3},
	}
	for _, tt := range tests {
		if got := StrLen(tt.s, tt.end); got != tt.want {
			t.Errorf("StrLen(%q, %d) = %d, want %d", tt.s, tt.end, got, tt.want)
		}
	}
}
