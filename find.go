package strutil

// ContainsByteWithin returns true if the range <start; end) of s contains c.
func ContainsByteWithin(s string, c byte, start int, end int) bool {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return false
	}
	return ContainsByteWithinNoChk(s, c, start, stop)
}

// ContainsByteWithinNoChk works like ContainsByteWithin without validating
// the range.
func ContainsByteWithinNoChk(s string, c byte, start int, end int) bool {
	return IndexByteWithinNoChk(s, c, start, end) >= 0
}

// CountByte returns the count of occurrences of c in s.
func CountByte(s string, c byte) int {
	return CountByteWithinNoChk(s, c, 0, len(s))
}

// CountByteWithin returns the count of occurrences of c in the range
// <start; end) of s.
func CountByteWithin(s string, c byte, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return 0
	}
	return CountByteWithinNoChk(s, c, start, stop)
}

// CountByteWithinNoChk works like CountByteWithin without validating
// the range.
func CountByteWithinNoChk(s string, c byte, start int, end int) int {
	count := 0
	for i := start; i < end; i++ {
		if s[i] == c {
			count++
		}
	}
	return count
}

// ContainsWithin returns true if the range <start; end) of s contains p.
func ContainsWithin(s string, p string, start int, end int) bool {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return false
	}
	return ContainsWithinNoChk(s, p, start, stop)
}

// ContainsWithinNoChk works like ContainsWithin without validating the range.
func ContainsWithinNoChk(s string, p string, start int, end int) bool {
	return IndexWithinNoChk(s, p, start, end) >= 0
}

// Count returns the count of non-overlapping occurrences of p in s.
func Count(s string, p string) int {
	return CountWithinNoChk(s, p, 0, len(s))
}

// CountWithin returns the count of non-overlapping occurrences of p
// in the range <start; end) of s.
func CountWithin(s string, p string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return 0
	}
	return CountWithinNoChk(s, p, start, stop)
}

// CountWithinNoChk works like CountWithin without validating the range.
func CountWithinNoChk(s string, p string, start int, end int) int {
	count := 0
	for from := start; from < end; from += len(p) {
		from = IndexWithinNoChk(s, p, from, end)
		if from < 0 {
			return count
		}
		count++
	}
	return count
}

// StartsWithWithin returns true if the range <start; end) of s starts with p.
func StartsWithWithin(s string, p string, start int, end int) bool {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return false
	}
	return StartsWithWithinNoChk(s, p, start, stop)
}

// StartsWithWithinNoChk works like StartsWithWithin without validating
// the range.
func StartsWithWithinNoChk(s string, p string, start int, end int) bool {
	if len(p) > end-start || p == "" {
		return false
	}
	return s[start:start+len(p)] == p
}

// EndsWithWithin returns true if the range <start; end) of s ends with p.
func EndsWithWithin(s string, p string, start int, end int) bool {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return false
	}
	return EndsWithWithinNoChk(s, p, start, stop)
}

// EndsWithWithinNoChk works like EndsWithWithin without validating the range.
func EndsWithWithinNoChk(s string, p string, start int, end int) bool {
	if len(p) > end-start || p == "" {
		return false
	}
	return s[end-len(p):end] == p
}

// IndexByteWithin returns the index of the first occurrence of c
// in the range <start; end) of s, or -1.
func IndexByteWithin(s string, c byte, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return -1
	}
	return IndexByteWithinNoChk(s, c, start, stop)
}

// IndexByteWithinNoChk works like IndexByteWithin without validating
// the range.
func IndexByteWithinNoChk(s string, c byte, start int, end int) int {
	for i := start; i < end; i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

// LastIndexByteWithin returns the index of the last occurrence of c
// in the range <start; end) of s, or -1.
func LastIndexByteWithin(s string, c byte, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return -1
	}
	return LastIndexByteWithinNoChk(s, c, start, stop)
}

// LastIndexByteWithinNoChk works like LastIndexByteWithin without validating
// the range.
func LastIndexByteWithinNoChk(s string, c byte, start int, end int) int {
	for i := end - 1; i >= start; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}

