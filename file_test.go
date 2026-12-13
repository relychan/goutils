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
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/relychan/goutils/httperror"
)

func TestReadJSONOrYAMLFile(t *testing.T) {
	t.Run("read_json", func(t *testing.T) {
		result, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), "testdata/config.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := map[string]string{"foo": "baz"}

		if !reflect.DeepEqual(*result, expected) {
			t.Fatalf("expected %v, got: %v", expected, *result)
		}
	})

	t.Run("read_yaml", func(t *testing.T) {
		result, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), "testdata/config.yaml")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := map[string]string{"foo": "bar"}

		if !reflect.DeepEqual(*result, expected) {
			t.Fatalf("expected %v, got: %v", expected, *result)
		}
	})

	t.Run("path_required", func(t *testing.T) {
		_, err := ReadJSONOrYAMLFile[string](context.Background(), "")
		if !errors.Is(err, errFilePathRequired) {
			t.Fatalf("expected error: %s, got: %s", errFilePathRequired, err)
		}
	})

	t.Run("file_not_found", func(t *testing.T) {
		_, err := ReadJSONOrYAMLFile[string](context.Background(), "testdata/not-found.json")
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected error: %s, got: %s", os.ErrNotExist, err)
		}

		_, err = ReadJSONOrYAMLFile[string](context.Background(), "testdata/not-found.yaml")
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected error: %s, got: %s", os.ErrNotExist, err)
		}
	})
}

func TestReadJSONOrYAMLFile_URL(t *testing.T) {
	t.Run("read_json_from_http_url", func(t *testing.T) {
		// Create a test HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"name": "test", "value": 123}`))
		}))
		defer server.Close()

		type TestData struct {
			Name  string `json:"name"`
			Value int    `json:"value"`
		}

		result, err := ReadJSONOrYAMLFile[TestData](context.Background(), server.URL+"/config.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if result.Name != "test" {
			t.Errorf("expected name 'test', got: %s", result.Name)
		}

		if result.Value != 123 {
			t.Errorf("expected value 123, got: %d", result.Value)
		}
	})

	t.Run("read_yaml_from_http_url", func(t *testing.T) {
		// Create a test HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/x-yaml")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("name: test\nvalue: 456\n"))
		}))
		defer server.Close()

		type TestData struct {
			Name  string `yaml:"name"`
			Value int    `yaml:"value"`
		}

		result, err := ReadJSONOrYAMLFile[TestData](context.Background(), server.URL+"/config.yaml")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if result.Name != "test" {
			t.Errorf("expected name 'test', got: %s", result.Name)
		}

		if result.Value != 456 {
			t.Errorf("expected value 456, got: %d", result.Value)
		}
	})

	t.Run("read_yml_from_http_url", func(t *testing.T) {
		// Create a test HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/x-yaml")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("foo: bar\nbaz: qux\n"))
		}))
		defer server.Close()

		result, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/config.yml")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := map[string]string{"foo": "bar", "baz": "qux"}
		if !reflect.DeepEqual(*result, expected) {
			t.Errorf("expected %v, got: %v", expected, *result)
		}
	})

	t.Run("unsupported_extension", func(t *testing.T) {
		_, err := ReadJSONOrYAMLFile[string](context.Background(), "testdata/config.txt")
		if !errors.Is(err, errUnsupportedFilePathExtension) {
			t.Fatalf("expected error: %s, got: %s", errUnsupportedFilePathExtension, err)
		}
	})

	t.Run("read_json_from_https_url", func(t *testing.T) {
		// Create a test HTTPS server
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"secure": true}`))
		}))
		defer server.Close()

		// Use the test server's client which trusts the test certificate
		originalClient := http.DefaultClient
		http.DefaultClient = server.Client()
		defer func() { http.DefaultClient = originalClient }()

		type TestData struct {
			Secure bool `json:"secure"`
		}

		result, err := ReadJSONOrYAMLFile[TestData](context.Background(), server.URL+"/config.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if !result.Secure {
			t.Error("expected secure to be true")
		}
	})

	t.Run("url_returns_404", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("Not Found"))
		}))
		defer server.Close()

		_, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/missing.json")
		if err == nil {
			t.Fatal("expected error for 404 response")
		}

		var rfc9457Err *httperror.HTTPError
		if !errors.As(err, &rfc9457Err) {
			t.Fatalf("expected httperror.HTTPError, got: %T", err)
		}

		if rfc9457Err.Status != http.StatusNotFound {
			t.Errorf("expected status 404, got: %d", rfc9457Err.Status)
		}
	})

	t.Run("url_returns_500", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("Internal Server Error"))
		}))
		defer server.Close()

		_, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/error.json")
		if err == nil {
			t.Fatal("expected error for 500 response")
		}

		var rfc9457Err *httperror.HTTPError
		if !errors.As(err, &rfc9457Err) {
			t.Fatalf("expected httperror.HTTPError, got: %T", err)
		}

		if rfc9457Err.Status != http.StatusInternalServerError {
			t.Errorf("expected status 500, got: %d", rfc9457Err.Status)
		}
	})

	t.Run("url_returns_empty_body", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			// No body written
		}))
		defer server.Close()

		_, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/empty.json")
		if err == nil {
			t.Fatal("expected error for empty body")
		}
	})

	t.Run("url_returns_invalid_json", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{invalid json}`))
		}))
		defer server.Close()

		result, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/invalid.json")
		if err == nil {
			t.Fatal("expected error for invalid JSON")
		}

		if result != nil {
			t.Errorf("expected nil result on error, got: %v", result)
		}
	})

	t.Run("url_returns_invalid_yaml", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/x-yaml")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("invalid:\n  - yaml\n  structure:\n    - broken"))
		}))
		defer server.Close()

		type SimpleStruct struct {
			Name string `yaml:"name"`
		}

		_, err := ReadJSONOrYAMLFile[SimpleStruct](context.Background(), server.URL+"/invalid.yaml")
		// Should not error on parsing, but result might be empty
		if err != nil {
			// This is acceptable - YAML parser might reject it
			t.Logf("YAML parsing error (acceptable): %v", err)
		}
	})

	t.Run("url_with_complex_json_structure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{
				"users": [
					{"name": "Alice", "age": 30},
					{"name": "Bob", "age": 25}
				],
				"metadata": {
					"version": "1.0",
					"timestamp": "2024-01-01T00:00:00Z"
				}
			}`))
		}))
		defer server.Close()

		type User struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		}

		type Metadata struct {
			Version   string `json:"version"`
			Timestamp string `json:"timestamp"`
		}

		type Config struct {
			Users    []User   `json:"users"`
			Metadata Metadata `json:"metadata"`
		}

		result, err := ReadJSONOrYAMLFile[Config](context.Background(), server.URL+"/config.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if len(result.Users) != 2 {
			t.Errorf("expected 2 users, got: %d", len(result.Users))
		}

		if result.Users[0].Name != "Alice" {
			t.Errorf("expected first user name 'Alice', got: %s", result.Users[0].Name)
		}

		if result.Metadata.Version != "1.0" {
			t.Errorf("expected version '1.0', got: %s", result.Metadata.Version)
		}
	})

	t.Run("url_with_complex_yaml_structure", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/x-yaml")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`
