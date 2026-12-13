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
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"syscall"
	"testing"
)

func TestValidateIP_PublicIPOnly(t *testing.T) {
	blockedIPs := []string{
		"0.0.0.0",
		"0.1.2.3",
		"10.0.0.1",
		"100.64.0.10",
		"127.0.0.1",
		"169.254.169.254",
		"172.16.0.1",
		"192.0.0.8",
		"192.0.2.1",
		"192.88.99.1",
		"192.168.0.1",
		"198.18.0.1",
		"198.19.255.255",
		"198.51.100.1",
		"203.0.113.1",
		"224.0.0.1",
		"240.0.0.1",
		"255.255.255.255",
		"::",
		"::1",
		"::127.0.0.1",
		"::ffff:127.0.0.1",
		"::ffff:10.0.0.1",
		"64:ff9b::7f00:1",    // NAT64 of 127.0.0.1
		"64:ff9b::a9fe:a9fe", // NAT64 of 169.254.169.254
		"64:ff9b:1::1",
		"100::1",
		"2001::1",   // Teredo
		"2001:2::1", // Benchmarking
		"2001:db8::1",
		"2002:7f00:1::", // 6to4 of 127.0.0.1
		"2002:a00:1::",  // 6to4 of 10.0.0.1
		"3fff::1",
		"5f00::1",
		"fc00::1",
		"fd00::1",
		"fe80::1",
		"ff02::1",
	}

	for _, rawIP := range blockedIPs {
		t.Run("blocked_"+rawIP, func(t *testing.T) {
			ip := net.ParseIP(rawIP)
			if ip == nil {
				t.Fatalf("invalid test IP %s", rawIP)
			}

			err := ValidateIP(ip, ValidateIPOptions{PublicIPOnly: true})
			if !errors.Is(err, ErrBlockedIP) {
				t.Errorf("expected ErrBlockedIP, got: %v", err)
			}
		})
	}

	publicIPs := []string{
		"1.1.1.1",
		"8.8.8.8",
		"100.63.255.255",
		"100.128.0.0",
		"198.17.255.255",
		"198.20.0.0",
		"::ffff:8.8.8.8",
		"64:ff9b::808:808", // NAT64 of 8.8.8.8
		"2002:808:808::",   // 6to4 of 8.8.8.8
		"2606:4700:4700::1111",
		"2001:4860:4860::8888",
	}

	for _, rawIP := range publicIPs {
		t.Run("public_"+rawIP, func(t *testing.T) {
			err := ValidateIP(net.ParseIP(rawIP), ValidateIPOptions{PublicIPOnly: true})
			if err != nil {
				t.Errorf("expected nil error, got: %v", err)
			}
		})
	}

	t.Run("invalid_ip", func(t *testing.T) {
		err := ValidateIP(net.IP{1, 2, 3}, ValidateIPOptions{PublicIPOnly: true})
		if !errors.Is(err, ErrBlockedIP) {
			t.Errorf("expected ErrBlockedIP, got: %v", err)
		}
	})

	t.Run("allowed_range_overrides_public_ip_only", func(t *testing.T) {
		_, subnet, _ := net.ParseCIDR("127.0.0.0/8")

		err := ValidateIP(net.ParseIP("127.0.0.1"), ValidateIPOptions{
			PublicIPOnly:    true,
			AllowedIPRanges: []*net.IPNet{subnet},
		})
		if err != nil {
			t.Errorf("expected nil error, got: %v", err)
		}
	})
}

func TestNewIPValidationDialer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			_ = conn.Close()
		}
	}()

	_, port, _ := net.SplitHostPort(listener.Addr().String())

	t.Run("blocks_private_ip", func(t *testing.T) {
		dialer := NewIPValidationDialer(nil, ValidateIPOptions{PublicIPOnly: true})

		_, err := dialer.DialContext(context.Background(), "tcp", listener.Addr().String())
		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}
	})

	t.Run("blocks_resolved_hostname", func(t *testing.T) {
		// The IP is validated after DNS resolution, so a hostname cannot bypass the check.
		dialer := NewIPValidationDialer(nil, ValidateIPOptions{PublicIPOnly: true})

		_, err := dialer.DialContext(
			context.Background(),
			"tcp",
			net.JoinHostPort("localhost", port),
		)
		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}
	})

	t.Run("blocks_blocked_range", func(t *testing.T) {
		_, subnet, _ := net.ParseCIDR("127.0.0.0/8")
		dialer := NewIPValidationDialer(
			nil,
			ValidateIPOptions{BlockedIPRanges: []*net.IPNet{subnet}},
		)

		_, err := dialer.DialContext(context.Background(), "tcp", listener.Addr().String())
		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}
	})

	t.Run("allows_allowed_range", func(t *testing.T) {
		_, subnet, _ := net.ParseCIDR("127.0.0.1/32")
		dialer := NewIPValidationDialer(nil, ValidateIPOptions{
			PublicIPOnly:    true,
			AllowedIPRanges: []*net.IPNet{subnet},
		})

		conn, err := dialer.DialContext(context.Background(), "tcp", listener.Addr().String())
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		_ = conn.Close()
	})

	t.Run("blocks_unix_socket", func(t *testing.T) {
		dialer := NewIPValidationDialer(nil, ValidateIPOptions{})

		_, err := dialer.DialContext(
			context.Background(),
			"unix",
			filepath.Join(t.TempDir(), "sock"),
		)
		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}
	})

	t.Run("chains_existing_control", func(t *testing.T) {
		called := false
		base := &net.Dialer{
			Control: func(_, _ string, _ syscall.RawConn) error {
				called = true

				return nil
			},
		}

		dialer := NewIPValidationDialer(base, ValidateIPOptions{})

		conn, err := dialer.DialContext(context.Background(), "tcp", listener.Addr().String())
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		_ = conn.Close()

		if !called {
			t.Error("expected the existing Control function to be called")
		}

		if base.ControlContext != nil {
			t.Error("expected the base dialer not to be modified")
		}
	})

	t.Run("chains_existing_control_context", func(t *testing.T) {
		errCustom := errors.New("custom control error")
		dialer := NewIPValidationDialer(&net.Dialer{
			ControlContext: func(_ context.Context, _, _ string, _ syscall.RawConn) error {
				return errCustom
			},
		}, ValidateIPOptions{})

		_, err := dialer.DialContext(context.Background(), "tcp", listener.Addr().String())
		if !errors.Is(err, errCustom) {
			t.Fatalf("expected custom control error, got: %v", err)
		}
	})

	t.Run("blocked_ip_skips_existing_control", func(t *testing.T) {
		called := false
		dialer := NewIPValidationDialer(&net.Dialer{
			Control: func(_, _ string, _ syscall.RawConn) error {
				called = true

				return nil
			},
		}, ValidateIPOptions{PublicIPOnly: true})

		_, err := dialer.DialContext(context.Background(), "tcp", listener.Addr().String())
		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}

		if called {
			t.Error("expected the existing Control function not to be called")
		}
	})
}

