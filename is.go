package strutil

// IsSpace returns true if s is empty or consists only of spaces.
func IsSpace(s string) bool {
	return SkipSpace(s) == len(s)
}

// IsWhitespace returns true if s is empty or consists only of spaces,
// tabs, carriage returns and line feeds.
func IsWhitespace(s string) bool {
	return SkipWhitespace(s) == len(s)
}

// StrLen returns the length of a zero-terminated string stored in s,
// looking for the terminating zero byte up to end. If end is negative
// or greater than the length of s, the length of s is used.
func StrLen(s []byte, end int) int {
	if end < 0 || end > len(s) {
		end = len(s)
	}
	return StrLenNoChk(s, end)
}

// StrLenNoChk works like StrLen without validating end.
func StrLenNoChk(s []byte, end int) int {
	for i := 0; i < end; i++ {
		if s[i] == 0 {
			return i
		}
	}
	return end
}