database:
  host: localhost
  port: 5432
  credentials:
    username: admin
    password: secret
features:
  - name: feature1
    enabled: true
  - name: feature2
    enabled: false
`))
		}))
		defer server.Close()

		type Credentials struct {
			Username string `yaml:"username"`
			Password string `yaml:"password"`
		}

		type Database struct {
			Host        string      `yaml:"host"`
			Port        int         `yaml:"port"`
			Credentials Credentials `yaml:"credentials"`
		}

		type Feature struct {
			Name    string `yaml:"name"`
			Enabled bool   `yaml:"enabled"`
		}

		type Config struct {
			Database Database  `yaml:"database"`
			Features []Feature `yaml:"features"`
		}

		result, err := ReadJSONOrYAMLFile[Config](context.Background(), server.URL+"/config.yaml")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if result.Database.Host != "localhost" {
			t.Errorf("expected host 'localhost', got: %s", result.Database.Host)
		}

		if result.Database.Port != 5432 {
			t.Errorf("expected port 5432, got: %d", result.Database.Port)
		}

		if len(result.Features) != 2 {
			t.Errorf("expected 2 features, got: %d", len(result.Features))
		}

		if result.Features[0].Name != "feature1" || !result.Features[0].Enabled {
			t.Error("expected feature1 to be enabled")
		}
	})

	t.Run("url_with_query_parameters", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status": "ok"}`))
		}))
		defer server.Close()

		// The extension is taken from the URL path, without the query and fragment.
		result, err := ReadJSONOrYAMLFile[map[string]string](
			context.Background(),
			server.URL+"/config.json?version=v1#top",
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if (*result)["status"] != "ok" {
			t.Errorf("expected status ok, got: %v", *result)
		}
	})

	t.Run("url_with_query_parameters_unsupported_extension", func(t *testing.T) {
		_, err := ReadJSONOrYAMLFile[map[string]string](
			context.Background(),
			"https://example.com/config.txt?format=.json",
			DownloadFileWithHTTPClient(&staticDoer{body: `{"status": "ok"}`}),
		)
		if !errors.Is(err, errUnsupportedFilePathExtension) {
			t.Fatalf("expected unsupported extension error, got: %v", err)
		}
	})

	t.Run("url_with_special_characters_in_path", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"path": "special"}`))
		}))
		defer server.Close()

		type Response struct {
			Path string `json:"path"`
		}

		result, err := ReadJSONOrYAMLFile[Response](context.Background(), server.URL+"/path/to/config.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if result.Path != "special" {
			t.Errorf("expected path 'special', got: %s", result.Path)
		}
	})

	t.Run("url_returns_401_unauthorized", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("Unauthorized"))
		}))
		defer server.Close()

		_, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/secure.json")
		if err == nil {
			t.Fatal("expected error for 401 response")
		}

		var rfc9457Err *httperror.HTTPError
		if !errors.As(err, &rfc9457Err) {
			t.Fatalf("expected httperror.HTTPError, got: %T", err)
		}

		if rfc9457Err.Status != http.StatusUnauthorized {
			t.Errorf("expected status 401, got: %d", rfc9457Err.Status)
		}
	})

	t.Run("url_returns_403_forbidden", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("Forbidden"))
		}))
		defer server.Close()

		_, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/forbidden.json")
		if err == nil {
			t.Fatal("expected error for 403 response")
		}

		var rfc9457Err *httperror.HTTPError
		if !errors.As(err, &rfc9457Err) {
			t.Fatalf("expected httperror.HTTPError, got: %T", err)
		}

		if rfc9457Err.Status != http.StatusForbidden {
			t.Errorf("expected status 403, got: %d", rfc9457Err.Status)
		}
	})

	t.Run("url_returns_503_service_unavailable", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("Service Unavailable"))
		}))
		defer server.Close()

		_, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/unavailable.json")
		if err == nil {
			t.Fatal("expected error for 503 response")
		}

		var rfc9457Err *httperror.HTTPError
		if !errors.As(err, &rfc9457Err) {
			t.Fatalf("expected httperror.HTTPError, got: %T", err)
		}

		if rfc9457Err.Status != http.StatusServiceUnavailable {
			t.Errorf("expected status 503, got: %d", rfc9457Err.Status)
		}
	})

	t.Run("url_with_redirect", func(t *testing.T) {
		finalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"redirected": true}`))
		}))
		defer finalServer.Close()

		redirectServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, finalServer.URL+"/config.json", http.StatusMovedPermanently)
		}))
		defer redirectServer.Close()

		type Response struct {
			Redirected bool `json:"redirected"`
		}

		result, err := ReadJSONOrYAMLFile[Response](context.Background(), redirectServer.URL+"/redirect.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if !result.Redirected {
			t.Error("expected redirected to be true")
		}
	})

	t.Run("invalid_url_scheme", func(t *testing.T) {
		// ftp:// is not supported, should fall back to file path
		_, err := ReadJSONOrYAMLFile[map[string]string](context.Background(), "ftp://example.com/config.json")
		// This should fail as a file path
		if err == nil {
			t.Fatal("expected error for unsupported URL scheme")
		}
	})

	t.Run("url_with_whitespace", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"trimmed": true}`))
		}))
		defer server.Close()

		type Response struct {
			Trimmed bool `json:"trimmed"`
		}

		// URL with leading/trailing whitespace should be trimmed
		result, err := ReadJSONOrYAMLFile[Response](context.Background(), "  "+server.URL+"/config.json  ")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		if !result.Trimmed {
			t.Error("expected trimmed to be true")
		}
	})
}

func TestReadMultiFromJSONOrYAMLFile(t *testing.T) {
	t.Run("read_multi_json", func(t *testing.T) {
		results, err := ReadMultiFromJSONOrYAMLFile[map[string]string](context.Background(), "testdata/multi_config.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := []map[string]string{{"foo": "bar"}, {"foo": "baz"}, {"foo": "qux"}}
		if !reflect.DeepEqual(results, expected) {
			t.Fatalf("expected %v, got: %v", expected, results)
		}
	})

	t.Run("read_multi_yaml", func(t *testing.T) {
		results, err := ReadMultiFromJSONOrYAMLFile[map[string]string](context.Background(), "testdata/multi_config.yaml")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := []map[string]string{{"foo": "bar"}, {"foo": "baz"}, {"foo": "qux"}}
		if !reflect.DeepEqual(results, expected) {
			t.Fatalf("expected %v, got: %v", expected, results)
		}
	})

	t.Run("read_single_json_as_multi", func(t *testing.T) {
		results, err := ReadMultiFromJSONOrYAMLFile[map[string]string](context.Background(), "testdata/config.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := []map[string]string{{"foo": "baz"}}
		if !reflect.DeepEqual(results, expected) {
			t.Fatalf("expected %v, got: %v", expected, results)
		}
	})

	t.Run("read_single_yaml_as_multi", func(t *testing.T) {
		results, err := ReadMultiFromJSONOrYAMLFile[map[string]string](context.Background(), "testdata/config.yaml")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := []map[string]string{{"foo": "bar"}}
		if !reflect.DeepEqual(results, expected) {
			t.Fatalf("expected %v, got: %v", expected, results)
		}
	})

	t.Run("path_required", func(t *testing.T) {
		_, err := ReadMultiFromJSONOrYAMLFile[string](context.Background(), "")
		if !errors.Is(err, errFilePathRequired) {
			t.Fatalf("expected error: %s, got: %s", errFilePathRequired, err)
		}
	})

	t.Run("file_not_found", func(t *testing.T) {
		_, err := ReadMultiFromJSONOrYAMLFile[string](context.Background(), "testdata/not-found.json")
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected error: %s, got: %s", os.ErrNotExist, err)
		}

		_, err = ReadMultiFromJSONOrYAMLFile[string](context.Background(), "testdata/not-found.yaml")
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected error: %s, got: %s", os.ErrNotExist, err)
		}
	})

	t.Run("unsupported_extension", func(t *testing.T) {
		_, err := ReadMultiFromJSONOrYAMLFile[string](context.Background(), "testdata/config.txt")
		if !errors.Is(err, errUnsupportedFilePathExtension) {
			t.Fatalf("expected error: %s, got: %s", errUnsupportedFilePathExtension, err)
		}
	})

	t.Run("invalid_json", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{invalid}`))
		}))
		defer server.Close()

		_, err := ReadMultiFromJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/data.json")
		if err == nil {
			t.Fatal("expected error for invalid JSON")
		}
	})

	t.Run("read_multi_json_from_url", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{\"foo\":\"bar\"}\n{\"foo\":\"baz\"}\n"))
		}))
		defer server.Close()

		results, err := ReadMultiFromJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/data.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := []map[string]string{{"foo": "bar"}, {"foo": "baz"}}
		if !reflect.DeepEqual(results, expected) {
			t.Fatalf("expected %v, got: %v", expected, results)
		}
	})

	t.Run("read_multi_yaml_from_url", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("foo: bar\n---\nfoo: baz\n"))
		}))
		defer server.Close()

		results, err := ReadMultiFromJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/data.yaml")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}

		expected := []map[string]string{{"foo": "bar"}, {"foo": "baz"}}
		if !reflect.DeepEqual(results, expected) {
			t.Fatalf("expected %v, got: %v", expected, results)
		}
	})

	t.Run("url_returns_error_status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		_, err := ReadMultiFromJSONOrYAMLFile[map[string]string](context.Background(), server.URL+"/missing.json")
		if err == nil {
			t.Fatal("expected error for non-200 response")
		}

		var rfc9457Err *httperror.HTTPError
		if !errors.As(err, &rfc9457Err) {
			t.Fatalf("expected httperror.HTTPError, got: %T", err)
		}

		if rfc9457Err.Status != http.StatusNotFound {
			t.Errorf("expected status 404, got: %d", rfc9457Err.Status)
		}
	})
}

