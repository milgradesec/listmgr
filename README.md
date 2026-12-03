# listmgr

[![CI](https://github.com/milgradesec/listmgr/actions/workflows/go-ci.yml/badge.svg)](https://github.com/milgradesec/listmgr/actions/workflows/go-ci.yml)
[![CodeQL](https://github.com/milgradesec/listmgr/actions/workflows/codeql-analysis.yml/badge.svg)](https://github.com/milgradesec/listmgr/actions/workflows/codeql-analysis.yml)
[![Codecov](https://codecov.io/gh/milgradesec/listmgr/branch/main/graph/badge.svg)](https://codecov.io/gh/milgradesec/listmgr)
![GitHub tag (latest by date)](https://img.shields.io/github/v/tag/milgradesec/listmgr)
![License](https://img.shields.io/github/license/milgradesec/listmgr)

`listmgr` combines remote domain lists and IPv4 hosts files into a sorted list of unique lowercase domains.

## Build

Use the Go version in [go.mod](go.mod). Build from the repository root.

```sh
go build -o bin/listmgr ./cmd/listmgr
```

On Windows, build `bin/listmgr.exe`.

```powershell
go build -o bin/listmgr.exe ./cmd/listmgr
```

## Usage

Create `sources.conf` with one HTTP or HTTPS URL per line. Blank lines and lines beginning with `#` are ignored.

```ini
##############
# Lists.conf #
##############

# Some ads and tracking lists
https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts
https://raw.githubusercontent.com/bigdargon/hostsVN/master/hosts
https://raw.githubusercontent.com/anudeepND/blacklist/master/adservers.txt
https://s3.amazonaws.com/lists.disconnect.me/simple_ad.txt
https://raw.githubusercontent.com/AdAway/adaway.github.io/master/hosts.txt
```

Run `listmgr` from the directory with your configuration.

```sh
./bin/listmgr --input sources.conf --output blocklist.list
```

On Windows, run `.\bin\listmgr.exe --input sources.conf --output blocklist.list`.
The default paths are `sources.conf` and `out.list`, relative to the working directory. Use `-i` and `-o` for the short options, and `--help` for usage.

The output uses one domain per line and LF line endings on every platform. A failed download is reported and the remaining sources are processed. When a configuration contains source URLs but none yields domains, the command writes an empty output file. A missing or empty configuration leaves the output untouched.

## Development

```sh
go vet ./...
go test ./...
go test -coverprofile=coverage.out ./...
```

The suite includes table-driven Go tests, Rapid properties, and CLI tests using a local HTTP server. When a Rapid property fails, rerun the named test with the seed or failure file printed by Rapid.
