package strutil

import "testing"

func checkLines(t *testing.T, name string, fn func(string) string, tests map[string]string) {
	t.Helper()
	for s, want := range tests {
		if got := fn(s); got != want {
			t.Errorf("%s(%q) = %q, want %q", name, s, got, want)
		}
	}
}

func TestFirstLine(t *testing.T) {
	checkLines(t, "FirstLine", FirstLine, map[string]string{
		"": "", "\na": "", "\r\na": "", "a": "a", "a\n": "a", "a\r\n": "a",
	})
}

func TestFirstLineNotEmpty(t *testing.T) {
	checkLines(t, "FirstLineNotEmpty", FirstLineNotEmpty, map[string]string{
		"": "", "\na": "a", "\r\na": "a", "a": "a", "a\n": "a", "a\r\n": "a",
	})
}

func TestFromSecondLine(t *testing.T) {
	checkLines(t, "FromSecondLine", FromSecondLine, map[string]string{
		"": "", "a": "", "a\nb": "b", "a\r\n\nb": "\nb",
	})
	checkLines(t, "FromSecondLineNotEmpty", FromSecondLineNotEmpty, map[string]string{
		"": "", "a": "", "\na\nb": "b", "a\r\n\nb": "b",
	})
}

func TestLastLine(t *testing.T) {
	checkLines(t, "LastLine", LastLine, map[string]string{
		"": "", "a": "a", "a\n": "", "a\r\n": "", "\na": "a", "\r\na": "a",
	})
}

func TestLastLineNotEmpty(t *testing.T) {
	checkLines(t, "LastLineNotEmpty", LastLineNotEmpty, map[string]string{
		"": "", "a": "a", "a\n": "a", "a\r\n": "a", "\na": "a", "\r\na": "a",
	})
}

func TestUntilOneButLastLine(t *testing.T) {
	checkLines(t, "UntilOneButLastLine", UntilOneButLastLine, map[string]string{
		"": "", "a": "", "a\nb": "a", "a\r\n\nb": "a\r\n",
	})
	checkLines(t, "UntilOneButLastLineNotEmpty", UntilOneButLastLineNotEmpty, map[string]string{
		"": "", "a": "", "a\nb\n": "a", "a\r\n\nb": "a",
	})
}

type nthCase struct {
	s    string
	n    int
	want string
	ok   bool
}

func checkNth(t *testing.T, name string, fn func(string, int) (string, bool), tests []nthCase) {
	t.Helper()
	for _, tt := range tests {
		got, ok := fn(tt.s, tt.n)
		if got != tt.want || ok != tt.ok {
			t.Errorf("%s(%q, %d) = %q, %v, want %q, %v", name, tt.s, tt.n, got, ok, tt.want, tt.ok)
		}
	}
}

func TestNthLine(t *testing.T) {
	checkNth(t, "NthLine", NthLine, []nthCase{
		{"", 0, "", true},
		{"", -1, "", false},
		{"a", 1, "", false},
		{"\na", 0, "", true},
		{"\r\na", 0, "", true},
		{"a", 0, "a", true},
		{"a\nb", 1, "b", true},
		{"a\nb\nc", 1, "b", true},
		{"a\n", 0, "a", true},
		{"a\r\n", 0, "a", true},
	})
}

func TestNthLineNotEmpty(t *testing.T) {
	checkNth(t, "NthLineNotEmpty", NthLineNotEmpty, []nthCase{
		{"", 0, "", true},
		{"", -1, "", false},
		{"a", 1, "", false},
		{"\na", 0, "a", true},
		{"\r\na", 0, "a", true},
		{"a", 0, "a", true},
		{"a\nb", 1, "b", true},
		{"a\n\nb", 1, "b", true},
		{"a\n", 0, "a", true},
		{"a\r\n", 0, "a", true},
	})
}

func TestLastNthLine(t *testing.T) {
	checkNth(t, "LastNthLine", LastNthLine, []nthCase{
		{"", 0, "", true},
		{"", -1, "", false},
		{"a", 1, "", false},
		{"a", 0, "a", true},
		{"a\nb", 1, "a", true},
		{"a\nb\nc", 1, "b", true},
		{"a\n", 0, "", true},
		{"a\r\n", 0, "", true},
		{"\na", 0, "a", true},
		{"\r\na", 0, "a", true},
	})
}

func TestLastNthLineNotEmpty(t *testing.T) {
	checkNth(t, "LastNthLineNotEmpty", LastNthLineNotEmpty, []nthCase{
		{"", 0, "", true},
		{"", -1, "", false},
		{"a", 1, "", false},
		{"a", 0, "a", true},
		{"a\nb", 1, "a", true},
		{"a\nb\nc", 1, "b", true},
		{"a\n\nb", 1, "a", true},
		{"a\n", 0, "a", true},
		{"a\r\n", 0, "a", true},
		{"\na", 0, "a", true},
		{"\r\na", 0, "a", true},
	})
}

type nthStrCase struct {
	s    string
	n    int
	want string
}

func checkNthStr(t *testing.T, name string, fn func(string, int) string, tests []nthStrCase) {
	t.Helper()
	for _, tt := range tests {
		if got := fn(tt.s, tt.n); got != tt.want {
			t.Errorf("%s(%q, %d) = %q, want %q", name, tt.s, tt.n, got, tt.want)
		}
	}
}

func TestFromNthLine(t *testing.T) {
	checkNthStr(t, "FromNthLine", FromNthLine, []nthStrCase{
		{"", 0, ""},
		{"a", 1, ""},
		{"a\nb", 0, "a\nb"},
		{"a\nb", 1, "b"},
		{"a\n\nb", 1, "\nb"},
	})
	checkNthStr(t, "FromNthLineNotEmpty", FromNthLineNotEmpty, []nthStrCase{
		{"", 0, ""},
		{"a", 1, ""},
		{"\na\nb", 0, "a\nb"},
		{"a\n\nb", 1, "b"},
	})
}

func TestUntilLastNthLine(t *testing.T) {
	checkNthStr(t, "UntilLastNthLine", UntilLastNthLine, []nthStrCase{
		{"", 0, ""},
		{"a", 1, ""},
		{"a\nb", 0, "a\nb"},
		{"a\nb", 1, "a"},
		{"a\n\nb", 1, "a\n"},
	})
}

func TestUntilLastNthLineNotEmpty(t *testing.T) {
	checkNthStr(t, "UntilLastNthLineNotEmpty", UntilLastNthLineNotEmpty, []nthStrCase{
		{"", 0, ""},
		{"", -1, ""},
		{"a", 1, ""},
		{"a", 0, "a"},
		{"a\nb", 1, "a"},
		{"a\nb\nc", 1, "a\nb"},
		{"a\n\nb", 1, "a"},
		{"a\n", 0, "a"},
		{"a\r\n", 0, "a"},
		{"\na", 0, "\na"},
		{"\r\na", 0, "\r\na"},
	})
}

func TestLinesDoNotAllocate(t *testing.T) {
	s := " a\r\n\nb\nc \n"
	allocs := testing.AllocsPerRun(100, func() {
		FirstLineNotEmpty(s)
		LastLineNotEmpty(s)
		NthLineNotEmpty(s, 1)
		LastNthLineNotEmpty(s, 1)
		FromNthLineNotEmpty(s, 1)
		UntilLastNthLineNotEmpty(s, 1)
	})
	if allocs != 0 {
		t.Errorf("got %v allocations", allocs)
	}
}