func TestFileReaderFromPath(t *testing.T) {
	t.Run("read_from_local_file", func(t *testing.T) {
		reader, _, err := FileReaderFromPath(context.Background(), "testdata/config.json")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()

		if reader == nil {
			t.Fatal("expected non-nil reader")
		}
	})

	t.Run("read_from_http_url", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("test content"))
		}))
		defer server.Close()

		reader, _, err := FileReaderFromPath(context.Background(), server.URL+"/test.txt")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()

		if reader == nil {
			t.Fatal("expected non-nil reader")
		}
	})

	t.Run("read_from_https_url", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("secure content"))
		}))
		defer server.Close()

		// Use the test server's client
		originalClient := http.DefaultClient
		http.DefaultClient = server.Client()
		defer func() { http.DefaultClient = originalClient }()

		reader, _, err := FileReaderFromPath(context.Background(), server.URL+"/secure.txt")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()

		if reader == nil {
			t.Fatal("expected non-nil reader")
		}
	})

	t.Run("empty_path", func(t *testing.T) {
		_, _, err := FileReaderFromPath(context.Background(), "")
		if !errors.Is(err, errFilePathRequired) {
			t.Fatalf("expected error: %s, got: %s", errFilePathRequired, err)
		}
	})

	t.Run("whitespace_only_path", func(t *testing.T) {
		_, _, err := FileReaderFromPath(context.Background(), "   ")
		if !errors.Is(err, errFilePathRequired) {
			t.Fatalf("expected error: %s, got: %s", errFilePathRequired, err)
		}
	})

	t.Run("file_not_found", func(t *testing.T) {
		_, _, err := FileReaderFromPath(context.Background(), "testdata/nonexistent.txt")
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected error: %s, got: %s", os.ErrNotExist, err)
		}
	})

	t.Run("url_returns_404", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		_, _, err := FileReaderFromPath(context.Background(), server.URL+"/missing.txt")
		if err == nil {
			t.Fatal("expected error for 404 response")
		}

		var rfc9457Err *httperror.HTTPError
		if !errors.As(err, &rfc9457Err) {
			t.Fatalf("expected httperror.HTTPError, got: %T", err)
		}
	})

	t.Run("url_with_uppercase_scheme", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("content"))
		}))
		defer server.Close()

		// Replace http:// with HTTP://
		upperURL := "HTTP" + server.URL[4:]

		reader, _, err := FileReaderFromPath(context.Background(), upperURL)
		if err != nil {
			t.Fatalf("expected nil error for uppercase scheme, got: %s", err)
		}
		defer reader.Close()

		if reader == nil {
			t.Fatal("expected non-nil reader")
		}
	})

	t.Run("url_with_mixed_case_scheme", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("content"))
		}))
		defer server.Close()

		// Replace http:// with HtTp://
		mixedURL := "HtTp" + server.URL[4:]

		reader, _, err := FileReaderFromPath(context.Background(), mixedURL)
		if err != nil {
			t.Fatalf("expected nil error for mixed case scheme, got: %s", err)
		}
		defer reader.Close()

		if reader == nil {
			t.Fatal("expected non-nil reader")
		}
	})

	t.Run("path_traversal_cleaned", func(t *testing.T) {
		// Test that filepath.Clean is applied
		_, _, err := FileReaderFromPath(context.Background(), "testdata/../testdata/config.json")
		if !errors.Is(err, errInvalidFilePath) {
			t.Fatalf("expected error for traversal path, got: %s", err)
		}
	})
}

