package strutil

import "fmt"

// RangeError is returned by CheckBoundsStrict if the bounds are invalid.
type RangeError struct {
	Msg string
}

func (e *RangeError) Error() string {
	return e.Msg
}

// CheckBoundsIncl returns the end index if start points to a character in s
// and end is greater than start. If end is negative, the length of s is used.
// If the bounds are invalid, -1 is returned.
func CheckBoundsIncl(s string, start int, end int) int {
	if start < 0 || start >= len(s) {
		return -1
	}
	if end < 0 {
		return len(s)
	}
	if end > len(s) || start >= end {
		return -1
	}
	return end
}

// CheckBoundsExcl works like CheckBoundsIncl, but allows an empty range
// (start == end), including start pointing right behind the end of s.
func CheckBoundsExcl(s string, start int, end int) int {
	if start < 0 || start > len(s) {
		return -1
	}
	if end < 0 {
		return len(s)
	}
	if end > len(s) || start > end {
		return -1
	}
	return end
}

// CheckBoundsStrict works like CheckBoundsExcl, but returns a *RangeError
// if the bounds are invalid.
func CheckBoundsStrict(s string, start int, end int) (int, error) {
	if start < 0 || start > len(s) {
		return 0, &RangeError{Msg: fmt.Sprintf("start %d out of range <0; %d)", start, end)}
	}
	if end < 0 {
		return len(s), nil
	}
	if end > len(s) || start > end {
		return 0, &RangeError{Msg: fmt.Sprintf("end %d out of range <%d; %d)", end, start, len(s))}
	}
	return end, nil
}
