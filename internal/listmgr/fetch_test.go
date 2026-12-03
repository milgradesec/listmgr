package listmgr

import (
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestFetchTransport(t *testing.T) {
	offline := errors.New("offline")
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "complete response"},
		{name: "transport error", err: offline},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &trackedBody{Reader: strings.NewReader("one.example\n")}
			client := &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
				if tc.err != nil {
					return nil, tc.err
				}
				return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
			})}
			got, err := fetch(context.Background(), client, "https://example.test/hosts")
			if tc.err != nil {
				if !errors.Is(err, offline) || errors.Is(err, errInvalidSourceURI) || got != "" {
					t.Fatalf("fetch = %q, %v; want a recoverable transport error", got, err)
				}
				return
			}
			if err != nil || got != "one.example\n" || !body.closed {
				t.Fatalf("fetch = %q, %v; body closed = %v", got, err, body.closed)
			}
		})
	}
}

func TestFetchHTTP(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "one.example")
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ok", http.StatusFound)
	})
	mux.HandleFunc("/truncated", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "200")
		fmt.Fprintln(w, "discard.example")
	})
	mux.HandleFunc("/bad-gzip", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		fmt.Fprintln(w, "discard.example")
	})
	for path, status := range map[string]int{"/no-content": 204, "/missing": 404, "/error": 500} {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			fmt.Fprintln(w, "discard.example")
		})
	}
	server := httptest.NewServer(mux)
	defer server.Close()

	for _, tc := range []struct {
		path string
		want string
	}{
		{"/ok", "one.example\n"},
		{"/redirect", "one.example\n"},
		{"/truncated", ""},
		{"/bad-gzip", ""},
		{"/no-content", ""},
		{"/missing", ""},
		{"/error", ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			got, err := fetch(context.Background(), server.Client(), server.URL+tc.path)
			if got != tc.want || (err != nil) != (tc.want == "") || errors.Is(err, errInvalidSourceURI) {
				t.Fatalf("fetch = %q, %v; want %q and recoverable error = %v", got, err, tc.want, tc.want == "")
			}
		})
	}
}

func TestFetchDecoding(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/gzip", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		writeCompressed(t, gzip.NewWriter(w))
	})
	mux.HandleFunc("/zlib", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "deflate")
		writeCompressed(t, zlib.NewWriter(w))
	})
	mux.HandleFunc("/raw-deflate", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "deflate")
		writer, err := flate.NewWriter(w, flate.DefaultCompression)
		if err != nil {
			t.Error(err)
			return
		}
		writeCompressed(t, writer)
	})
	mux.HandleFunc("/latin1", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=ISO-8859-1")
		fmt.Fprint(w, "# \xe9\none.example\n")
	})
	mux.HandleFunc("/utf8", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
		fmt.Fprint(w, "# é\none.example\n")
	})
	mux.HandleFunc("/utf16", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=UTF-16")
		if err := binary.Write(w, binary.LittleEndian, utf16.Encode([]rune("\ufeff# é\none.example\n"))); err != nil {
			t.Error(err)
		}
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	for _, path := range []string{"/gzip", "/zlib", "/raw-deflate", "/latin1", "/utf8", "/utf16"} {
		t.Run(path, func(t *testing.T) {
			body, err := fetch(context.Background(), server.Client(), server.URL+path)
			if err != nil {
				t.Fatal(err)
			}
			domains := make(map[string]struct{})
			parseDomains(body, domains)
			if _, found := domains["one.example"]; !found || len(domains) != 1 {
				t.Fatalf("body %q yielded %v; want one.example", body, domains)
			}
		})
	}
}

func TestFetchURIClassification(t *testing.T) {
	client := &http.Client{}
	for _, tc := range []struct {
		source string
		fatal  bool
	}{
		{"http://example.test/with space", true},
		{"http://example.test/%xx", true},
		{"http://127.0.0.1:1/?value=%xx", true},
		{"http://127.0.0.1:service/hosts", false},
		{"http://[::1]:service/hosts", true},
		{"relative/path", false},
		{"ftp://example.test/hosts", false},
	} {
		t.Run(tc.source, func(t *testing.T) {
			got, err := fetch(context.Background(), client, tc.source)
			if got != "" || err == nil || errors.Is(err, errInvalidSourceURI) != tc.fatal {
				t.Fatalf("fetch = %q, %v; want an error with fatal = %v", got, err, tc.fatal)
			}
		})
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func writeCompressed(t *testing.T, w io.WriteCloser) {
	t.Helper()
	if _, err := fmt.Fprintln(w, "one.example"); err != nil {
		t.Error(err)
	}
	if err := w.Close(); err != nil {
		t.Error(err)
	}
}
