package listmgr

import (
	"maps"
	"os"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestParseDomainFixture(t *testing.T) {
	content, err := os.ReadFile("testdata/hosts.txt")
	if err != nil {
		t.Fatal(err)
	}
	domains := make(map[string]struct{})
	parseDomains(string(content), domains)
	want := map[string]struct{}{
		"advertising.com": {}, "localhost.localdomain": {}, "malware.com": {}, "minerino.com": {},
	}
	if !maps.Equal(domains, want) {
		t.Fatalf("got domains %v; want %v", domains, want)
	}
}

func TestParseDomains(t *testing.T) {
	for _, test := range []struct {
		name, input string
		want        string
	}{
		{name: "bare mixed case", input: "EXAMPLE.COM\r\n", want: "example.com"},
		{name: "IPv4 syntax only", input: "999.1.2.3\vAPP.Example", want: "app.example"},
		{name: "IPv6", input: "::1 app.example"},
		{name: "plain leading whitespace", input: " app.example"},
		{name: "plain trailing whitespace", input: "app.example "},
		{name: "comment at column one", input: "#app.example"},
		{name: "comment after whitespace", input: "app.example\t # note", want: "app.example"},
		{name: "adjacent inline comment", input: "app.example#note", want: "app.exampl"},
		{name: "supplementary character before comment", input: "app.example😀#note"},
		{name: "uppercase dotted I", input: "app.İO"},
		{name: "long comment", input: "#" + strings.Repeat("x", 70_000) + "\napp.example", want: "app.example"},
		{name: "empty", input: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			domains := make(map[string]struct{})
			accepted := parseDomains(test.input, domains)
			if test.want == "" {
				if accepted != 0 || len(domains) != 0 {
					t.Fatalf("got %d accepted and %v; want none", accepted, domains)
				}
			} else if _, found := domains[test.want]; !found || len(domains) != 1 || accepted != 1 {
				t.Fatalf("got %d accepted and %v; want %s", accepted, domains, test.want)
			}
		})
	}
}

func TestParseCountsAcceptedLines(t *testing.T) {
	domains := make(map[string]struct{})
	first := parseDomains("APP.EXAMPLE\n0.0.0.0 app.example", domains)
	second := parseDomains("app.example\nother.example", domains)
	if first != 2 || second != 2 || len(domains) != 2 {
		t.Fatalf("accepted counts = %d, %d; unique = %d", first, second, len(domains))
	}
}

func TestDomainUnionProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		names := rapid.SliceOfN(rapid.StringMatching("[a-z][a-z0-9-]{0,10}"), 0, 20).Draw(t, "labels")
		want := make(map[string]struct{})
		lines := []string{"# header"}
		for _, name := range names {
			domain := name + ".example"
			want[domain] = struct{}{}
			line := domain
			if rapid.Bool().Draw(t, "uppercase") {
				line = strings.ToUpper(line)
			}
			if rapid.Bool().Draw(t, "hosts entry") {
				line = "127.0.0.1\t" + line
			}
			if rapid.Bool().Draw(t, "comment") {
				line += " # note"
			}
			lines = append(lines, line, domain)
		}
		permuted := rapid.Permutation(lines).Draw(t, "order")
		split := rapid.IntRange(0, len(permuted)).Draw(t, "source boundary")
		got := make(map[string]struct{})
		parseDomains(strings.Join(permuted[:split], "\r\n"), got)
		parseDomains(strings.Join(permuted[split:], "\n"), got)
		if !maps.Equal(got, want) {
			t.Fatalf("got domains %v; want %v", got, want)
		}
	})
}
