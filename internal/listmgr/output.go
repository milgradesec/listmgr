package listmgr

import (
	"bufio"
	"errors"
	"io"
	"maps"
	"os"
	"slices"
)

func writeOutput(path string, domains map[string]struct{}) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	err = writeDomains(file, domains)
	return errors.Join(err, file.Close())
}

func writeDomains(out io.Writer, domains map[string]struct{}) error {
	ordered := slices.AppendSeq(make([]string, 0, len(domains)), maps.Keys(domains))
	slices.Sort(ordered)
	writer := bufio.NewWriter(out)
	for _, domain := range ordered {
		if _, err := writer.WriteString(domain + "\n"); err != nil {
			return err
		}
	}
	return writer.Flush()
}
