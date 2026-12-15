package strutil

import "testing"

func TestSkipSpaceWithin(t *testing.T) {
	tests := []struct {
		s          string
		start, end int
		want       int
	}{
		{"", 0, 0, 0},
		{"a", 0, 1, 0},
		{" ", 0, 1, 1},
		{" ", 0, -1, 1},
		{"  ", 0, -1, 2},
		{"  a", 0, -1, 2},
	}
	for _, tt := range tests {
		if got := SkipSpaceWithin(tt.s, tt.start, tt.end); got != tt.want {
			t.Errorf("SkipSpaceWithin(%q, %d, %d) = %d, want %d", tt.s, tt.start, tt.end, got, tt.want)
		}
	}
}

func TestSkipWhitespaceWithin(t *testing.T) {
	tests := []struct {
		s          string
		start, end int
		want       int
	}{
		{"", 0, 0, 0},
		{"a", 0, 1, 0},
		{" ", 0, 1, 1},
		{" ", 0, -1, 1},
		{" \t\r\n", 0, -1, 4},
		{" \t\r\na", 0, -1, 4},
	}
	for _, tt := range tests {
		if got := SkipWhitespaceWithin(tt.s, tt.start, tt.end); got != tt.want {
			t.Errorf("SkipWhitespaceWithin(%q, %d, %d) = %d, want %d", tt.s, tt.start, tt.end, got, tt.want)
		}
	}
}