// Index returns the index of the first occurrence of p in s, or -1.
func Index(s string, p string) int {
	return IndexWithinNoChk(s, p, 0, len(s))
}

// IndexWithin returns the index of the first occurrence of p in the range
// <start; end) of s, or -1.
func IndexWithin(s string, p string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return -1
	}
	return IndexWithinNoChk(s, p, start, stop)
}

// IndexWithinNoChk works like IndexWithin without validating the range.
func IndexWithinNoChk(s string, p string, start int, end int) int {
	if len(p) > end-start || p == "" {
		return -1
	}
	for i := start; i <= end-len(p); i++ {
		j := 0
		for j < len(p) && s[i+j] == p[j] {
			j++
		}
		if j == len(p) {
			return i
		}
	}
	return -1
}

// LastIndex returns the index of the last occurrence of p in s, or -1.
func LastIndex(s string, p string) int {
	return LastIndexWithinNoChk(s, p, 0, len(s))
}

// LastIndexWithin returns the index of the last occurrence of p in the range
// <start; end) of s, or -1.
func LastIndexWithin(s string, p string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return -1
	}
	return LastIndexWithinNoChk(s, p, start, stop)
}

// LastIndexWithinNoChk works like LastIndexWithin without validating
// the range.
func LastIndexWithinNoChk(s string, p string, start int, end int) int {
	if len(p) > end-start || p == "" {
		return -1
	}
	for i := end - len(p); i >= start; i-- {
		j := 0
		for j < len(p) && s[i+j] == p[j] {
			j++
		}
		if j == len(p) {
			return i
		}
	}
	return -1
}

// IndexOfEolnWithin returns the index of the first carriage return or line
// feed in the range <start; end) of s, or -1.
func IndexOfEolnWithin(s string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return -1
	}
	return IndexOfEolnWithinNoChk(s, start, stop)
}

// IndexOfEolnWithinNoChk works like IndexOfEolnWithin without validating
// the range.
func IndexOfEolnWithinNoChk(s string, start int, end int) int {
	for i := start; i < end; i++ {
		if c := s[i]; c == '\r' || c == '\n' {
			return i
		}
	}
	return -1
}

// LastIndexOfEolnWithin returns the index of the last carriage return or line
// feed in the range <start; end) of s, or -1.
func LastIndexOfEolnWithin(s string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return -1
	}
	return LastIndexOfEolnWithinNoChk(s, start, stop)
}

// LastIndexOfEolnWithinNoChk works like LastIndexOfEolnWithin without
// validating the range.
func LastIndexOfEolnWithinNoChk(s string, start int, end int) int {
	for i := end - 1; i >= start; i-- {
		if c := s[i]; c == '\r' || c == '\n' {
			return i
		}
	}
	return -1
}

// IndexAfterEolnWithin returns the index right after the first line feed
// in the range <start; end) of s, or -1.
func IndexAfterEolnWithin(s string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return -1
	}
	return IndexAfterEolnWithinNoChk(s, start, stop)
}

// IndexAfterEolnWithinNoChk works like IndexAfterEolnWithin without
// validating the range.
func IndexAfterEolnWithinNoChk(s string, start int, end int) int {
	for i := start; i < end; i++ {
		if s[i] == '\n' {
			return i + 1
		}
	}
	return -1
}

// LastIndexAfterEolnWithin returns the index right after the last line feed
// in the range <start; end) of s, or -1.
func LastIndexAfterEolnWithin(s string, start int, end int) int {
	stop := CheckBoundsIncl(s, start, end)
	if stop < 0 {
		return -1
	}
	return LastIndexAfterEolnWithinNoChk(s, start, stop)
}

// LastIndexAfterEolnWithinNoChk works like LastIndexAfterEolnWithin without
// validating the range.
func LastIndexAfterEolnWithinNoChk(s string, start int, end int) int {
	for i := end - 1; i >= start; i-- {
		if s[i] == '\n' {
			return i + 1
		}
	}
	return -1
}
