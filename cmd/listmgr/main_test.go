package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want options
	}{
		{name: "defaults", want: options{input: "sources.conf", output: "out.list"}},
		{name: "short options", args: []string{"-i", "source file.conf", "-o", "result file.list"}, want: options{input: "source file.conf", output: "result file.list"}},
		{name: "long equals", args: []string{"--input=source file.conf", "--output=result file.list"}, want: options{input: "source file.conf", output: "result file.list"}},
		{name: "abbreviated options", args: []string{"--inp", "source file.conf", "--out", "result file.list"}, want: options{input: "source file.conf", output: "result file.list"}},
		{name: "attached values", args: []string{"-isource file.conf", "-oresult file.list"}, want: options{input: "source file.conf", output: "result file.list"}},
		{name: "first repeated option wins", args: []string{"--input=first.conf", "-i", "second.conf"}, want: options{input: "first.conf", output: "out.list"}},
		{name: "ignored positional", args: []string{"ignored", "--output=result.list"}, want: options{input: "sources.conf", output: "result.list"}},
		{name: "argument terminator", args: []string{"--", "--input=ignored.conf"}, want: options{input: "sources.conf", output: "out.list"}},
		{name: "short help", args: []string{"-h"}, want: options{input: "sources.conf", output: "out.list", help: true}},
		{name: "long help", args: []string{"--help"}, want: options{input: "sources.conf", output: "out.list", help: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseArgs(tc.args)
			if err != nil || got != tc.want {
				t.Fatalf("parseArgs = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestCLIRejectsInvalidOptions(t *testing.T) {
	for _, args := range [][]string{{"--unknown"}, {"--input"}, {"--input", "--output", "result.list"}} {
		var out, diagnostics bytes.Buffer
		if code := runCLI(args, &out, &diagnostics); code != 1 || diagnostics.Len() == 0 || out.Len() != 0 {
			t.Fatalf("%v: exit %d, stdout %q, stderr %q", args, code, &out, &diagnostics)
		}
	}
}

func TestCLIBinary(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "listmgr")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hosts" {
			fmt.Fprint(w, "0.0.0.0 zzz.example\naaa.example\n")
		} else {
			fmt.Fprint(w, "ZZZ.EXAMPLE\n")
		}
	}))
	defer server.Close()

	t.Run("help in an empty directory", func(t *testing.T) {
		cmd := exec.Command(binary, "--help")
		cmd.Dir = t.TempDir()
		var diagnostics bytes.Buffer
		cmd.Stderr = &diagnostics
		out, err := cmd.Output()
		if err != nil || !strings.Contains(string(out), "Usage:") || diagnostics.Len() != 0 {
			t.Fatalf("help: %v, stdout %q, stderr %q", err, out, &diagnostics)
		}
		entries, err := os.ReadDir(cmd.Dir)
		if err != nil || len(entries) != 0 {
			t.Fatalf("help wrote files: %v, %v", entries, err)
		}
	})

	for _, tc := range []struct {
		name, input, output, sourcePrefix string
		args                              []string
	}{
		{name: "default paths", input: "sources.conf", output: "out.list"},
		{name: "paths with spaces", input: "source file.conf", output: "result file.list", args: []string{"--input=source file.conf", "-o", "result file.list"}},
		{name: "recoverable source port", input: "sources.conf", output: "out.list", sourcePrefix: "http://127.0.0.1:service/hosts\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			config := []byte(tc.sourcePrefix + server.URL + "/hosts\n" + server.URL + "/domains\n")
			if err := os.WriteFile(filepath.Join(dir, tc.input), config, 0o600); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				cmd := exec.Command(binary, tc.args...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("execute: %v\n%s", err, out)
				}
				got, err := os.ReadFile(filepath.Join(dir, tc.output))
				if err != nil || string(got) != "aaa.example\nzzz.example\n" {
					t.Fatalf("output = %q, %v", got, err)
				}
			}
		})
	}
}