func TestFileReaderFromPath_IncludeExcludePaths(t *testing.T) {
	testdataPath, err := filepath.Abs("testdata/*")
	if err != nil {
		panic(err)
	}

	testJSONPath, err := filepath.Abs("testdata/*.json")
	if err != nil {
		panic(err)
	}

	testYAMLPath, err := filepath.Abs("testdata/*.yaml")
	if err != nil {
		panic(err)
	}

	t.Run("local_include_path_allowed", func(t *testing.T) {
		reader, _, err := FileReaderFromPath(
			context.Background(),
			"testdata/config.json",
			DownloadFileIncludingPaths([]string{testJSONPath}),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()
	})

	t.Run("local_include_path_blocked", func(t *testing.T) {
		_, _, err = FileReaderFromPath(
			context.Background(),
			"testdata/config.json",
			DownloadFileIncludingPaths([]string{testYAMLPath}),
		)
		if !errors.Is(err, errDisallowedFilePath) {
			t.Fatalf("expected errDisallowedFilePath, got: %v", err)
		}
	})

	t.Run("local_exclude_path_blocked", func(t *testing.T) {
		_, _, err := FileReaderFromPath(
			context.Background(),
			"testdata/config.json",
			DownloadFileExcludingPaths([]string{testJSONPath}),
		)
		if !errors.Is(err, errDisallowedFilePath) {
			t.Fatalf("expected errDisallowedFilePath, got: %v", err)
		}
	})

	t.Run("local_exclude_path_allowed", func(t *testing.T) {
		reader, _, err := FileReaderFromPath(
			context.Background(),
			"testdata/config.json",
			DownloadFileExcludingPaths([]string{testYAMLPath}),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()
	})

	t.Run("local_include_and_exclude_combined", func(t *testing.T) {
		// included by pattern, but also excluded — exclude wins
		_, _, err := FileReaderFromPath(
			context.Background(),
			"testdata/config.json",
			DownloadFileIncludingPaths([]string{testdataPath}),
			DownloadFileExcludingPaths([]string{testJSONPath}),
		)
		if !errors.Is(err, errDisallowedFilePath) {
			t.Fatalf("expected errDisallowedFilePath, got: %v", err)
		}
	})

	t.Run("local_no_include_no_exclude_allows_all", func(t *testing.T) {
		reader, _, err := FileReaderFromPath(context.Background(), "testdata/config.yaml")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()
	})

	t.Run("url_include_path_allowed", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true}`))
		}))
		defer server.Close()

		reader, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/data/config.json",
			DownloadFileIncludingPaths([]string{"/data/*.json"}),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()
	})

	t.Run("url_include_path_blocked", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true}`))
		}))
		defer server.Close()

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/data/config.json",
			DownloadFileIncludingPaths([]string{"/other/*.json"}),
		)
		if !errors.Is(err, errDisallowedFilePath) {
			t.Fatalf("expected errDisallowedFilePath, got: %v", err)
		}
	})

	t.Run("url_exclude_path_blocked", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true}`))
		}))
		defer server.Close()

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/data/config.json",
			DownloadFileExcludingPaths([]string{"/data/*.json"}),
		)
		if !errors.Is(err, errDisallowedFilePath) {
			t.Fatalf("expected errDisallowedFilePath, got: %v", err)
		}
	})
}

// staticDoer responds every request with status 200 and the body, without a content length.
type staticDoer struct {
	body  string
	calls int
}

func (d *staticDoer) Do(req *http.Request) (*http.Response, error) {
	d.calls++

	return &http.Response{
		StatusCode:    http.StatusOK,
		ContentLength: -1,
		Body:          io.NopCloser(strings.NewReader(d.body)),
		Request:       req,
	}, nil
}

func newRedirectServer(t *testing.T, location string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/config.json" {
			http.Redirect(w, r, location, http.StatusFound)

			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "ok"}`))
	}))
	t.Cleanup(server.Close)

	return server
}

