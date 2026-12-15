package strutil

import (
	"strings"
	"unsafe"
)

// ReplaceByte returns a copy of s with all occurrences of rep replaced by
// with. If s does not contain rep, s is returned without allocating memory.
func ReplaceByte(s string, rep byte, with byte) string {
	first := strings.IndexByte(s, rep)
	if first < 0 {
		return s
	}
	buf := make([]byte, len(s))
	copy(buf, s)
	for i := first; i < len(buf); i++ {
		if buf[i] == rep {
			buf[i] = with
		}
	}
	// buf is not referenced elsewhere, so it can be turned to a string
	// without copying it again.
	return unsafe.String(&buf[0], len(buf))
}
