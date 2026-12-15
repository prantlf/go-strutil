package strutil

import "testing"

func TestCompareStrWithin(t *testing.T) {
	tests := []struct {
		l, r         string
		startR, endR int
		want         int
	}{
		{"", "", 0, 0, 0},
		{"", "a", 0, 1, -1},
		{"a", "", 0, 0, 1},
		{"a", "b", 0, 1, -1},
		{"a", "a", 0, -1, 0},
		{"b", "a", 0, 1, 1},
		{"a", " a", 1, 2, 0},
		{"a", "a ", 0, 1, 0},
	}
	for _, tt := range tests {
		if got := CompareStrWithin(tt.l, tt.r, tt.startR, tt.endR); got != tt.want {
			t.Errorf("CompareStrWithin(%q, %q, %d, %d) = %d, want %d", tt.l, tt.r, tt.startR, tt.endR, got, tt.want)
		}
	}
}

func TestCompareStr2Within(t *testing.T) {
	tests := []struct {
		l            string
		startL, endL int
		r            string
		startR, endR int
		want         int
	}{
		{"", 0, 0, "", 0, 0, 0},
		{"", 0, 0, "a", 0, 1, -1},
		{"a", 0, 1, "", 0, 0, 1},
		{"a", 0, 1, "b", 0, 1, -1},
		{"a", 0, -1, "a", 0, -1, 0},
		{"b", 0, 1, "a", 0, 1, 1},
		{" a", 1, 2, "a", 0, 1, 0},
		{"a ", 0, 1, "a", 0, 1, 0},
	}
	for _, tt := range tests {
		if got := CompareStr2Within(tt.l, tt.startL, tt.endL, tt.r, tt.startR, tt.endR); got != tt.want {
			t.Errorf("CompareStr2Within(%q, %d, %d, %q, %d, %d) = %d, want %d", tt.l, tt.startL, tt.endL, tt.r, tt.startR, tt.endR, got, tt.want)
		}
	}
}
