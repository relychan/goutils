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

// Fuzz tests for the parsers and validators of untrusted input.
// Run one with: go test -run '^$' -fuzz '^FuzzParseDuration$' -fuzztime 30s .
// Without -fuzz, `go test` runs each target with its seed corpus only.

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/pb33f/go-yaml"
)

func FuzzParseDuration(f *testing.F) {
	for _, seed := range []string{
		"0", "", "1ms", "1s", "1m", "1h", "1d", "1w", "1y", "1y2w3d4h5m6s7ms",
		"2h1d", "1x", "-1h", "99999999999999999999s", "106751d23h47m16s854ms", "1h ",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		d, err := ParseDuration(input)
		if err != nil {
			return
		}

		if d < 0 {
			t.Fatalf("ParseDuration(%q) returned a negative duration %d", input, d)
		}

		// The string form must parse back to the same duration.
		str := d.String()

		parsed, err := ParseDuration(str)
		if err != nil {
			t.Fatalf("ParseDuration(%q) of String() of %q failed: %v", str, input, err)
		}

		if parsed != d {
			t.Fatalf("round trip of %q: %d -> %q -> %d", input, d, str, parsed)
		}
	})
}

func FuzzValidateDurationRFC3339(f *testing.F) {
	for _, seed := range []string{"P1D", "PT1H", "P1Y2M3W4DT5H6M7S", "P", "PT", "P1DT", "P1H", "PT1D", "P1M1Y"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		err := ValidateDurationRFC3339(input)
		if err == nil && (!strings.HasPrefix(input, "P") || len(input) < 3) {
			t.Fatalf("ValidateDurationRFC3339(%q) accepted an invalid duration", input)
		}
	})
}

func FuzzParseAbsoluteURL(f *testing.F) {
	for _, seed := range []string{
		"https://example.com", "http://example.com:8080/a/b?c=d#e", "https://[::1]:443/",
		"https://user:pass@example.com/", "ftp://example.com/../a", "https://example.com//a",
		"https://exa mple.com/", "https://[fe80::1%25eth0]/", "https://example.com/a/./b",
		"https://example.com/%2e%2e/", "://example.com", "https:///a", "mailto:a@b.c",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		u, err := ParseAbsoluteURL(input)
		if err != nil {
			return
		}

		if u.Scheme == "" || u.Host == "" || u.Hostname() == "" {
			t.Fatalf("ParseAbsoluteURL(%q) returned a URL without scheme or host: %#v", input, u)
		}

		if u.Path != "" && u.Path[0] != '/' {
			t.Fatalf("ParseAbsoluteURL(%q) returned a relative path %q", input, u.Path)
		}

		if verr := ValidateURLPath(u.Path); verr != nil {
			t.Fatalf("ParseAbsoluteURL(%q) returned an invalid path %q: %v", input, u.Path, verr)
		}

		_, _ = ParseAbsoluteHTTPURL(input)
		_, _ = ParseAbsoluteURI(input)
		_ = ValidateAbsoluteURI(input)
		_ = ValidateAbsoluteURL(input)
	})
}

func FuzzParseURL(f *testing.F) {
	for _, seed := range []string{
		"", "/", "/a/b", "?a=b", "#frag", "/a?b=c#d", "a/b", "//example.com/a",
		"/../a", "/a//b", "/*", "https://example.com/a", "/a\x00b",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		_, _ = ParseURL(input)
		_, _ = ParseHTTPURL(input)

		u, err := ParseRelativeURI(input)
		if err == nil && u.Host != "" {
			t.Fatalf("ParseRelativeURI(%q) returned a URL with host %q", input, u.Host)
		}

		_, _ = ParseFilePathOrURL(input)
		_, _ = ParseFilePathOrHTTPURL(input)
	})
}

func FuzzAppendURL(f *testing.F) {
	f.Add("https://example.com/api", "/v1/users?limit=10#top")
	f.Add("https://example.com/", "v1")
	f.Add("https://example.com/?a=b", "?c=d")
	f.Add("https://example.com", "/../secret")
	f.Add("https://example.com", "https://evil.com/a")

	f.Fuzz(func(t *testing.T, base string, input string) {
		u, err := url.Parse(base)
		if err != nil {
			return
		}

		host := u.Host

		err = AppendURL(u, input)
		if err != nil {
			return
		}

		if u.Host != host {
			t.Fatalf("AppendURL(%q, %q) changed the host from %q to %q", base, input, host, u.Host)
		}
	})
}

func FuzzValidateURLPath(f *testing.F) {
	for _, seed := range []string{"", "/", "/a/b", "a/b", "/a//b", "/../a", "/a/..", "/./a", "/*", "/a\tb", "http://a/b", "/..."} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if ValidateURLPath(input) != nil {
			return
		}

		for segment := range strings.SplitSeq(input, "/") {
			if segment == "." || segment == ".." || segment == "*" {
				t.Fatalf("ValidateURLPath(%q) accepted the segment %q", input, segment)
			}
		}

		if StringContainsCTLByte(input) {
			t.Fatalf("ValidateURLPath(%q) accepted a control character", input)
		}
	})
}

