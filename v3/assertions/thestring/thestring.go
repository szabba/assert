// MIT License
//
// Copyright (c) 2022-2026 Karol Marcjan
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Package thestring provides reusable assertions about strings.
//
// Length assertions count bytes, just like Go's built-in len.
package thestring

import (
	"fmt"
	"regexp"
	"strings"
)

// Empty asserts that s is empty.
func Empty[S ~string](s S) error {
	if s != "" {
		return fmt.Errorf("got non-empty string %q", string(s))
	}
	return nil
}

// NotEmpty asserts that s is not empty.
func NotEmpty[S ~string](s S) error {
	if s == "" {
		return fmt.Errorf("got empty string")
	}
	return nil
}

// Equal asserts that got and want are equal.
func Equal[S ~string](got, want S) error {
	return EqualUnderlying(got, want)
}

// EqualUnderlying compares string values even when their defined types differ.
func EqualUnderlying[G, W ~string](got G, want W) error {
	if string(got) != string(want) {
		return fmt.Errorf("got %q, not %q", string(got), string(want))
	}
	return nil
}

// NotEqual asserts that got and wantNot differ.
func NotEqual[S ~string](got, wantNot S) error {
	return NotEqualUnderlying(got, wantNot)
}

// NotEqualUnderlying asserts inequality even when the defined string types differ.
func NotEqualUnderlying[G, W ~string](got G, wantNot W) error {
	if string(got) == string(wantNot) {
		return fmt.Errorf("got unwanted value %q", string(got))
	}
	return nil
}

// Length asserts that len(s) is n.
func Length[S ~string](s S, n int) error {
	if len(s) != n {
		return fmt.Errorf("got string of length %d, not %d", len(s), n)
	}
	return nil
}

// LengthAtLeast asserts that len(s) >= n.
func LengthAtLeast[S ~string](s S, n int) error {
	if len(s) < n {
		return fmt.Errorf("got string of length %d, less than %d", len(s), n)
	}
	return nil
}

// LengthAtMost asserts that len(s) <= n.
func LengthAtMost[S ~string](s S, n int) error {
	if len(s) > n {
		return fmt.Errorf("got string of length %d, greater than %d", len(s), n)
	}
	return nil
}

// LengthBetween asserts that len(s) is between min and max, inclusive.
func LengthBetween[S ~string](s S, min, max int) error {
	if len(s) < min || len(s) > max {
		return fmt.Errorf("got string of length %d, outside [%d, %d]", len(s), min, max)
	}
	return nil
}

// HasPrefix asserts that got begins with prefix.
func HasPrefix[S ~string](got S, prefix string) error {
	if !strings.HasPrefix(string(got), prefix) {
		return fmt.Errorf("got %q without prefix %q", string(got), prefix)
	}
	return nil
}

// HasSuffix asserts that got ends with suffix.
func HasSuffix[S ~string](got S, suffix string) error {
	if !strings.HasSuffix(string(got), suffix) {
		return fmt.Errorf("got %q without suffix %q", string(got), suffix)
	}
	return nil
}

// MatchesRegex asserts that s contains a match for r, as in [regexp.Regexp.MatchString].
func MatchesRegex[S ~string](s S, r *regexp.Regexp) error {
	if r == nil {
		return fmt.Errorf("got nil regular expression")
	}
	if !r.MatchString(string(s)) {
		return fmt.Errorf("got %q which does not match %q", string(s), r.String())
	}
	return nil
}

// MatchesRegexAdhoc compiles pattern and applies [MatchesRegex].
// An invalid pattern returns a compilation error.
func MatchesRegexAdhoc[S ~string](s S, pattern string) error {
	r, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	return MatchesRegex(s, r)
}
