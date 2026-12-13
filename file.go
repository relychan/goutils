// Copyright 2026 RelyChan Pte. Ltd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package goutils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/pb33f/go-yaml"
	"github.com/relychan/goutils/httperror"
)

// ErrFileTooLarge occurs when the file content exceeds the max size set by [DownloadFileWithMaxSize].
var ErrFileTooLarge = errors.New("file is too large")

var (
	errTooManyRedirects             = errors.New("stopped after 10 redirects")
	errFilePathRequired             = errors.New("file path is required")
	errInvalidFilePath              = errors.New("invalid file path")
	errDisallowedFilePath           = errors.New("file path is not allowed to read")
	errFileNoContent                = errors.New("file has no content")
	errUnsupportedFilePathExtension = errors.New("only {json,yaml,yml} extension is supported")
)

// ReadJSONOrYAMLFile reads and decodes a JSON or YAML document from the given source,
// which may be a local file path or an HTTP/HTTPS URL.
func ReadJSONOrYAMLFile[T any](
	ctx context.Context,
	filePath string,
	options ...DownloadFileOption,
) (*T, error) {
	file, ext, err := FileReaderFromPath(ctx, filePath, options...)
	if err != nil {
		return nil, err
	}

	defer CatchWarnErrorFunc(file.Close)

	switch ext {
	case ".json":
		var result T

		err = json.NewDecoder(file).Decode(&result)
		// Drain the remaining data, up to a limit, so the HTTP connection can be reused.
		_, _ = io.CopyN(io.Discard, file, httperror.MaxPostCloseReadBytes) //nolint:errcheck

		if err != nil {
			return nil, err
		}

		return &result, nil
	case ".yaml", ".yml":
		var result T

		loader, err := yaml.NewLoader(file)
		if err != nil {
			return nil, err
		}

		err = loader.Load(&result)
		if err != nil {
			return nil, err
		}

		// Drain the remaining data, up to a limit, so the HTTP connection can be reused.
		_, _ = io.CopyN(io.Discard, file, httperror.MaxPostCloseReadBytes) //nolint:errcheck

		return &result, nil
	default:
		return nil, errUnsupportedFilePathExtension
	}
}

// ReadMultiFromJSONOrYAMLFile reads and decodes multiple JSON or YAML documents from the given source,
// which may be a local file path or an HTTP/HTTPS URL.
func ReadMultiFromJSONOrYAMLFile[T any](
	ctx context.Context,
	filePath string,
	options ...DownloadFileOption,
) ([]T, error) {
	file, ext, err := FileReaderFromPath(ctx, filePath, options...)
	if err != nil {
		return nil, err
	}

	defer CatchWarnErrorFunc(file.Close)

	switch ext {
	case ".json":
		return LoadMultiJSONDocumentStream[T](file)
	case ".yaml", ".yml":
		return LoadMultiYAMLDocumentStream[T](file)
	default:
		return nil, errUnsupportedFilePathExtension
	}
}

// FileReaderFromPath reads content from either a local filesystem path or an HTTP/HTTPS URL.
//
// Supported URL schemes are "http" and "https". If the provided path parses as a URL
// with one of these schemes, an HTTP GET request is issued using http.DefaultClient
// without an explicit timeout configured. Callers that require timeouts or custom
// HTTP behavior should set a client with [DownloadFileWithHTTPClient].
//
// Host, path and IP rules are checked against the URL before the request and, if the client
// is an [*http.Client], against every redirect. Other [Doer] implementations must validate
// redirects themselves. The IP rules of [DownloadFileWithValidateIPOptions] resolve the hostname
// before the request; to protect against DNS rebinding as well, use a client whose transport
// comes from [NewIPValidationTransport].
//
// For other schemes, or if the input does not represent an http/https URL, the value
// is treated as a filesystem path, made absolute with filepath.Abs, and opened via os.Open.
//
// With [DownloadFileWithMaxSize], reading more than the max size returns [ErrFileTooLarge].
//
// The caller is responsible for closing the returned io.ReadCloser when finished with it.
func FileReaderFromPath(
	ctx context.Context,
	filePath string,
	options ...DownloadFileOption,
) (io.ReadCloser, string, error) {
	defaultOptions := &downloadFileOptions{
		HTTPClient: http.DefaultClient,
	}

	for _, opt := range options {
		if opt == nil {
			continue
		}

		opt(defaultOptions)
	}

	filePath = strings.TrimSpace(filePath)
	if filePath == "" {
		return nil, "", errFilePathRequired
	}

	fileURL, err := ParseFilePathOrHTTPURL(filePath)
	if err != nil {
		return nil, "", err
	}

	if fileURL != nil {
		return fileReaderFromURL(ctx, fileURL, filePath, defaultOptions)
	}

	filePath, err = filepath.Abs(filePath)
	if err != nil {
		return nil, "", err
	}

	err = validateFilePathRules(filePath, filepath.Match, defaultOptions)
	if err != nil {
		return nil, "", err
	}

	reader, err := os.Open(filePath) //nolint:gosec
	if err != nil {
		return nil, "", err
	}

	ext := filepath.Ext(filePath)

	return limitReadCloser(reader, defaultOptions.MaxSize), strings.ToLower(ext), nil
}