func FuzzHostRules(f *testing.F) {
	for _, seed := range []string{
		"example.com", "EXAMPLE.COM", "example.com.", "example.com:8443", "api.example.com",
		"example.com.evil.net", "evilexample.com", "examplexcom", "[::1]", "[2606:4700::1]:443",
		"127.0.0.1", "[fe80::1%25eth0]",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, host string) {
		u := &url.URL{Scheme: "https", Host: host}

		hostname := u.Hostname()
		normalized := strings.ToLower(strings.TrimSuffix(hostname, "."))

		err := ValidateURLWithOptions(context.Background(), u, &ValidateHTTPURLOptions{
			AllowedHosts: []string{"example.com"},
		})
		if err == nil && normalized != "example.com" {
			t.Fatalf("allowed host example.com accepted the host %q", host)
		}

		err = ValidateURLWithOptions(context.Background(), u, &ValidateHTTPURLOptions{
			AllowedHosts: []string{"*.example.com"},
		})
		if err == nil && !strings.HasSuffix(normalized, ".example.com") {
			t.Fatalf("allowed host *.example.com accepted the host %q", host)
		}

		err = ValidateURLWithOptions(context.Background(), u, &ValidateHTTPURLOptions{
			BlockedHosts: []string{"example.com"},
		})
		if err == nil && normalized == "example.com" {
			t.Fatalf("blocked host example.com did not block the host %q", host)
		}
	})
}

func FuzzIsPublicIP(f *testing.F) {
	for _, seed := range []string{
		"8.8.8.8", "127.0.0.1", "10.0.0.1", "100.64.0.1", "::1", "::ffff:127.0.0.1",
		"64:ff9b::7f00:1", "64:ff9b::808:808", "2002:7f00:1::", "2606:4700::1111", "fe80::1",
	} {
		f.Add(netip.MustParseAddr(seed).AsSlice())
	}

	f.Fuzz(func(t *testing.T, ipBytes []byte) {
		addr, ok := netip.AddrFromSlice(ipBytes)
		if !ok {
			return
		}

		err := ValidateIP(net.IP(ipBytes), ValidateIPOptions{PublicIPOnly: true})
		if err == nil && !isPublicIP(addr) {
			t.Fatalf("ValidateIP accepted %s, which isPublicIP rejects", addr)
		}

		if !isPublicIP(addr) {
			return
		}

		unmapped := addr.Unmap()
		if unmapped.IsPrivate() || unmapped.IsLoopback() || unmapped.IsLinkLocalUnicast() ||
			unmapped.IsMulticast() || unmapped.IsUnspecified() {
			t.Fatalf("isPublicIP accepted the non-public address %s", addr)
		}

		// An address and its IPv4-mapped form must have the same result.
		if unmapped.Is4() {
			mapped := netip.AddrFrom16(unmapped.As16())
			if !isPublicIP(mapped) {
				t.Fatalf("isPublicIP accepted %s but rejected %s", unmapped, mapped)
			}
		}
	})
}

func FuzzParseSubnet(f *testing.F) {
	for _, seed := range []string{"10.0.0.0/8", "10.0.0.1", "::1", "2001:db8::/32", "", "/", "1.2.3.4/33", "a.b.c.d"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		subnet, err := ParseSubnet(input)
		if err == nil && subnet == nil {
			t.Fatalf("ParseSubnet(%q) returned nil without an error", input)
		}
	})
}

func FuzzValidateIPV4AndIPV6(f *testing.F) {
	for _, seed := range []string{"127.0.0.1", "256.0.0.1", "1.2.3", "::1", "::ffff:1.2.3.4", "fe80::1%eth0", "1::2::3", ""} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if ValidateIPV4(input) == nil {
			addr, err := netip.ParseAddr(input)
			if err != nil || !addr.Unmap().Is4() {
				t.Fatalf("ValidateIPV4(%q) accepted an invalid IPv4", input)
			}
		}

		if ValidateIPV6(input) == nil {
			addr, err := netip.ParseAddr(input)
			if err != nil || addr.Zone() != "" {
				t.Fatalf("ValidateIPV6(%q) accepted an invalid IPv6", input)
			}
		}
	})
}

func FuzzValidateHostname(f *testing.F) {
	for _, seed := range []string{"example.com", "example.com.", "a-b.c", "-a.com", "a-.com", "a..b", "", ".", strings.Repeat("a", 64) + ".com"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if ValidateHostname(input) != nil {
			return
		}

		hostname := strings.TrimSuffix(input, ".")
		if hostname == "" || len(hostname) > 253 {
			t.Fatalf("ValidateHostname(%q) accepted an invalid length", input)
		}

		for i := range len(hostname) {
			c := hostname[i]
			if c != '-' && c != '.' && !IsDigit(c) && !IsAlphabet(c) {
				t.Fatalf("ValidateHostname(%q) accepted the character %q", input, c)
			}
		}
	})
}

