package listmgr

import (
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

var sourceLineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n")

func loadSources(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("invalid UTF-8")
	}
	return sourceLines(string(data)), nil
}

func sourceLines(data string) []string {
	var sources []string
	for line := range strings.SplitSeq(sourceLineEndings.Replace(data), "\n") {
		if !strings.HasPrefix(line, "#") && strings.TrimFunc(line, javaWhitespace) != "" {
			sources = append(sources, line)
		}
	}
	return sources
}

// Java's isBlank and stripTrailing use Character.isWhitespace.
func javaWhitespace(r rune) bool {
	switch r {
	case '\u001c', '\u001d', '\u001e', '\u001f':
		return true
	case '\u0085', '\u00a0', '\u2007', '\u202f':
		return false
	}
	return unicode.IsSpace(r)
}
