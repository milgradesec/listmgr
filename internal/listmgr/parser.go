package listmgr

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var domainLine = regexp.MustCompile(`^(?:[0-9]{1,3}(?:\.[0-9]{1,3}){3}[\t-\r ]+)?([a-z0-9][a-z0-9.-]*\.[a-z]{2,})$`)

func parseDomains(body string, domains map[string]struct{}) int {
	accepted := 0
	for line := range strings.SplitSeq(body, "\n") {
		if domain := parseDomain(line); domain != "" {
			if _, present := domains[domain]; !present {
				// A regexp substring can otherwise keep the entire response alive.
				domains[strings.Clone(domain)] = struct{}{}
			}
			accepted++
		}
	}
	return accepted
}

func parseDomain(line string) string {
	switch comment := strings.IndexByte(line, '#'); {
	case comment == 0:
		return ""
	case comment > 0:
		// The Java parser drops one UTF-16 code unit before an inline comment.
		r, width := utf8.DecodeLastRuneInString(line[:comment])
		if r > 0xffff {
			return "" // The remaining surrogate cannot match the domain grammar.
		}
		line = strings.TrimRightFunc(line[:comment-width], javaWhitespace)
	}
	line = strings.Map(func(r rune) rune {
		switch r {
		case '\r':
			return -1
		case '\u0130':
			return r // Java's default lowercase mapping includes a combining dot.
		default:
			return unicode.ToLower(r)
		}
	}, line)
	match := domainLine.FindStringSubmatch(line)
	if match == nil {
		return ""
	}
	return match[1]
}
