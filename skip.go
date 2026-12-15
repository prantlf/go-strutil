package strutil

// SkipSpace returns the index of the first character in s, which is not
// a space, or the length of s.
func SkipSpace(s string) int {
	return SkipSpaceWithinNoChk(s, 0, len(s))
}

// SkipSpaceWithin works like SkipSpace within the range <start; end).
// If the range is invalid, start is returned.
func SkipSpaceWithin(s string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return start
	}
	return SkipSpaceWithinNoChk(s, start, stop)
}

// SkipSpaceWithinNoChk works like SkipSpaceWithin without validating the range.
func SkipSpaceWithinNoChk(s string, start int, end int) int {
	for i := start; i < end; i++ {
		if s[i] != ' ' {
			return i
		}
	}
	return end
}

// SkipWhitespace returns the index of the first character in s, which is not
// a space, tab, carriage return or line feed, or the length of s.
func SkipWhitespace(s string) int {
	return SkipWhitespaceWithinNoChk(s, 0, len(s))
}

// SkipWhitespaceWithin works like SkipWhitespace within the range <start; end).
// If the range is invalid, start is returned.
func SkipWhitespaceWithin(s string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return start
	}
	return SkipWhitespaceWithinNoChk(s, start, stop)
}

// SkipWhitespaceWithinNoChk works like SkipWhitespaceWithin without validating
// the range.
func SkipWhitespaceWithinNoChk(s string, start int, end int) int {
	for i := start; i < end; i++ {
		switch s[i] {
		case ' ', '\t', '\r', '\n':
		default:
			return i
		}
	}
	return end
}

// SkipTrailingSpace returns the index right after the last character in s,
// which is not a space, or 0.
func SkipTrailingSpace(s string) int {
	return SkipTrailingSpaceWithinNoChk(s, 0, len(s))
}

// SkipTrailingSpaceWithin works like SkipTrailingSpace within the range
// <start; end). If the range is invalid, -1 is returned.
func SkipTrailingSpaceWithin(s string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return stop
	}
	return SkipTrailingSpaceWithinNoChk(s, start, stop)
}

// SkipTrailingSpaceWithinNoChk works like SkipTrailingSpaceWithin without
// validating the range.
func SkipTrailingSpaceWithinNoChk(s string, start int, end int) int {
	for i := end - 1; i >= start; i-- {
		if s[i] != ' ' {
			return i + 1
		}
	}
	return start
}

// SkipTrailingWhitespace returns the index right after the last character
// in s, which is not a space, tab, carriage return or line feed, or 0.
func SkipTrailingWhitespace(s string) int {
	return SkipTrailingWhitespaceWithinNoChk(s, 0, len(s))
}

// SkipTrailingWhitespaceWithin works like SkipTrailingWhitespace within
// the range <start; end). If the range is invalid, -1 is returned.
func SkipTrailingWhitespaceWithin(s string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return stop
	}
	return SkipTrailingWhitespaceWithinNoChk(s, start, stop)
}

// SkipTrailingWhitespaceWithinNoChk works like SkipTrailingWhitespaceWithin
// without validating the range.
func SkipTrailingWhitespaceWithinNoChk(s string, start int, end int) int {
	for i := end - 1; i >= start; i-- {
		switch s[i] {
		case ' ', '\t', '\r', '\n':
		default:
			return i + 1
		}
	}
	return start
}
