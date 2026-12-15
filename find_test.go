package strutil

import "testing"

type withinCase struct {
	s, p       string
	start, end int
}

func TestStartsWithWithin(t *testing.T) {
	tests := []struct {
		withinCase
		want bool
	}{
		{withinCase{"", "a", 0, -1}, false},
		{withinCase{"a", "a", 0, -1}, true},
		{withinCase{"ab", "ab", 0, -1}, true},
		{withinCase{" a", "a", 1, -1}, true},
		{withinCase{"a ", "a", 1, -1}, false},
		{withinCase{"a", "a", 1, -1}, false},
	}
	for _, tt := range tests {
		if got := StartsWithWithin(tt.s, tt.p, tt.start, tt.end); got != tt.want {
			t.Errorf("StartsWithWithin(%+v) = %v", tt.withinCase, got)
		}
	}
}

func TestEndsWithWithin(t *testing.T) {
	tests := []struct {
		withinCase
		want bool
	}{
		{withinCase{"", "a", 0, -1}, false},
		{withinCase{"a", "a", 0, -1}, true},
		{withinCase{"ab", "ab", 0, -1}, true},
		{withinCase{"a ", "a", 0, 1}, true},
		{withinCase{"a ", "a", 1, -1}, false},
		{withinCase{"a", "a", 1, -1}, false},
	}
	for _, tt := range tests {
		if got := EndsWithWithin(tt.s, tt.p, tt.start, tt.end); got != tt.want {
			t.Errorf("EndsWithWithin(%+v) = %v", tt.withinCase, got)
		}
	}
}

func TestCountWithin(t *testing.T) {
	tests := []struct {
		withinCase
		want int
	}{
		{withinCase{"", "a", 0, 0}, 0},
		{withinCase{"a", "a", 0, 1}, 1},
		{withinCase{"a", "a", 0, -1}, 1},
		{withinCase{"aa", "a", 0, -1}, 2},
		{withinCase{"a ", "a", 1, -1}, 0},
		{withinCase{"a", "a", 1, -1}, 0},
		{withinCase{"aaa", "aa", 0, -1}, 1},
	}
	for _, tt := range tests {
		if got := CountWithin(tt.s, tt.p, tt.start, tt.end); got != tt.want {
			t.Errorf("CountWithin(%+v) = %d, want %d", tt.withinCase, got, tt.want)
		}
	}
}

func TestIndexWithin(t *testing.T) {
	tests := []struct {
		withinCase
		first, last int
	}{
		{withinCase{"", "a", 0, -1}, -1, -1},
		{withinCase{"aba", "a", 0, -1}, 0, 2},
		{withinCase{"aba", "a", 1, -1}, 2, 2},
		{withinCase{"aba", "a", 0, 2}, 0, 0},
		{withinCase{"abab", "ab", 1, 3}, -1, -1},
		{withinCase{"ab", "bc", 0, -1}, -1, -1},
		{withinCase{"abcd", "bc", 0, 2}, -1, -1},
		{withinCase{"abcd", "bc", 2, -1}, -1, -1},
	}
	for _, tt := range tests {
		if got := IndexWithin(tt.s, tt.p, tt.start, tt.end); got != tt.first {
			t.Errorf("IndexWithin(%+v) = %d, want %d", tt.withinCase, got, tt.first)
		}
		if got := LastIndexWithin(tt.s, tt.p, tt.start, tt.end); got != tt.last {
			t.Errorf("LastIndexWithin(%+v) = %d, want %d", tt.withinCase, got, tt.last)
		}
	}
}

func TestByteWithin(t *testing.T) {
	tests := []struct {
		s           string
		start, end  int
		index, last int
		count       int
	}{
		{"", 0, 0, -1, -1, 0},
		{"a", 0, 1, 0, 0, 1},
		{"a", 0, -1, 0, 0, 1},
		{" a", 0, -1, 1, 1, 1},
		{"a ", 0, -1, 0, 0, 1},
		{"aa", 0, -1, 0, 1, 2},
		{"a ", 1, -1, -1, -1, 0},
		{"a", 1, -1, -1, -1, 0},
	}
	for _, tt := range tests {
		if got := IndexByteWithin(tt.s, 'a', tt.start, tt.end); got != tt.index {
			t.Errorf("IndexByteWithin(%q, %d, %d) = %d, want %d", tt.s, tt.start, tt.end, got, tt.index)
		}
		if got := LastIndexByteWithin(tt.s, 'a', tt.start, tt.end); got != tt.last {
			t.Errorf("LastIndexByteWithin(%q, %d, %d) = %d, want %d", tt.s, tt.start, tt.end, got, tt.last)
		}
		if got := CountByteWithin(tt.s, 'a', tt.start, tt.end); got != tt.count {
			t.Errorf("CountByteWithin(%q, %d, %d) = %d, want %d", tt.s, tt.start, tt.end, got, tt.count)
		}
	}
}
