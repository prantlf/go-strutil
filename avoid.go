package strutil

// AvoidSpace returns the range <start; end) of s without leading and trailing
// spaces.
func AvoidSpace(s string) (int, int) {
	return AvoidSpaceWithinNoChk(s, 0, len(s))
}

// AvoidSpaceWithin works like AvoidSpace within the range <start; end).
// If the range is invalid, (0, -1) is returned.
func AvoidSpaceWithin(s string, start int, end int) (int, int) {
	stop := CheckBoundsExcl(s, start, end)
	if stop < 0 {
		return 0, stop
	}
	if start == end {
		return start, end
	}
	return AvoidSpaceWithinNoChk(s, start, stop)
}

// AvoidSpaceWithinNoChk works like AvoidSpaceWithin without validating
// the range.
func AvoidSpaceWithinNoChk(s string, start int, end int) (int, int) {
	from := SkipSpaceWithinNoChk(s, start, end)
	to := SkipTrailingSpaceWithinNoChk(s, from, end)
	return from, to
}

// AvoidWhitespace returns the range <start; end) of s without leading and
// trailing spaces, tabs, carriage returns and line feeds.
func AvoidWhitespace(s string) (int, int) {
	return AvoidWhitespaceWithinNoChk(s, 0, len(s))
}

// AvoidWhitespaceWithin works like AvoidWhitespace within the range
// <start; end). If the range is invalid, (start, -1) is returned.
func AvoidWhitespaceWithin(s string, start int, end int) (int, int) {
	stop := CheckBoundsExcl(s, start, end)
	if stop < 0 {
		return start, stop
	}
	if start == end {
		return start, end
	}
	return AvoidWhitespaceWithinNoChk(s, start, stop)
}

// AvoidWhitespaceWithinNoChk works like AvoidWhitespaceWithin without
// validating the range.
func AvoidWhitespaceWithinNoChk(s string, start int, end int) (int, int) {
	from := SkipWhitespaceWithinNoChk(s, start, end)
	to := SkipTrailingWhitespaceWithinNoChk(s, from, end)
	return from, to
}
