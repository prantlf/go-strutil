package strutil

// CompareStrWithin compares l with the range <startR; endR) of r.
// It returns -1, 0 or 1 if l is less than, equal to or greater than
// the range of r.
func CompareStrWithin(l string, r string, startR int, endR int) int {
	stopR := CheckBoundsIncl(r, startR, endR)
	if stopR < 0 {
		if l == "" {
			return 0
		}
		return 1
	}
	return CompareStrWithinNoChk(l, r, startR, stopR)
}

// CompareStr2Within compares the range <startL; endL) of l with the range
// <startR; endR) of r. It returns -1, 0 or 1 if the range of l is less than,
// equal to or greater than the range of r.
func CompareStr2Within(l string, startL int, endL int, r string, startR int, endR int) int {
	stopL := CheckBoundsIncl(l, startL, endL)
	if stopL < 0 {
		stop := endR
		if endR < 0 {
			stop = len(r)
		}
		if startR == stop {
			return 0
		}
		return -1
	}
	stopR := CheckBoundsIncl(r, startR, endR)
	if stopR < 0 {
		return 1
	}
	return CompareStr2WithinNoChk(l, startL, stopL, r, startR, stopR)
}

// CompareStrWithinNoChk works like CompareStrWithin without validating
// the range.
func CompareStrWithinNoChk(l string, r string, startR int, endR int) int {
	return CompareStr2WithinNoChk(l, 0, len(l), r, startR, endR)
}

// CompareStr2WithinNoChk works like CompareStr2Within without validating
// the ranges.
func CompareStr2WithinNoChk(l string, startL int, endL int, r string, startR int, endR int) int {
	lLen := endL - startL
	rLen := endR - startR
	minLen := min(lLen, rLen)
	for i := 0; i < minLen; i++ {
		c1 := l[startL+i]
		c2 := r[startR+i]
		if c1 < c2 {
			return -1
		}
		if c1 > c2 {
			return 1
		}
	}
	if lLen < rLen {
		return -1
	}
	if lLen > rLen {
		return 1
	}
	return 0
}