func fileReaderFromURL(
	ctx context.Context,
	fileURL *url.URL,
	filePath string,
	options *downloadFileOptions,
) (io.ReadCloser, string, error) {
	err := validateDownloadURL(ctx, fileURL, options)
	if err != nil {
		return nil, "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, filePath, nil)
	if err != nil {
		return nil, "", err
	}

	// The body is closed on error, or returned to the caller who must close it.
	resp, err := downloadHTTPClient(options).Do(req) //nolint:bodyclose
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode != http.StatusOK {
		respError := httperror.NewHTTPErrorFromResponse(resp)
		respError.Title = "Read File Failure"

		return nil, "", respError
	}

	if resp.Body == nil || resp.Body == http.NoBody {
		return nil, "", errFileNoContent
	}

	if options.MaxSize > 0 && resp.ContentLength > options.MaxSize {
		CloseResponse(resp)

		return nil, "", fmt.Errorf("%w: limit is %d bytes", ErrFileTooLarge, options.MaxSize)
	}

	ext := strings.ToLower(path.Ext(fileURL.Path))

	return limitReadCloser(resp.Body, options.MaxSize), ext, nil
}

// downloadHTTPClient returns the HTTP client of the options. If the client is an [*http.Client]
// and URL rules are set, it returns a copy that validates every redirect against the rules.
func downloadHTTPClient(options *downloadFileOptions) Doer {
	httpClient, ok := options.HTTPClient.(*http.Client)
	if !ok || httpClient == nil || !options.hasURLRules() {
		return options.HTTPClient
	}

	client := *httpClient
	next := client.CheckRedirect

	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		err := validateDownloadURL(req.Context(), req.URL, options)
		if err != nil {
			return err
		}

		if next != nil {
			return next(req, via)
		}

		// Same as the default policy of http.Client.
		if len(via) >= 10 {
			return errTooManyRedirects
		}

		return nil
	}

	return &client
}

// validateDownloadURL validates the URL against the host, path and IP rules of the options.
func validateDownloadURL(
	ctx context.Context,
	fileURL *url.URL,
	options *downloadFileOptions,
) error {
	if len(options.AllowedHosts) > 0 || len(options.BlockedHosts) > 0 {
		err := validateHostWithOptions(fileURL.Host, fileURL.Hostname(), &ValidateHTTPURLOptions{
			AllowedHosts: options.AllowedHosts,
			BlockedHosts: options.BlockedHosts,
		})
		if err != nil {
			return err
		}
	}

	err := validateFilePathRules(fileURL.Path, path.Match, options)
	if err != nil {
		return err
	}

	if options.IPOptions != nil {
		return ValidateIPOrDomain(ctx, fileURL.Hostname(), *options.IPOptions)
	}

	return nil
}

// limitReadCloser wraps the reader to return [ErrFileTooLarge] after reading more than maxSize bytes.
// If maxSize is not positive, the reader is returned as is.
func limitReadCloser(reader io.ReadCloser, maxSize int64) io.ReadCloser {
	if maxSize <= 0 {
		return reader
	}

	return &maxSizeReadCloser{
		ReadCloser: reader,
		limit:      maxSize,
		remaining:  maxSize,
	}
}

type maxSizeReadCloser struct {
	io.ReadCloser

	limit     int64
	remaining int64
	err       error
}

// Read implements io.Reader.
func (r *maxSizeReadCloser) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}

	if len(p) == 0 {
		return 0, nil
	}

	// Read one more byte than remaining to detect if the content exceeds the limit.
	if int64(len(p))-1 > r.remaining {
		p = p[:r.remaining+1]
	}

	n, err := r.ReadCloser.Read(p)
	if int64(n) <= r.remaining {
		r.remaining -= int64(n)
		r.err = err

		return n, err
	}

	n = int(r.remaining)
	r.remaining = 0
	r.err = fmt.Errorf("%w: limit is %d bytes", ErrFileTooLarge, r.limit)

	return n, r.err
}

