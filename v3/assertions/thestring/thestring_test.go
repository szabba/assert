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

package thestring_test

import (
	"errors"
	"regexp"
	"regexp/syntax"
	"testing"

	"github.com/szabba/assert/v3"
	"github.com/szabba/assert/v3/assertions/assertiontesting"
	"github.com/szabba/assert/v3/assertions/thestring"
)

type name string
type label string

func TestStringAssertions(t *testing.T) {
	digits := regexp.MustCompile(`[0-9]+`)

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"Empty/True", thestring.Empty(name("")), ""},
		{"Empty/Whitespace", thestring.Empty(" "), `got non-empty string " "`},
		{"NotEmpty/True", thestring.NotEmpty(name("a")), ""},
		{"NotEmpty/False", thestring.NotEmpty(""), "got empty string"},

		{"Equal/True", thestring.Equal(name("go"), "go"), ""},
		{"Equal/False", thestring.Equal("go\n", "go"), `got "go\n", not "go"`},
		{"NotEqual/True", thestring.NotEqual("go", "Go"), ""},
		{"NotEqual/False", thestring.NotEqual(name("a"), "a"), `got unwanted value "a"`},
		{"EqualUnderlying/True", thestring.EqualUnderlying(name("go"), label("go")), ""},
		{"EqualUnderlying/False", thestring.EqualUnderlying(name("go"), label("Go")), `got "go", not "Go"`},
		{"NotEqualUnderlying/True", thestring.NotEqualUnderlying(name("go"), label("Go")), ""},
		{"NotEqualUnderlying/False", thestring.NotEqualUnderlying(name("go"), label("go")), `got unwanted value "go"`},

		{"Length/Bytes", thestring.Length(name("猫"), 3), ""},
		{"Length/False", thestring.Length("猫", 1), "got string of length 3, not 1"},
		{"LengthAtLeast/Equal", thestring.LengthAtLeast("ab", 2), ""},
		{"LengthAtLeast/False", thestring.LengthAtLeast("a", 2), "got string of length 1, less than 2"},
		{"LengthAtMost/Equal", thestring.LengthAtMost(name("ab"), 2), ""},
		{"LengthAtMost/False", thestring.LengthAtMost("ab", 1), "got string of length 2, greater than 1"},
		{"LengthBetween/Min", thestring.LengthBetween("", 0, 2), ""},
		{"LengthBetween/Max", thestring.LengthBetween("ab", 0, 2), ""},
		{"LengthBetween/Below", thestring.LengthBetween("a", 2, 3), "got string of length 1, outside [2, 3]"},
		{"LengthBetween/Above", thestring.LengthBetween("abcd", 2, 3), "got string of length 4, outside [2, 3]"},

		{"HasPrefix/True", thestring.HasPrefix(name("hello"), "he"), ""},
		{"HasPrefix/Empty", thestring.HasPrefix("hello", ""), ""},
		{"HasPrefix/False", thestring.HasPrefix("hello", "lo"), `got "hello" without prefix "lo"`},
		{"HasSuffix/True", thestring.HasSuffix(name("hello"), "lo"), ""},
		{"HasSuffix/Entire", thestring.HasSuffix("hello", "hello"), ""},
		{"HasSuffix/False", thestring.HasSuffix("hello", "he"), `got "hello" without suffix "he"`},

		{"MatchesRegex/Substring", thestring.MatchesRegex(name("a42b"), digits), ""},
		{"MatchesRegex/False", thestring.MatchesRegex("abc", digits), `got "abc" which does not match "[0-9]+"`},
		{"MatchesRegex/Nil", thestring.MatchesRegex("abc", nil), "got nil regular expression"},
		{"MatchesRegexAdhoc/True", thestring.MatchesRegexAdhoc(name("42"), "^[0-9]+$"), ""},
		{"MatchesRegexAdhoc/False", thestring.MatchesRegexAdhoc("a42b", "^[0-9]+$"), `got "a42b" which does not match "^[0-9]+$"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var errFunc assertiontesting.ErrFunc
			assert.Using(errFunc.Record).That(tc.err)

			if tc.want == "" {
				assert.FailingTest(t).That(errFunc.NotCalled())
			} else {
				assert.FailingTest(t).
					That(errFunc.Called()).
					That(errFunc.MessageFormatsTo(tc.want))
			}
		})
	}
}

func TestMatchesRegexAdhocInvalidPattern(t *testing.T) {
	err := thestring.MatchesRegexAdhoc("abc", "[")
	var syntaxErr *syntax.Error
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("expected a regexp syntax error, got %v", err)
	}
}