func TestFileReaderFromPath_Redirects(t *testing.T) {
	t.Run("redirect_to_disallowed_host", func(t *testing.T) {
		server := newRedirectServer(t, "http://internal.example.com/config.json")

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/config.json",
			DownloadFileWithHTTPClient(&http.Client{}),
			DownloadFileWithAllowedHosts([]string{"127.0.0.1"}),
		)
		if err == nil || !strings.Contains(err.Error(), "Hostname is not allowed") {
			t.Fatalf("expected host not allowed error, got: %v", err)
		}
	})

	t.Run("redirect_to_blocked_host", func(t *testing.T) {
		server := newRedirectServer(t, "http://metadata.google.internal/config.json")

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/config.json",
			DownloadFileWithBlockedHosts([]string{"*.internal"}),
		)
		if err == nil || !strings.Contains(err.Error(), "Hostname is blocked") {
			t.Fatalf("expected host blocked error, got: %v", err)
		}
	})

	t.Run("redirect_to_excluded_path", func(t *testing.T) {
		server := newRedirectServer(t, "/secret.json")

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/config.json",
			DownloadFileExcludingPaths([]string{"/secret.json"}),
		)
		if !errors.Is(err, errDisallowedFilePath) {
			t.Fatalf("expected disallowed file path error, got: %v", err)
		}
	})

	t.Run("redirect_to_blocked_ip", func(t *testing.T) {
		server := newRedirectServer(t, "http://169.254.169.254/latest/meta-data.json")
		_, subnet, _ := net.ParseCIDR("127.0.0.1/32")

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/config.json",
			DownloadFileWithValidateIPOptions(ValidateIPOptions{
				PublicIPOnly:    true,
				AllowedIPRanges: []*net.IPNet{subnet},
			}),
		)
		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}
	})

	t.Run("allowed_redirect", func(t *testing.T) {
		server := newRedirectServer(t, "/other.json")

		result, err := ReadJSONOrYAMLFile[map[string]string](
			context.Background(),
			server.URL+"/config.json",
			DownloadFileWithAllowedHosts([]string{"127.0.0.1"}),
			DownloadFileIncludingPaths([]string{"/*.json"}),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		if (*result)["status"] != "ok" {
			t.Errorf("expected status ok, got: %v", *result)
		}
	})

	t.Run("chains_existing_check_redirect", func(t *testing.T) {
		server := newRedirectServer(t, "/other.json")
		errNoRedirect := errors.New("no redirect")
		client := &http.Client{
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return errNoRedirect
			},
		}

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/config.json",
			DownloadFileWithHTTPClient(client),
			DownloadFileWithAllowedHosts([]string{"127.0.0.1"}),
		)
		if !errors.Is(err, errNoRedirect) {
			t.Fatalf("expected the existing CheckRedirect error, got: %v", err)
		}
	})

	t.Run("too_many_redirects", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, r.URL.Path, http.StatusFound)
		}))
		defer server.Close()

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/config.json",
			DownloadFileWithAllowedHosts([]string{"127.0.0.1"}),
		)
		if !errors.Is(err, errTooManyRedirects) {
			t.Fatalf("expected too many redirects error, got: %v", err)
		}
	})
}

