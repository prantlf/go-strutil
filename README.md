# strutil

String and character lookup and manipulation utilities. What you're missing in the `strings` package.

The functions avoid allocating memory. Instead of creating a substring to run an operation on, they accept a range within the original string.

## Installation

```txt
go get github.com/prantlf/go-strutil
```

```go
import strutil "github.com/prantlf/go-strutil"
```

## API

Some functions support arguments `start` and `end`, so that the operation can take place only on the middle part of the string `<start; end)` to avoid creating a new string with the section to run the operation on. If the argument `end` is `-1`, the length of the input string will be used instead.

Functions with the suffix `NoChk` do not validate the `start` and `end` arguments. They expect valid values and they panic if the range is out of the string bounds.

    IsSpace(s string) bool
    IsWhitespace(s string) bool

    SkipSpace(s string) int
    SkipSpaceWithin(s string, start int, end int) int
    SkipSpaceWithinNoChk(s string, start int, end int) int
    SkipWhitespace(s string) int
    SkipWhitespaceWithin(s string, start int, end int) int
    SkipWhitespaceWithinNoChk(s string, start int, end int) int
    SkipTrailingSpace(s string) int
    SkipTrailingSpaceWithin(s string, start int, end int) int
    SkipTrailingSpaceWithinNoChk(s string, start int, end int) int
    SkipTrailingWhitespace(s string) int
    SkipTrailingWhitespaceWithin(s string, start int, end int) int
    SkipTrailingWhitespaceWithinNoChk(s string, start int, end int) int

    AvoidSpace(s string) (int, int)
    AvoidSpaceWithin(s string, start int, end int) (int, int)
    AvoidSpaceWithinNoChk(s string, start int, end int) (int, int)
    AvoidWhitespace(s string) (int, int)
    AvoidWhitespaceWithin(s string, start int, end int) (int, int)
    AvoidWhitespaceWithinNoChk(s string, start int, end int) (int, int)

    ContainsByteWithin(s string, c byte, start int, end int) bool
    ContainsByteWithinNoChk(s string, c byte, start int, end int) bool
    CountByte(s string, c byte) int
    CountByteWithin(s string, c byte, start int, end int) int
    CountByteWithinNoChk(s string, c byte, start int, end int) int
    ContainsWithin(s string, p string, start int, end int) bool
    ContainsWithinNoChk(s string, p string, start int, end int) bool
    Count(s string, p string) int
    CountWithin(s string, p string, start int, end int) int
    CountWithinNoChk(s string, p string, start int, end int) int
    StartsWithWithin(s string, p string, start int, end int) bool
    StartsWithWithinNoChk(s string, p string, start int, end int) bool
    EndsWithWithin(s string, p string, start int, end int) bool
    EndsWithWithinNoChk(s string, p string, start int, end int) bool

    IndexByteWithin(s string, c byte, start int, end int) int
    IndexByteWithinNoChk(s string, c byte, start int, end int) int
    LastIndexByteWithin(s string, c byte, start int, end int) int
    LastIndexByteWithinNoChk(s string, c byte, start int, end int) int
    Index(s string, p string) int
    IndexWithin(s string, p string, start int, end int) int
    IndexWithinNoChk(s string, p string, start int, end int) int
    LastIndex(s string, p string) int
    LastIndexWithin(s string, p string, start int, end int) int
    LastIndexWithinNoChk(s string, p string, start int, end int) int
    IndexOfEolnWithin(s string, start int, end int) int
    IndexOfEolnWithinNoChk(s string, start int, end int) int
    LastIndexOfEolnWithin(s string, start int, end int) int
    LastIndexOfEolnWithinNoChk(s string, start int, end int) int
    IndexAfterEolnWithin(s string, start int, end int) int
    IndexAfterEolnWithinNoChk(s string, start int, end int) int
    LastIndexAfterEolnWithin(s string, start int, end int) int
    LastIndexAfterEolnWithinNoChk(s string, start int, end int) int

    CompareStrWithin(l string, r string, startR int, endR int) int
    CompareStr2Within(l string, startL int, endL int, r string, startR int, endR int) int
    CompareStrWithinNoChk(l string, r string, startR int, endR int) int
    CompareStr2WithinNoChk(l string, startL int, endL int, r string, startR int, endR int) int

    FirstLine(s string) string
    FirstLineNotEmpty(s string) string
    FromSecondLine(s string) string
    FromSecondLineNotEmpty(s string) string
    LastLine(s string) string
    LastLineNotEmpty(s string) string
    UntilOneButLastLine(s string) string
    UntilOneButLastLineNotEmpty(s string) string
    NthLine(s string, n int) (string, bool)
    NthLineNotEmpty(s string, n int) (string, bool)
    FromNthLine(s string, n int) string
    FromNthLineNotEmpty(s string, n int) string
    LastNthLine(s string, n int) (string, bool)
    LastNthLineNotEmpty(s string, n int) (string, bool)
    UntilLastNthLine(s string, n int) string
    UntilLastNthLineNotEmpty(s string, n int) string

    ReplaceByte(s string, rep byte, with byte) string

    CheckBoundsIncl(s string, start int, end int) int
    CheckBoundsExcl(s string, start int, end int) int
    CheckBoundsStrict(s string, start int, end int) (int, error)

    StrLen(s []byte, end int) int
    StrLenNoChk(s []byte, end int) int

    StrWithin(b *strings.Builder, start int, end int) string
    StrWithinNoChk(b *strings.Builder, start int, end int) string
    StrWithoutWhitespace(b *strings.Builder) string
    StrWithoutLeadingWhitespace(b *strings.Builder) string
    StrWithoutTrailingWhitespace(b *strings.Builder) string

The functions `NthLine`, `NthLineNotEmpty`, `LastNthLine` and `LastNthLineNotEmpty` return `false` as the second value if the requested line does not exist.

The function `CheckBoundsStrict` returns a `*RangeError` if the bounds are invalid.

The functions accepting a `*strings.Builder` return a part of its content and reset the builder. The returned string shares the memory of the builder buffer, no copy is made.

## Contributing

In lieu of a formal styleguide, take care to maintain the existing coding style. Lint and test your code with `make`.

## License

Copyright (c) 2026 Ferdinand Prantl

Licensed under the MIT license.