func FuzzValidateEmail(f *testing.F) {
	for _, seed := range []string{
		"a@example.com", "a.b+c@example.com", `"a b"@example.com`, "a@[127.0.0.1]",
		"a@[IPv6:::1]", ".a@example.com", "a..b@example.com", "a@", "@a.com", "a@b@c.com",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if ValidateEmail(input) == nil && !strings.Contains(input, "@") {
			t.Fatalf("ValidateEmail(%q) accepted an email without @", input)
		}
	})
}

func FuzzValidateJSONPointer(f *testing.F) {
	for _, seed := range []string{"", "/", "/a", "/a~0b", "/a~1b", "/~", "/~2", "a", "/a/b/0"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		err := ValidateJSONPointer(input)
		if err == nil {
			if input != "" && input[0] != '/' {
				t.Fatalf("ValidateJSONPointer(%q) accepted a pointer not starting with /", input)
			}

			return
		}

		if err.Code != ErrCodeInvalidJSONPointer {
			t.Fatalf("ValidateJSONPointer(%q) returned the code %q", input, err.Code)
		}
	})
}

func FuzzValidateDateTime(f *testing.F) {
	for _, seed := range []string{
		"2026-12-13", "2026-02-30", "2024-02-29", "2026-13-01", "15:04:05", "15:04:05.999Z",
		"23:59:60Z", "15:04:05+07:00", "2026-12-13T15:04:05Z", "2026-12-13 15:04:05+07:00",
		"2026-12-13t15:04:05z", "2026-12-13T25:00:00Z", "",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if ValidateDate(input) == nil {
			_, err := time.Parse(time.DateOnly, input)
			if err != nil {
				t.Fatalf("ValidateDate(%q) accepted a date that time.Parse rejects: %v", input, err)
			}
		}

		_ = ValidateTime(input)
		_ = ValidateDateTime(input)
	})
}

func FuzzRegexpMatcher(f *testing.F) {
	for _, seed := range []string{"", "a", ".", "^a$", "^a", "a$", "^a.b$", "a.*", "(", "[a-z]+", "^$"} {
		f.Add(seed, "abc")
	}

	f.Fuzz(func(t *testing.T, rule string, input string) {
		matcher, err := NewRegexpMatcher(rule)
		if err != nil {
			return
		}

		_ = matcher.MatchString(input)
		_ = matcher.Match([]byte(input))

		if matcher.MatchString(input) != matcher.Match([]byte(input)) {
			t.Fatalf("rule %q: MatchString and Match disagree on %q", rule, input)
		}
	})
}

func FuzzSlug(f *testing.F) {
	for _, seed := range []string{"abc", "a-b_c", "", "-a", "a b", "UPPER"} {
		f.Add(seed)
	}

	f.Fuzz(func(_ *testing.T, input string) {
		_ = NewSlug(input).Validate()
	})
}

func FuzzGetNodeValueFromYAMLMap(f *testing.F) {
	for _, seed := range []string{
		"foo: bar",
		"base: &b\n  foo: bar\nmap:\n  <<: *b",
		"a: &a\n  b: &b\n    c: 1\nx:\n  <<: [*a, *b]\n  foo: own",
		"1: one\ntrue: yes\nfoo: bar",
		"- a\n- b",
		"",
	} {
		f.Add(seed, "foo")
	}

	f.Fuzz(func(_ *testing.T, input string, key string) {
		var node yaml.Node

		err := yaml.Load([]byte(input), &node)
		if err != nil {
			return
		}

		_, _ = GetNodeValueFromYAMLMap(&node, key)
		_, _ = GetStringValueFromYAMLMap(&node, key)
	})
}

func FuzzMaxSizeReadCloser(f *testing.F) {
	f.Add([]byte("abcdef"), int64(4), uint8(2))
	f.Add([]byte("abc"), int64(3), uint8(1))
	f.Add([]byte(""), int64(1), uint8(8))

	f.Fuzz(func(t *testing.T, content []byte, limit int64, bufSize uint8) {
		if limit <= 0 || bufSize == 0 {
			return
		}

		reader := limitReadCloser(io.NopCloser(strings.NewReader(string(content))), limit)
		buf := make([]byte, bufSize)

		var read []byte

		var readErr error

		for {
			n, err := reader.Read(buf)
			read = append(read, buf[:n]...)

			if err != nil {
				readErr = err

				break
			}
		}

		tooLarge := int64(len(content)) > limit
		if tooLarge != errors.Is(readErr, ErrFileTooLarge) {
			t.Fatalf("content %d bytes, limit %d: got error %v", len(content), limit, readErr)
		}

		if !tooLarge && !errors.Is(readErr, io.EOF) {
			t.Fatalf("content %d bytes, limit %d: expected EOF, got %v", len(content), limit, readErr)
		}

		if want := min(int64(len(content)), limit); int64(len(read)) != want {
			t.Fatalf("content %d bytes, limit %d: read %d bytes, want %d", len(content), limit, len(read), want)
		}

		if string(read) != string(content[:len(read)]) {
			t.Fatalf("read bytes do not match the content prefix")
		}
	})
}
