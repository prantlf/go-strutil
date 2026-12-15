package strutil

import "testing"

func TestReplaceByte(t *testing.T) {
	tests := []struct{ s, want string }{
		{"", ""}, {"c", "c"}, {"cd", "cd"}, {"a", "b"}, {"aa", "bb"}, {"aca", "bcb"},
	}
	for _, tt := range tests {
		if got := ReplaceByte(tt.s, 'a', 'b'); got != tt.want {
			t.Errorf("ReplaceByte(%q) = %q, want %q", tt.s, got, tt.want)
		}
	}
}