func TestValidateDialAddress(t *testing.T) {
	for _, address := range []string{"127.0.0.1", "localhost:80", ""} {
		err := validateDialAddress("tcp", address, ValidateIPOptions{})
		if !errors.Is(err, ErrBlockedIP) {
			t.Errorf("%q: expected ErrBlockedIP, got: %v", address, err)
		}
	}

	err := validateDialAddress(
		"tcp6",
		"[2606:4700:4700::1111]:443",
		ValidateIPOptions{PublicIPOnly: true},
	)
	if err != nil {
		t.Errorf("expected nil error, got: %v", err)
	}
}

func TestNewIPValidationTransport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	t.Run("blocks_private_ip", func(t *testing.T) {
		client := &http.Client{
			Transport: NewIPValidationTransport(nil, ValidateIPOptions{PublicIPOnly: true}),
		}

		resp, err := client.Get(server.URL)
		if err == nil {
			CloseResponse(resp)
		}

		if !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP, got: %v", err)
		}
	})

	t.Run("allows_allowed_range", func(t *testing.T) {
		_, subnet, _ := net.ParseCIDR("127.0.0.1/32")
		client := &http.Client{
			Transport: NewIPValidationTransport(nil, ValidateIPOptions{
				PublicIPOnly:    true,
				AllowedIPRanges: []*net.IPNet{subnet},
			}),
		}

		resp, err := client.Get(server.URL)
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		CloseResponse(resp)
	})

	t.Run("removes_proxy_and_custom_dialers", func(t *testing.T) {
		proxyURL, _ := url.Parse("http://proxy.example.com:3128")
		base := &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
			DialTLSContext: func(_ context.Context, _, _ string) (net.Conn, error) {
				return nil, errors.New("custom dial")
			},
		}

		transport := NewIPValidationTransport(base, ValidateIPOptions{})
		if transport.Proxy != nil || transport.DialTLSContext != nil ||
			transport.DialContext == nil {
			t.Error("expected no proxy, no custom TLS dialer and a validating dialer")
		}

		if base.Proxy == nil || base.DialTLSContext == nil || base.DialContext != nil {
			t.Error("expected the base transport not to be modified")
		}
	})
}

func TestParseSubnet(t *testing.T) {
	t.Run("valid CIDR", func(t *testing.T) {
		subnet, err := ParseSubnet("192.168.1.0/24")
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		if subnet == nil {
			t.Fatal("expected non-nil subnet")
		}
	})

	t.Run("IPv4 address without prefix gets /32", func(t *testing.T) {
		subnet, err := ParseSubnet("10.0.0.1")
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		ones, bits := subnet.Mask.Size()
		if ones != 32 || bits != 32 {
			t.Fatalf("expected /32, got /%d/%d", ones, bits)
		}
	})

	t.Run("IPv6 address without prefix gets /128", func(t *testing.T) {
		subnet, err := ParseSubnet("::1")
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		ones, bits := subnet.Mask.Size()
		if ones != 128 || bits != 128 {
			t.Fatalf("expected /128, got /%d/%d", ones, bits)
		}
	})

	t.Run("empty string returns ErrInvalidSubnet", func(t *testing.T) {
		_, err := ParseSubnet("")
		if !errors.Is(err, ErrInvalidSubnet) {
			t.Fatalf("expected ErrInvalidSubnet, got: %v", err)
		}
	})

	t.Run("invalid IP string returns ErrInvalidSubnet", func(t *testing.T) {
		_, err := ParseSubnet("not-an-ip")
		if !errors.Is(err, ErrInvalidSubnet) {
			t.Fatalf("expected ErrInvalidSubnet, got: %v", err)
		}
	})

	t.Run("invalid CIDR notation", func(t *testing.T) {
		_, err := ParseSubnet("999.999.999.999/24")
		if err == nil {
			t.Fatal("expected error for invalid CIDR, got nil")
		}
	})

	t.Run("valid IPv6 CIDR", func(t *testing.T) {
		subnet, err := ParseSubnet("2001:db8::/32")
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}

		if subnet == nil {
			t.Fatal("expected non-nil subnet")
		}
	})
}

// parseNetCIDR is a helper that wraps net.ParseCIDR for test use.
func parseNetCIDR(s string) (net.IP, *net.IPNet, error) {
	return net.ParseCIDR(s)
}
