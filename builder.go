package strutil

import "strings"

// The functions below return a part of the content of a strings.Builder
// and reset the builder. Because strings.Builder.String does not copy
// the content and Reset drops the buffer without reusing it, the returned
// string shares the memory of the original buffer and no allocation occurs.

// StrWithin returns the range <start; end) of the content of b and resets b.
// If end is negative or greater than the length of the content, the length
// of the content is used. If the range is invalid, an empty string is
// returned and b is left intact.
func StrWithin(b *strings.Builder, start int, end int) string {
	if start < 0 || start >= b.Len() {
		return ""
	}
	stop := end
	if end < 0 || end > b.Len() {
		stop = b.Len()
	} else if start >= end {
		return ""
	}
	return StrWithinNoChk(b, start, stop)
}

// StrWithinNoChk works like StrWithin without validating the range.
func StrWithinNoChk(b *strings.Builder, start int, end int) string {
	if b.Len() == 0 || start == end {
		return ""
	}
	s := b.String()[start:end]
	b.Reset()
	return s
}

// StrWithoutWhitespace returns the content of b without leading and trailing
// whitespace and resets b.
func StrWithoutWhitespace(b *strings.Builder) string {
	if b.Len() == 0 {
		return ""
	}
	d := b.String()
	start, end := AvoidWhitespace(d)
	if start == end {
		return ""
	}
	b.Reset()
	return d[start:end]
}

// StrWithoutLeadingWhitespace returns the content of b without leading
// whitespace and resets b.
func StrWithoutLeadingWhitespace(b *strings.Builder) string {
	if b.Len() == 0 {
		return ""
	}
	d := b.String()
	start := SkipWhitespace(d)
	if start == len(d) {
		return ""
	}
	b.Reset()
	return d[start:]
}

// StrWithoutTrailingWhitespace returns the content of b without trailing
// whitespace and resets b.
func StrWithoutTrailingWhitespace(b *strings.Builder) string {
	if b.Len() == 0 {
		return ""
	}
	d := b.String()
	end := SkipTrailingWhitespace(d)
	if end == 0 {
		return ""
	}
	b.Reset()
	return d[:end]
}
