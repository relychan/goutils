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
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/relychan/goutils/httperror"
)

// Doer abstracts an interface for sending HTTP requests.
type Doer interface {
	// Do sends an HTTP request and returns an HTTP response, following policy
	// (such as redirects, cookies, auth) as configured on the client.
	Do(req *http.Request) (*http.Response, error)
}

// NewIPValidationTransport returns a clone of the transport whose connections are validated
// with [ValidateIP], using a dialer from [NewIPValidationDialer]. If transport is nil,
// a clone of [http.DefaultTransport] is used.
//
// To keep the validation effective, the returned transport does not use a proxy,
// because the dialer would validate the proxy IP instead of the target IP,
// and custom DialContext / DialTLSContext functions of the transport are replaced.
func NewIPValidationTransport(
	transport *http.Transport,
	options ValidateIPOptions,
) *http.Transport {
	var result *http.Transport

	if transport != nil {
		result = transport.Clone()
	} else if defaultTransport, ok := http.DefaultTransport.(*http.Transport); ok {
		result = defaultTransport.Clone()
	} else {
		result = &http.Transport{}
	}

	dialer := NewIPValidationDialer(&net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}, options)

	result.Proxy = nil
	result.OnProxyConnectResponse = nil
	result.DialContext = dialer.DialContext
	result.Dial = nil //nolint:staticcheck
	result.DialTLSContext = nil
	result.DialTLS = nil //nolint:staticcheck

	return result
}

// ExtractHeaders converts the http.Header to string map with lowercase header names.
func ExtractHeaders(headers http.Header) map[string]string {
	result := make(map[string]string, len(headers))

	for key, values := range headers {
		if len(values) == 0 {
			continue
		}

		lowerKey := strings.ToLower(key)

		result[lowerKey] = normalizeHeaderValues(values)
	}

	return result
}

// CloseResponse gracefully closes the HTTP response and tries to drain the body if it exists.
// It makes a best effort to reuse the HTTP connection.
func CloseResponse(resp *http.Response) {
	if resp == nil || resp.Body == nil || resp.Body == http.NoBody {
		return
	}

	contentLength := resp.ContentLength
	if contentLength == -1 {
		rawContentLength := resp.Header["Content-Length"]
		if len(rawContentLength) > 0 {
			intContentLength, err := strconv.ParseInt(rawContentLength[0], 10, 64)
			if err == nil {
				contentLength = intContentLength
			}
		}
	}

	if contentLength == -1 || contentLength <= httperror.MaxPostCloseReadBytes {
		_, _ = io.CopyN(io.Discard, resp.Body, httperror.MaxPostCloseReadBytes+1) //nolint:errcheck
	}

	CatchWarnErrorFunc(resp.Body.Close)
}

func normalizeHeaderValues(values []string) string {
	for i := len(values) - 1; i >= 0; i-- { //nolint:modernize,nolintlint
		v := values[i]
		if v == "" {
			continue
		}

		return v
	}

	return ""
}
