//go:build !solution

package reverse

import (
	"strings"
	"unicode/utf8"
)

func Reverse(input string) string {
	build := new(strings.Builder)
	build.Grow(len(input))
	i := len(input)
	for i > 0 {
		run, size := utf8.DecodeLastRuneInString(input[:i])
		if run == utf8.RuneError {
			build.WriteRune(utf8.RuneError)
			i--
		} else {
			build.WriteRune(run)
			i -= size
		}
	}
	return build.String()
}