func validateFilePath(filePath string) error {
	if filePath == "" || filePath == "." {
		return nil
	}

	switch filePath[0] {
	case '~':
		if filepath.Separator == '\\' {
			// home-directory is not valid in Windows.
			return errInvalidFilePath
		}

		filePath = filePath[1:]
	case '.':
		if filePath[1] == filepath.Separator {
			filePath = filePath[1:]
		}
	default:
	}

	if len(filePath) > 0 && filePath[0] == filepath.Separator {
		filePath = filePath[1:]
	}

	// allow traversal path prefixes.
	for filePath != "" {
		part := filePath

		slashIndex := strings.IndexRune(filePath, filepath.Separator)
		if slashIndex > -1 {
			part = filePath[:slashIndex]
		}

		if part != ".." {
			if !fs.ValidPath(filePath) {
				return errInvalidFilePath
			}

			return nil
		}

		if slashIndex > -1 {
			filePath = filePath[slashIndex+1:]
		}
	}

	return nil
}

func validateFilePathRules(
	filePath string,
	matchFunc func(pattern string, name string) (matched bool, err error),
	options *downloadFileOptions,
) error {
	isMatched := len(options.IncludePaths) == 0

	for _, includedPath := range options.IncludePaths {
		matched, err := matchFunc(includedPath, filePath)
		if err != nil {
			return err
		}

		if matched {
			isMatched = true

			break
		}
	}

	if !isMatched {
		return errDisallowedFilePath
	}

	for _, excludedPath := range options.ExcludePaths {
		matched, err := matchFunc(excludedPath, filePath)
		if err != nil {
			return err
		}

		if matched {
			return errDisallowedFilePath
		}
	}

	return nil
}

type downloadFileOptions struct {
	HTTPClient   Doer
	IncludePaths []string
	ExcludePaths []string
	AllowedHosts []string
	BlockedHosts []string
	IPOptions    *ValidateIPOptions
	MaxSize      int64
}

func (o *downloadFileOptions) hasURLRules() bool {
	return len(o.AllowedHosts) > 0 || len(o.BlockedHosts) > 0 ||
		len(o.IncludePaths) > 0 || len(o.ExcludePaths) > 0 ||
		o.IPOptions != nil
}

// DownloadFileOption abstracts a function to configure options for loading files.
type DownloadFileOption func(opts *downloadFileOptions)

// DownloadFileWithHTTPClient creates an option to set a custom HTTP client to load file.
func DownloadFileWithHTTPClient(client Doer) DownloadFileOption {
	return func(opts *downloadFileOptions) {
		if client == nil {
			opts.HTTPClient = http.DefaultClient
		} else {
			opts.HTTPClient = client
		}
	}
}

// DownloadFileIncludingPaths creates an option to set a list of paths to be included.
func DownloadFileIncludingPaths(paths []string) DownloadFileOption {
	return func(opts *downloadFileOptions) {
		opts.IncludePaths = paths
	}
}

// DownloadFileExcludingPaths creates an option to set a list of paths to be excluded.
func DownloadFileExcludingPaths(paths []string) DownloadFileOption {
	return func(opts *downloadFileOptions) {
		opts.ExcludePaths = paths
	}
}

// DownloadFileWithAllowedHosts creates an option to set a list of allowed hosts for URL.
// See [ValidateHTTPURLOptions] for the rule syntax.
func DownloadFileWithAllowedHosts(hosts []string) DownloadFileOption {
	return func(opts *downloadFileOptions) {
		opts.AllowedHosts = hosts
	}
}

// DownloadFileWithBlockedHosts creates an option to set a list of blocked hosts for URL.
// See [ValidateHTTPURLOptions] for the rule syntax.
func DownloadFileWithBlockedHosts(hosts []string) DownloadFileOption {
	return func(opts *downloadFileOptions) {
		opts.BlockedHosts = hosts
	}
}

// DownloadFileWithValidateIPOptions creates an option to validate the IPs of the URL hostname
// with [ValidateIPOrDomain], before the request and on every redirect.
// It does not protect against DNS rebinding: see [FileReaderFromPath].
func DownloadFileWithValidateIPOptions(options ValidateIPOptions) DownloadFileOption {
	return func(opts *downloadFileOptions) {
		opts.IPOptions = &options
	}
}

// DownloadFileWithMaxSize creates an option to set the max size in bytes of the file content,
// for both URLs and local files. Reading more than the max size returns [ErrFileTooLarge].
// A size of zero or less means no limit, which is the default.
func DownloadFileWithMaxSize(size int64) DownloadFileOption {
	return func(opts *downloadFileOptions) {
		opts.MaxSize = size
	}
}
