// Package allowedips calculates WireGuard AllowedIPs lists using ordered
// allow and deny rules.
package allowedips

import (
	"cmp"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"unicode"

	"go4.org/netipx"
)

const (
	// DefaultAllowedPrefixes routes all IPv4 and IPv6 traffic.
	DefaultAllowedPrefixes = "0.0.0.0/0, ::/0"
	// DefaultDisallowedPrefixes excludes common local and shared address space.
	DefaultDisallowedPrefixes = "10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 169.254.0.0/16, 172.16.0.0/12, 192.168.0.0/16, ::1/128, fc00::/7, fe80::/10"
)

// ErrInvalidPrefix identifies malformed IPv4 or IPv6 prefixes.
var ErrInvalidPrefix = errors.New("invalid IP prefix")

func parsePrefixes(input string) ([]netip.Prefix, error) {
	fields := strings.FieldsFunc(input, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
	prefixes := make([]netip.Prefix, 0, len(fields))
	for _, prefixStr := range fields {
		prefix, err := netip.ParsePrefix(prefixStr)
		if err != nil {
			return nil, fmt.Errorf("%w %q: %v", ErrInvalidPrefix, prefixStr, err)
		}

		prefixes = append(prefixes, prefix.Masked())
	}

	return prefixes, nil
}

type ruleAction uint8

const (
	allow ruleAction = iota
	deny
)

type prefixRule struct {
	prefix netip.Prefix
	action ruleAction
}

// Calculate returns a canonical WireGuard AllowedIPs list. Rules follow
// longest-prefix-match semantics: more-specific prefixes override broader
// prefixes, and a deny rule wins when identical prefixes occur in both lists.
func Calculate(allowed, disallowed string) (string, error) {
	allowedPrefixes, err := parsePrefixes(allowed)
	if err != nil {
		return "", err
	}
	disallowedPrefixes, err := parsePrefixes(disallowed)
	if err != nil {
		return "", err
	}

	// Apply broader rules before narrower rules. This makes the result follow
	// normal routing-table semantics: the most specific prefix wins. At equal
	// prefix lengths, DisallowedIPs wins so an exact exclusion stays excluded.
	rules := make([]prefixRule, 0, len(allowedPrefixes)+len(disallowedPrefixes))
	for _, prefix := range allowedPrefixes {
		rules = append(rules, prefixRule{prefix: prefix, action: allow})
	}
	for _, prefix := range disallowedPrefixes {
		rules = append(rules, prefixRule{prefix: prefix, action: deny})
	}
	slices.SortFunc(rules, func(a, b prefixRule) int {
		if order := cmp.Compare(a.prefix.Addr().BitLen(), b.prefix.Addr().BitLen()); order != 0 {
			return order
		}
		if order := cmp.Compare(a.prefix.Bits(), b.prefix.Bits()); order != 0 {
			return order
		}
		return cmp.Compare(a.action, b.action)
	})

	var ipSetBuilder netipx.IPSetBuilder
	for _, rule := range rules {
		if rule.action == allow {
			ipSetBuilder.AddPrefix(rule.prefix)
		} else {
			ipSetBuilder.RemovePrefix(rule.prefix)
		}
	}

	ipSet, err := ipSetBuilder.IPSet()
	if err != nil {
		return "", fmt.Errorf("build IP set: %w", err)
	}

	prefixes := ipSet.Prefixes()
	var result strings.Builder
	for i, prefix := range prefixes {
		if i > 0 {
			result.WriteString(", ")
		}
		result.WriteString(prefix.String())
	}

	return result.String(), nil
}
