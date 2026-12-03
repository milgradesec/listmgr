package listmgr

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"golang.org/x/text/encoding/ianaindex"
)

var errInvalidSourceURI = errors.New("invalid source URI")

func fetch(ctx context.Context, client *http.Client, source string) (string, error) {
	if strings.ContainsAny(source, "\"<>\\^`{|}") ||
		strings.ContainsFunc(source, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return "", errInvalidSourceURI
	}
	if _, err := url.PathUnescape(source); err != nil {
		return "", fmt.Errorf("%w: %w", errInvalidSourceURI, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		if hasRegistryAuthorityPort(source) {
			return "", err
		}
		return "", fmt.Errorf("%w: %w", errInvalidSourceURI, err)
	}
	request.Header.Set("Accept-Encoding", "gzip, deflate")

	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP status %d", response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}
	encodings := strings.Join(response.Header.Values("Content-Encoding"), ",")
	body, err = decompress(body, encodings)
	if err != nil {
		return "", err
	}
	return decodeText(body, response.Header.Get("Content-Type"))
}

// Java treats a nonnumeric port on a non-IPv6 host as a registry-based authority.
// Check the remaining URI syntax without the port, but never send that request.
func hasRegistryAuthorityPort(source string) bool {
	prefix, location, found := strings.Cut(source, "//")
	if !found || (prefix != "" && !strings.HasSuffix(prefix, ":")) {
		return false
	}
	authority, tail := location, ""
	if end := strings.IndexAny(location, "/?#"); end >= 0 {
		authority, tail = location[:end], location[end:]
	}
	hostStart := strings.LastIndexByte(authority, '@') + 1
	hostPort := authority[hostStart:]
	host, port, hasPort := strings.Cut(hostPort, ":")
	if !hasPort || strings.Trim(port, "0123456789") == "" || strings.ContainsAny(hostPort, "[]") {
		return false
	}
	_, err := url.Parse(prefix + "//" + authority[:hostStart] + host + tail)
	return err == nil
}

func decompress(body []byte, encodings string) ([]byte, error) {
	encodingsList := strings.Split(encodings, ",")
	for i := len(encodingsList) - 1; i >= 0; i-- {
		encoding := strings.ToLower(strings.TrimSpace(encodingsList[i]))
		reader := bytes.NewReader(body)
		var decoder io.ReadCloser
		var err error
		switch encoding {
		case "gzip", "x-gzip":
			decoder, err = gzip.NewReader(reader)
		case "deflate":
			// Apache accepts both RFC 1950 wrappers and raw RFC 1951 streams.
			decoder, err = zlib.NewReader(reader)
			if errors.Is(err, zlib.ErrHeader) {
				reader.Reset(body)
				decoder, err = flate.NewReader(reader), nil
			}
		default:
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", encoding, err)
		}
		body, err = io.ReadAll(decoder)
		decoder.Close()
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", encoding, err)
		}
	}
	return body, nil
}

func decodeText(body []byte, contentType string) (string, error) {
	charset := "ISO-8859-1"
	if contentType != "" {
		mediaType, params, err := mime.ParseMediaType(contentType)
		if err != nil {
			return "", fmt.Errorf("read content type: %w", err)
		}
		if declared := params["charset"]; declared != "" {
			charset = declared
		} else if mediaType == "application/json" {
			charset = "UTF-8"
		}
	}
	encoding, err := ianaindex.MIME.Encoding(charset)
	if err != nil || encoding == nil {
		return "", fmt.Errorf("unsupported charset %q", charset)
	}
	decoded, err := encoding.NewDecoder().Bytes(body)
	if err != nil {
		return "", fmt.Errorf("decode charset %q: %w", charset, err)
	}
	return string(decoded), nil
}