func TestFileReaderFromPath_ValidateIPOptions(t *testing.T) {
	t.Run("blocked_ip_before_request", func(t *testing.T) {
		client := &mockDoer{}

		_, _, err := FileReaderFromPath(
			context.Background(),
			"http://127.0.0.1/config.json",
			DownloadFileWithHTTPClient(client),
			DownloadFileWithValidateIPOptions(ValidateIPOptions{PublicIPOnly: true}),
		)
		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}

		if client.calls != 0 {
			t.Fatalf("expected no HTTP request, got %d", client.calls)
		}
	})

	t.Run("custom_lookup_ip", func(t *testing.T) {
		client := &mockDoer{}

		_, _, err := FileReaderFromPath(
			context.Background(),
			"https://rebind.example.com/config.json",
			DownloadFileWithHTTPClient(client),
			DownloadFileWithValidateIPOptions(ValidateIPOptions{
				PublicIPOnly: true,
				LookupIP: func(_ context.Context, _ string) ([]net.IP, error) {
					return []net.IP{net.ParseIP("10.0.0.1")}, nil
				},
			}),
		)
		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}

		if client.calls != 0 {
			t.Fatalf("expected no HTTP request, got %d", client.calls)
		}
	})

	t.Run("public_ip_passes", func(t *testing.T) {
		client := &staticDoer{body: `{"status": "ok"}`}

		result, err := ReadJSONOrYAMLFile[map[string]string](
			context.Background(),
			"https://public.example.com/config.json",
			DownloadFileWithHTTPClient(client),
			DownloadFileWithValidateIPOptions(ValidateIPOptions{
				PublicIPOnly: true,
				LookupIP: func(_ context.Context, _ string) ([]net.IP, error) {
					return []net.IP{net.ParseIP("8.8.8.8")}, nil
				},
			}),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		if (*result)["status"] != "ok" || client.calls != 1 {
			t.Errorf(
				"expected status ok with 1 request, got: %v, %d requests",
				*result,
				client.calls,
			)
		}
	})
}

