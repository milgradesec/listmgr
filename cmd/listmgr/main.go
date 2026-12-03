package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/milgradesec/listmgr/internal/listmgr"
)

type options struct {
	input, output string
	help          bool
}

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, out, diagnostics io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	if opts.help {
		fmt.Fprint(out, "Usage: listmgr [-i | --input FILE] [-o | --output FILE] [-h | --help]\n"+
			"  -i, --input FILE   File with source URLs (default: sources.conf)\n"+
			"  -o, --output FILE  Domain list to write (default: out.list)\n"+
			"  -h, --help         Print this help\n")
		return 0
	}
	return listmgr.Run(context.Background(), opts.input, opts.output, diagnostics)
}

func parseArgs(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("listmgr", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.input, "input", "sources.conf", "file with source URLs")
	flags.StringVar(&opts.output, "output", "out.list", "domain list to write")
	flags.BoolVar(&opts.help, "help", false, "print this help")

	normalized, err := normalizeOptions(args)
	if err != nil {
		return opts, err
	}
	err = flags.Parse(normalized)
	return opts, err
}

// Canonicalize the option forms and first-value precedence used by Commons CLI.
func normalizeOptions(args []string) ([]string, error) {
	var normalized []string
	seen := make(map[string]bool)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			continue
		}
		name, value, attached := optionParts(arg)
		switch {
		case name == "":
			return nil, fmt.Errorf("unrecognized option %q", arg)
		case name == "help":
			if attached {
				return nil, fmt.Errorf("option %q does not take a value", arg)
			}
			normalized = append(normalized, "--help")
			continue
		case !attached:
			if i+1 == len(args) || args[i+1] == "--" {
				return nil, fmt.Errorf("missing value for %q", arg)
			}
			next, _, _ := optionParts(args[i+1])
			if next != "" {
				return nil, fmt.Errorf("missing value for %q", arg)
			}
			i++
			value = args[i]
		}
		if !seen[name] {
			normalized = append(normalized, "--"+name+"="+value)
			seen[name] = true
		}
	}
	return normalized, nil
}

func optionParts(arg string) (name, value string, attached bool) {
	option, hasDash := strings.CutPrefix(arg, "-")
	if !hasDash {
		return "", "", false
	}
	option, long := strings.CutPrefix(option, "-")
	key, value, attached := strings.Cut(option, "=")
	if key == "" {
		return "", "", false
	}
	for _, name := range []string{"input", "output", "help"} {
		if strings.HasPrefix(name, key) {
			return name, value, attached
		}
		if !long && name != "help" && key[0] == name[0] {
			return name, option[1:], true
		}
	}
	return "", "", false
}
