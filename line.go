package strutil

// Lines are separated by a line feed, optionally preceded by a carriage return.
// The returned strings are substrings of the input, no memory is allocated.

// FirstLine returns the first line of s.
func FirstLine(s string) string {
	return firstLineImpl(s, 0)
}

// FirstLineNotEmpty returns the first line of s, which is not empty
// or does not consist only of whitespace.
func FirstLineNotEmpty(s string) string {
	start := SkipWhitespaceWithinNoChk(s, 0, len(s))
	return firstLineImpl(s, start)
}

func firstLineImpl(s string, start int) string {
	if start == len(s) {
		return ""
	}
	eoln := IndexOfEolnWithinNoChk(s, start, len(s))
	if eoln >= 0 {
		return s[start:eoln]
	}
	return s[start:]
}

// FromSecondLine returns s without the first line.
func FromSecondLine(s string) string {
	return fromSecondLineImpl(s, 0, false)
}

// FromSecondLineNotEmpty returns s without the first non-empty line
// and without whitespace following it.
func FromSecondLineNotEmpty(s string) string {
	start := SkipWhitespaceWithinNoChk(s, 0, len(s))
	return fromSecondLineImpl(s, start, true)
}

func fromSecondLineImpl(s string, start int, notEmpty bool) string {
	if start == len(s) {
		return ""
	}
	eoln := IndexAfterEolnWithinNoChk(s, start, len(s))
	if eoln < 0 {
		return ""
	}
	if notEmpty {
		eoln = SkipWhitespaceWithinNoChk(s, eoln, len(s))
	}
	return s[eoln:]
}

// LastLine returns the last line of s.
func LastLine(s string) string {
	return lastLineImpl(s, len(s))
}

// LastLineNotEmpty returns the last line of s, which is not empty
// or does not consist only of whitespace.
func LastLineNotEmpty(s string) string {
	end := SkipTrailingWhitespaceWithinNoChk(s, 0, len(s))
	return lastLineImpl(s, end)
}

func lastLineImpl(s string, end int) string {
	if end == 0 {
		return ""
	}
	eoln := LastIndexAfterEolnWithinNoChk(s, 0, end)
	if eoln >= 0 {
		return s[eoln:end]
	}
	return s[:end]
}

// UntilOneButLastLine returns s without the last line.
func UntilOneButLastLine(s string) string {
	return untilOneButLastLineImpl(s, len(s), false)
}

// UntilOneButLastLineNotEmpty returns s without the last non-empty line
// and without whitespace preceding it.
func UntilOneButLastLineNotEmpty(s string) string {
	end := SkipTrailingWhitespaceWithinNoChk(s, 0, len(s))
	return untilOneButLastLineImpl(s, end, true)
}

func untilOneButLastLineImpl(s string, end int, notEmpty bool) string {
	if end == 0 {
		return ""
	}
	eoln := LastIndexOfEolnWithinNoChk(s, 0, end)
	if eoln < 0 {
		return ""
	}
	if notEmpty && eoln > 0 {
		eoln = SkipTrailingWhitespaceWithinNoChk(s, 0, eoln)
	}
	return s[:eoln]
}

// NthLine returns the line of s at the zero-based index n. If there is
// no such line, false is returned as the second value.
func NthLine(s string, n int) (string, bool) {
	start := 0
	for counter := n; counter >= 0; counter-- {
		if counter == 0 {
			eoln := IndexOfEolnWithinNoChk(s, start, len(s))
			if eoln >= 0 {
				return s[start:eoln], true
			}
			return s[start:], true
		}
		start = IndexAfterEolnWithinNoChk(s, start, len(s))
		if start <= 0 || start == len(s) {
			break
		}
	}
	return "", false
}

