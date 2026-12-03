package listmgr

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestLoadSourceFixture(t *testing.T) {
	sources, err := loadSources("testdata/source-urls.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 30 {
		t.Fatalf("got %d sources, want 30", len(sources))
	}
}

func TestLoadSources(t *testing.T) {
	for _, test := range []struct {
		name, input string
		want        []string
	}{
		{
			name:  "line endings and literal entries",
			input: "# comment\r\n\t \r https://one.example/list \rhttps://two.example/list\n # retained\nhttps://two.example/list",
			want:  []string{" https://one.example/list ", "https://two.example/list", " # retained", "https://two.example/list"},
		},
		{
			name:  "Java blank characters",
			input: "\x1c\n\u2003\n\u00a0\n\u0085\n",
			want:  []string{"\u00a0", "\u0085"},
		},
		{name: "empty", input: "\r\n# comment\n\t"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := loadSources(writeSources(t, test.input))
			if err != nil || !slices.Equal(got, test.want) {
				t.Fatalf("loadSources = %q, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestLoadSourcesRejectsInvalidUTF8(t *testing.T) {
	got, err := loadSources(writeSources(t, "https://one.example/list\n\xff"))
	if err == nil || len(got) != 0 {
		t.Fatalf("loadSources = %q, %v; want no sources and an error", got, err)
	}
}

func TestSourceOrderProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		paths := rapid.SliceOfN(rapid.StringMatching("[a-c]{1,3}"), 0, 20).Draw(t, "paths")
		newline := rapid.SampledFrom([]string{"\n", "\r\n"}).Draw(t, "newline")
		var want []string
		lines := []string{"# heading", ""}
		for _, path := range paths {
			source := "https://example.test/" + path
			want = append(want, source)
			lines = append(lines, source)
			if rapid.Bool().Draw(t, "insert comment") {
				lines = append(lines, "# comment", " \t")
			}
		}
		got := sourceLines(strings.Join(lines, newline))
		if !slices.Equal(got, want) {
			t.Fatalf("sourceLines = %q; want %q", got, want)
		}
	})
}

func writeSources(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sources.conf")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
