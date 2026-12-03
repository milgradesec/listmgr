package listmgr

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/valid", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "ZZZ.EXAMPLE\n0.0.0.0 aaa.example\naaa.example\n")
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "omit.example", http.StatusNotFound)
	})
	mux.HandleFunc("/truncated", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "200")
		fmt.Fprintln(w, "omit.example")
	})
	mux.HandleFunc("/empty", func(http.ResponseWriter, *http.Request) {})
	server := httptest.NewServer(mux)
	defer server.Close()

	valid := server.URL + "/valid"
	missing := server.URL + "/missing"
	truncated := server.URL + "/truncated"
	const prior = "prior.example\n"

	for _, tc := range []struct {
		name, sources, prior, want, diagnostic string
		code                                   int
		absent, directory                      bool
	}{
		{name: "valid", sources: valid, prior: prior, want: "aaa.example\nzzz.example\n", diagnostic: "Accepted 3 domain lines"},
		{name: "partial failure", sources: missing + "\n" + truncated + "\n" + valid, prior: prior, want: "aaa.example\nzzz.example\n", diagnostic: "read response"},
		{name: "missing config preserves output", prior: prior, want: prior, diagnostic: "Failed to read sources"},
		{name: "missing config and output", diagnostic: "No valid sources found", absent: true},
		{name: "empty config preserves output", sources: "# comment\r\n\t ", prior: prior, want: prior, diagnostic: "No valid sources found"},
		{name: "invalid UTF-8 preserves output", sources: valid + "\n\xff", prior: prior, want: prior, diagnostic: "invalid UTF-8"},
		{name: "all failed truncates output", sources: missing + "\n" + truncated, prior: prior, diagnostic: "Found no valid domains"},
		{name: "all failed creates an empty output", sources: missing, diagnostic: "Found no valid domains"},
		{name: "valid but empty response", sources: server.URL + "/empty", prior: prior, diagnostic: "Found no valid domains"},
		{name: "malformed URI after success", sources: valid + "\nhttp://example.test/with space", prior: prior, want: prior, diagnostic: "invalid source URI", code: 1},
		{name: "malformed URI leaves missing output absent", sources: valid + "\nhttp://example.test/%xx", diagnostic: "invalid source URI", code: 1, absent: true},
		{name: "write failure", sources: valid, diagnostic: "Failed to write", directory: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			input := filepath.Join(dir, "source file.conf")
			output := filepath.Join(dir, "output file.list")
			if tc.sources != "" {
				if err := os.WriteFile(input, []byte(tc.sources), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.prior != "" {
				if err := os.WriteFile(output, []byte(tc.prior), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.directory {
				if err := os.Mkdir(output, 0o700); err != nil {
					t.Fatal(err)
				}
			}

			var log bytes.Buffer
			code := Run(context.Background(), input, output, &log)
			if code != tc.code || !strings.Contains(log.String(), tc.diagnostic) {
				t.Fatalf("exit %d, diagnostics %q; want exit %d and %q", code, log.String(), tc.code, tc.diagnostic)
			}
			if tc.directory {
				info, err := os.Stat(output)
				if err != nil || !info.IsDir() {
					t.Fatalf("destination directory changed: %v, %v", info, err)
				}
				return
			}
			got, err := os.ReadFile(output)
			if tc.absent {
				if !os.IsNotExist(err) {
					t.Fatalf("expected no output file; got %q, %v", got, err)
				}
			} else if err != nil || string(got) != tc.want {
				t.Fatalf("output = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