// NthLineNotEmpty returns the non-empty line of s at the zero-based index n,
// skipping empty lines and lines consisting only of whitespace. If there is
// no such line, false is returned as the second value.
func NthLineNotEmpty(s string, n int) (string, bool) {
	start := 0
	for counter := n; counter >= 0; counter-- {
		start = SkipWhitespaceWithinNoChk(s, start, len(s))
		if start == len(s) {
			return "", counter == 0
		}
		if counter == 0 {
			eoln := IndexOfEolnWithinNoChk(s, start, len(s))
			if eoln >= 0 {
				return s[start:eoln], true
			}
			return s[start:], true
		}
		start = IndexAfterEolnWithinNoChk(s, start, len(s))
		if start <= 0 || start == len(s) {
			break
		}
	}
	return "", false
}

// FromNthLine returns s starting with the line at the zero-based index n,
// or an empty string if there is no such line.
func FromNthLine(s string, n int) string {
	start := 0
	for counter := n; counter >= 0; counter-- {
		if counter == 0 {
			if start < len(s) {
				return s[start:]
			}
			return ""
		}
		start = IndexAfterEolnWithinNoChk(s, start, len(s))
		if start <= 0 || start == len(s) {
			break
		}
	}
	return ""
}

// FromNthLineNotEmpty returns s starting with the non-empty line at
// the zero-based index n, skipping empty lines and lines consisting only
// of whitespace, or an empty string if there is no such line.
func FromNthLineNotEmpty(s string, n int) string {
	start := 0
	for counter := n; counter >= 0; counter-- {
		start = SkipWhitespaceWithinNoChk(s, start, len(s))
		if start == len(s) {
			break
		}
		if counter == 0 {
			return s[start:]
		}
		start = IndexAfterEolnWithinNoChk(s, start, len(s))
		if start <= 0 || start == len(s) {
			break
		}
	}
	return ""
}

// LastNthLine returns the line of s at the zero-based index n counted
// from the end. If there is no such line, false is returned as the second
// value.
func LastNthLine(s string, n int) (string, bool) {
	end := len(s)
	for counter := n; counter >= 0; counter-- {
		if counter == 0 {
			eoln := LastIndexAfterEolnWithinNoChk(s, 0, end)
			if eoln >= 0 {
				return s[eoln:end], true
			}
			return s[:end], true
		}
		end = LastIndexOfEolnWithinNoChk(s, 0, end)
		if end < 0 {
			break
		}
	}
	return "", false
}

// LastNthLineNotEmpty returns the non-empty line of s at the zero-based
// index n counted from the end, skipping empty lines and lines consisting
// only of whitespace. If there is no such line, false is returned as
// the second value.
func LastNthLineNotEmpty(s string, n int) (string, bool) {
	end := len(s)
	for counter := n; counter >= 0; counter-- {
		end = SkipTrailingWhitespaceWithinNoChk(s, 0, end)
		if end == 0 {
			return "", counter == 0
		}
		if counter == 0 {
			eoln := LastIndexAfterEolnWithinNoChk(s, 0, end)
			if eoln >= 0 {
				return s[eoln:end], true
			}
			return s[:end], true
		}
		end = LastIndexOfEolnWithinNoChk(s, 0, end)
		if end < 0 {
			break
		}
	}
	return "", false
}

// UntilLastNthLine returns s until the end of the line at the zero-based
// index n counted from the end, or an empty string if there is no such line.
func UntilLastNthLine(s string, n int) string {
	end := len(s)
	for counter := n; counter >= 0; counter-- {
		if counter == 0 {
			return s[:end]
		}
		end = LastIndexOfEolnWithinNoChk(s, 0, end)
		if end < 0 {
			break
		}
	}
	return ""
}

// UntilLastNthLineNotEmpty returns s until the end of the non-empty line
// at the zero-based index n counted from the end, skipping empty lines
// and lines consisting only of whitespace, or an empty string if there is
// no such line.
func UntilLastNthLineNotEmpty(s string, n int) string {
	end := len(s)
	for counter := n; counter >= 0; counter-- {
		end = SkipTrailingWhitespaceWithinNoChk(s, 0, end)
		if end == 0 {
			break
		}
		if counter == 0 {
			return s[:end]
		}
		end = LastIndexOfEolnWithinNoChk(s, 0, end)
		if end < 0 {
			break
		}
	}
	return ""
}
