package strutil

import "testing"

func TestAvoidSpaceWithin(t *testing.T) {
	tests := []struct {
		s            string
		start, end   int
		wantS, wantE int
	}{
		{"", 0, 0, 0, 0},
		{"a", 0, 1, 0, 1},
		{" ", 0, 1, 1, 1},
		{" ", 0, -1, 1, 1},
		{"  ", 0, -1, 2, 2},
		{"  a", 0, -1, 2, 3},
	}
	for _, tt := range tests {
		s, e := AvoidSpaceWithin(tt.s, tt.start, tt.end)
		if s != tt.wantS || e != tt.wantE {
			t.Errorf("AvoidSpaceWithin(%q, %d, %d) = %d, %d, want %d, %d", tt.s, tt.start, tt.end, s, e, tt.wantS, tt.wantE)
		}
	}
}

func TestAvoidWhitespaceWithin(t *testing.T) {
	tests := []struct {
		s            string
		start, end   int
		wantS, wantE int
	}{
		{"", 0, 0, 0, 0},
		{"a", 0, 1, 0, 1},
		{" \t\r\n", 0, 4, 4, 4},
		{" \t\r\n", 0, -1, 4, 4},
		{" \t\r\na", 0, -1, 4, 5},
	}
	for _, tt := range tests {
		s, e := AvoidWhitespaceWithin(tt.s, tt.start, tt.end)
		if s != tt.wantS || e != tt.wantE {
			t.Errorf("AvoidWhitespaceWithin(%q, %d, %d) = %d, %d, want %d, %d", tt.s, tt.start, tt.end, s, e, tt.wantS, tt.wantE)
		}
	}
}
