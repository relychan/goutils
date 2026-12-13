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
	"fmt"
	"net"
	"net/netip"
	"strings"
	"syscall"
)

// nonPublicPrefixes are special-purpose ranges that are not publicly routable,
// in addition to the private, loopback, link-local, multicast and unspecified ranges
// that [netip.Addr] methods already report.
// See the IANA IPv4 and IPv6 Special-Purpose Address Registries.
var nonPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "This network" (RFC 791)
	netip.MustParsePrefix("100.64.0.0/10"),   // Carrier-grade NAT (RFC 6598)
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments (RFC 6890)
	netip.MustParsePrefix("192.0.2.0/24"),    // Documentation TEST-NET-1 (RFC 5737)
	netip.MustParsePrefix("192.88.99.0/24"),  // Deprecated 6to4 relay anycast (RFC 7526)
	netip.MustParsePrefix("198.18.0.0/15"),   // Benchmarking (RFC 2544)
	netip.MustParsePrefix("198.51.100.0/24"), // Documentation TEST-NET-2 (RFC 5737)
	netip.MustParsePrefix("203.0.113.0/24"),  // Documentation TEST-NET-3 (RFC 5737)
	netip.MustParsePrefix("240.0.0.0/4"),     // Reserved and limited broadcast (RFC 1112, RFC 919)
	netip.MustParsePrefix("::/96"),           // Deprecated IPv4-compatible addresses (RFC 4291)
	netip.MustParsePrefix("64:ff9b:1::/48"),  // Local-use IPv4/IPv6 translation (RFC 8215)
	netip.MustParsePrefix("100::/64"),        // Discard-only (RFC 6666)
	netip.MustParsePrefix(
		"2001::/23",
	), // IETF protocol assignments, including Teredo (RFC 2928, RFC 4380)
	netip.MustParsePrefix("2001:db8::/32"), // Documentation (RFC 3849)
	netip.MustParsePrefix("3fff::/20"),     // Documentation (RFC 9637)
	netip.MustParsePrefix("5f00::/16"),     // Segment Routing SIDs (RFC 9602)
}

var (
	// Well-known NAT64 prefix (RFC 6052). The last 32 bits embed an IPv4 address.
	nat64Prefix = netip.MustParsePrefix("64:ff9b::/96")
	// 6to4 prefix (RFC 3056). Bits 16-47 embed an IPv4 address.
	sixToFourPrefix = netip.MustParsePrefix("2002::/16")
)

// isPublicIP reports whether the IP address is publicly routable.
// IPv4 addresses embedded in IPv4-mapped, NAT64 and 6to4 IPv6 addresses are checked too.
func isPublicIP(addr netip.Addr) bool {
	addr = addr.Unmap()

	if !addr.IsValid() || addr.Zone() != "" ||
		!addr.IsGlobalUnicast() || addr.IsPrivate() {
		return false
	}

	for _, prefix := range nonPublicPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}

	if !addr.Is6() {
		return true
	}

	bytes := addr.As16()

	switch {
	case nat64Prefix.Contains(addr):
		return isPublicIP(netip.AddrFrom4([4]byte(bytes[12:16])))
	case sixToFourPrefix.Contains(addr):
		return isPublicIP(netip.AddrFrom4([4]byte(bytes[2:6])))
	default:
		return true
	}
}

// NewIPValidationDialer returns a copy of the dialer that validates the IP of every connection
// with [ValidateIP] after DNS resolution, right before connecting. Unlike [ValidateIPOrDomain],
// it is not vulnerable to DNS rebinding because the validated IP is the one being connected to.
// Connections to non-IP networks, such as Unix sockets, are blocked.
// A blocked connection fails with an error that wraps [ErrBlockedIP].
//
// The LookupIP option is ignored: the dialer's Resolver resolves hostnames.
// An existing Control or ControlContext function of the dialer runs after the validation.
// If dialer is nil, a zero [net.Dialer] is used.
func NewIPValidationDialer(dialer *net.Dialer, options ValidateIPOptions) *net.Dialer {
	var result net.Dialer

	if dialer != nil {
		result = *dialer
	}

	next := result.ControlContext
	if next == nil && result.Control != nil {
		control := result.Control
		next = func(_ context.Context, network, address string, c syscall.RawConn) error {
			return control(network, address, c)
		}
	}

	result.Control = nil
	result.ControlContext = func(
		ctx context.Context,
		network, address string,
		c syscall.RawConn,
	) error {
		err := validateDialAddress(network, address, options)
		if err != nil {
			return err
		}

		if next != nil {
			return next(ctx, network, address, c)
		}

		return nil
	}

	return &result
}

func validateDialAddress(network, address string, options ValidateIPOptions) error {
	switch network {
	case "tcp", "tcp4", "tcp6", "udp", "udp4", "udp6":
	default:
		return fmt.Errorf("%w: network %q is not allowed", ErrBlockedIP, network)
	}

	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBlockedIP, err)
	}

	addr, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBlockedIP, err)
	}

	err = ValidateIP(net.IP(addr.AsSlice()), options)
	if err != nil {
		return fmt.Errorf("%w: %s", err, addr)
	}

	return nil
}

// ParseSubnet parses the subnet from a raw string.
func ParseSubnet(value string) (*net.IPNet, error) {
	if value == "" {
		return nil, ErrInvalidSubnet
	}

	if !strings.Contains(value, "/") {
		ip := net.ParseIP(value)
		if ip == nil {
			return nil, ErrInvalidSubnet
		}

		if ip.To4() != nil {
			value += "/32"
		} else {
			value += "/128"
		}
	}

	_, subnet, err := net.ParseCIDR(value)
	if err != nil {
		return nil, err
	}

	return subnet, err
}

func parseIPRanges(ipRanges []string) ([]*net.IPNet, error) {
	results := make([]*net.IPNet, len(ipRanges))

	for i, rawIPRange := range ipRanges {
		ip, err := ParseSubnet(rawIPRange)
		if err != nil {
			return nil, fmt.Errorf("failed to parse IP range %q: %w", rawIPRange, err)
		}

		results[i] = ip
	}

	return results, nil
}
