//go:build !solution

package spacecollapse

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func CollapseSpaces(input string) string {
	build := strings.Builder{}
	build.Grow(len(input))
	i := 0
	flag := false
	for i < len(input) {
		run, size := utf8.DecodeRuneInString(input[i:])
		if run == utf8.RuneError {
			build.WriteRune(utf8.RuneError)
			i++
		} else {
			if unicode.IsSpace(run) {
				if !flag {
					build.WriteByte(' ')
					flag = true
				}
				i += size
			} else {
				build.WriteRune(run)
				flag = false
				i += size
			}
		}
	}
	return build.String()
}
