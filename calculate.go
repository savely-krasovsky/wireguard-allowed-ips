//go:build wasm

package main

import (
	"errors"
	"log"
	"net/netip"
	"strings"

	"go4.org/netipx"
)

var (
	ErrInvalidPrefix = errors.New("invalid prefix")
)

func readPrefixes(prefixesStr string) ([]netip.Prefix, error) {
	prefixesStr = strings.ReplaceAll(prefixesStr, " ", "")

	var prefixes []netip.Prefix
	for _, prefixStr := range strings.Split(prefixesStr, ",") {
		prefix, err := netip.ParsePrefix(prefixStr)
		if err != nil {
			log.Println(err)
			return nil, ErrInvalidPrefix
		}

		prefixes = append(prefixes, prefix)
	}

	return prefixes, nil
}

func calculateAllowedPrefixes(allowedPrefixesStr, disallowedPrefixesStr string) (string, error) {
	allowedPrefixes, err := readPrefixes(allowedPrefixesStr)
	if err != nil {
		return "", err
	}
	disallowedPrefixes, err := readPrefixes(disallowedPrefixesStr)
	if err != nil {
		return "", err
	}

	var ipSetBuilder netipx.IPSetBuilder
	for _, an := range allowedPrefixes {
		ipSetBuilder.AddPrefix(an)
	}
	for _, dn := range disallowedPrefixes {
		ipSetBuilder.RemovePrefix(dn)
	}

	ipSet, err := ipSetBuilder.IPSet()
	if err != nil {
		log.Println(err)
		return "", ErrInvalidPrefix
	}

	var allowedIPsStr string
	for i, prefix := range ipSet.Prefixes() {
		allowedIPsStr += prefix.String()
		if len(ipSet.Prefixes()) != i+1 {
			allowedIPsStr += ", "
		}
	}

	return allowedIPsStr, nil
}