func TestFileReaderFromPath_MaxSize(t *testing.T) {
	body := `{"status": "ok"}`

	t.Run("content_length_exceeds_max_size", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		defer server.Close()

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/config.json",
			DownloadFileWithMaxSize(int64(len(body)-1)),
		)
		if !errors.Is(err, ErrFileTooLarge) {
			t.Fatalf("expected ErrFileTooLarge, got: %v", err)
		}
	})

	t.Run("streamed_body_exceeds_max_size", func(t *testing.T) {
		_, err := ReadJSONOrYAMLFile[map[string]string](
			context.Background(),
			"https://example.com/config.json",
			DownloadFileWithHTTPClient(&staticDoer{body: body}),
			DownloadFileWithMaxSize(int64(len(body)-1)),
		)
		if !errors.Is(err, ErrFileTooLarge) {
			t.Fatalf("expected ErrFileTooLarge, got: %v", err)
		}
	})

	t.Run("body_equals_max_size", func(t *testing.T) {
		reader, _, err := FileReaderFromPath(
			context.Background(),
			"https://example.com/config.json",
			DownloadFileWithHTTPClient(&staticDoer{body: body}),
			DownloadFileWithMaxSize(int64(len(body))),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}
		defer reader.Close()

		content, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		if string(content) != body {
			t.Errorf("expected %q, got %q", body, content)
		}
	})

	t.Run("local_file_exceeds_max_size", func(t *testing.T) {
		reader, _, err := FileReaderFromPath(
			context.Background(),
			"testdata/config.json",
			DownloadFileWithMaxSize(5),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}
		defer reader.Close()

		content, err := io.ReadAll(reader)
		if !errors.Is(err, ErrFileTooLarge) {
			t.Fatalf("expected ErrFileTooLarge, got: %v", err)
		}

		if len(content) != 5 {
			t.Errorf("expected 5 bytes read before the error, got %d", len(content))
		}
	})

	t.Run("zero_means_no_limit", func(t *testing.T) {
		_, err := ReadJSONOrYAMLFile[map[string]string](
			context.Background(),
			"https://example.com/config.json",
			DownloadFileWithHTTPClient(&staticDoer{body: body}),
			DownloadFileWithMaxSize(0),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}
	})
}

