package listmgr

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
)

// Run reads the configured sources and returns the CLI's exit status.
func Run(ctx context.Context, input, output string, diagnostics io.Writer) int {
	logger := log.New(diagnostics, "", 0)
	sources, err := loadSources(input)
	if err != nil {
		logger.Printf("Failed to read sources from %q: %v", input, err)
	}
	if len(sources) == 0 {
		logger.Printf("No valid sources found in %q", input)
		return 0
	}

	logger.Printf("Loaded %d sources from %q", len(sources), input)
	client := &http.Client{}
	domains := make(map[string]struct{})
	for _, source := range sources {
		body, err := fetch(ctx, client, source)
		if err != nil {
			logger.Printf("Failed to fetch %q: %v", source, err)
			if errors.Is(err, errInvalidSourceURI) {
				return 1
			}
			continue
		}
		accepted := parseDomains(body, domains)
		logger.Printf("Accepted %d domain lines from %q", accepted, source)
	}

	if err := writeOutput(output, domains); err != nil {
		logger.Printf("Failed to write data to %q: %v", output, err)
		return 0
	}
	if len(domains) == 0 {
		logger.Print("Found no valid domains from sources")
	} else {
		logger.Printf("Total unique domains: %d", len(domains))
	}
	return 0
}