func TestMaxSizeReadCloser(t *testing.T) {
	reader := limitReadCloser(io.NopCloser(strings.NewReader("abcdef")), 4)

	buf := make([]byte, 2)

	n, err := reader.Read(buf)
	if n != 2 || err != nil {
		t.Fatalf("expected 2 bytes and nil error, got %d, %v", n, err)
	}

	buf = make([]byte, 10)

	n, err = reader.Read(buf)
	if n != 2 || !errors.Is(err, ErrFileTooLarge) || string(buf[:n]) != "cd" {
		t.Fatalf("expected 2 bytes and ErrFileTooLarge, got %d, %q, %v", n, buf[:n], err)
	}

	n, err = reader.Read(buf)
	if n != 0 || !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected the error to persist, got %d, %v", n, err)
	}

	n, err = reader.Read(nil)
	if n != 0 || !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected the error to persist for empty reads, got %d, %v", n, err)
	}
}

// mockDoer counts requests and fails each one, to assert that no request is sent.
type mockDoer struct {
	calls int
}

func (m *mockDoer) Do(_ *http.Request) (*http.Response, error) {
	m.calls++

	return nil, errors.New("unexpected HTTP request")
}

func TestFileReaderFromPath_AllowedBlockedHosts(t *testing.T) {
	t.Run("allowed_host_passes", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("content"))
		}))
		defer server.Close()

		reader, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/test.txt",
			DownloadFileWithAllowedHosts([]string{"127.0.0.1"}),
		)
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()
	})

	t.Run("allowed_host_blocked_when_not_matching", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("content"))
		}))
		defer server.Close()

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/test.txt",
			DownloadFileWithAllowedHosts([]string{"example.com"}),
		)
		if err == nil {
			t.Fatal("expected error when host not in allowed list")
		}
	})

	t.Run("blocked_host_rejected", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("content"))
		}))
		defer server.Close()

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/test.txt",
			DownloadFileWithBlockedHosts([]string{"127.0.0.1"}),
		)
		if err == nil {
			t.Fatal("expected error when host is blocked")
		}
	})

	t.Run("no_host_filter_allows_all", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("content"))
		}))
		defer server.Close()

		reader, _, err := FileReaderFromPath(context.Background(), server.URL+"/test.txt")
		if err != nil {
			t.Fatalf("expected nil error, got: %s", err)
		}
		defer reader.Close()
	})

	t.Run("blocked_host_takes_precedence_over_allowed", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("content"))
		}))
		defer server.Close()

		_, _, err := FileReaderFromPath(
			context.Background(),
			server.URL+"/test.txt",
			DownloadFileWithAllowedHosts([]string{"127.0.0.1"}),
			DownloadFileWithBlockedHosts([]string{"127.0.0.1"}),
		)
		if err == nil {
			t.Fatal("expected error: blocked host should take precedence")
		}
	})

	t.Run("allowed_host_rejects_substring_match", func(t *testing.T) {
		client := &mockDoer{}

		_, _, err := FileReaderFromPath(
			context.Background(),
			"https://example.com.evil.net/config.json",
			DownloadFileWithHTTPClient(client),
			DownloadFileWithAllowedHosts([]string{"example.com"}),
		)
		if err == nil || !strings.Contains(err.Error(), "Hostname is not allowed") {
			t.Fatalf("expected host not allowed error, got: %v", err)
		}

		if client.calls != 0 {
			t.Fatalf("expected no HTTP request, got %d", client.calls)
		}
	})

	t.Run("host_filter_only_applies_to_urls_not_local_paths", func(t *testing.T) {
		// AllowedHosts / BlockedHosts should not affect local file reads
		reader, _, err := FileReaderFromPath(
			context.Background(),
			"testdata/config.json",
			DownloadFileWithAllowedHosts([]string{"example.com"}),
		)
		if err != nil {
			t.Fatalf("expected nil error for local file, got: %s", err)
		}
		defer reader.Close()
	})
}
