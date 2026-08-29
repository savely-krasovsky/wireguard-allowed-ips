package allowedips

import (
	"errors"
	"fmt"
	"net/netip"
	"testing"

	"go4.org/netipx"
)

func calculateSet(t *testing.T, allowed, disallowed string) *netipx.IPSet {
	t.Helper()

	result, err := Calculate(allowed, disallowed)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}
	prefixes, err := parsePrefixes(result)
	if err != nil {
		t.Fatalf("parsePrefixes(result) error = %v", err)
	}

	var builder netipx.IPSetBuilder
	for _, prefix := range prefixes {
		builder.AddPrefix(prefix)
	}
	set, err := builder.IPSet()
	if err != nil {
		t.Fatalf("IPSet() error = %v", err)
	}
	return set
}

func assertContains(t *testing.T, set *netipx.IPSet, address string, want bool) {
	t.Helper()
	got := set.Contains(netip.MustParseAddr(address))
	if got != want {
		t.Errorf("set.Contains(%s) = %t, want %t", address, got, want)
	}
}

func TestMoreSpecificAllowedPrefixWins(t *testing.T) {
	set := calculateSet(
		t,
		"0.0.0.0/0, ::/0, 10.42.42.1/32, fd42:10:42::1/128",
		"10.0.0.0/8, fc00::/7, fe80::/10",
	)

	assertContains(t, set, "8.8.8.8", true)
	assertContains(t, set, "10.42.42.2", false)
	assertContains(t, set, "10.42.42.1", true)
	assertContains(t, set, "2001:4860:4860::8888", true)
	assertContains(t, set, "fd42:10:42::2", false)
	assertContains(t, set, "fd42:10:42::1", true)
	assertContains(t, set, "fe80::1", false)
}

func TestNestedRulesUseLongestPrefix(t *testing.T) {
	set := calculateSet(
		t,
		"0.0.0.0/0, 10.42.0.0/16",
		"10.0.0.0/8, 10.42.1.0/24",
	)

	assertContains(t, set, "10.41.0.1", false)
	assertContains(t, set, "10.42.2.1", true)
	assertContains(t, set, "10.42.1.1", false)
}

func TestEqualDisallowedPrefixWins(t *testing.T) {
	set := calculateSet(
		t,
		"10.0.0.0/8, 10.42.42.1/32",
		"10.42.42.1/32",
	)

	assertContains(t, set, "10.42.42.1", false)
	assertContains(t, set, "10.42.42.2", true)
}

func TestInvalidPrefix(t *testing.T) {
	_, err := Calculate("not-a-prefix", "10.0.0.0/8")
	if !errors.Is(err, ErrInvalidPrefix) {
		t.Fatalf("Calculate() error = %v, want ErrInvalidPrefix", err)
	}
}

func TestEmptyLists(t *testing.T) {
	result, err := Calculate("", "")
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}
	if result != "" {
		t.Fatalf("Calculate() = %q, want empty result", result)
	}
}

func TestWhitespaceAndNonCanonicalPrefixes(t *testing.T) {
	result, err := Calculate("10.42.42.7/24\n2001:db8::1/64", "")
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}
	if want := "10.42.42.0/24, 2001:db8::/64"; result != want {
		t.Fatalf("Calculate() = %q, want %q", result, want)
	}
}

func ExampleCalculate() {
	result, _ := Calculate(
		"0.0.0.0/0, 10.42.42.1/32",
		"10.0.0.0/8",
	)
	fmt.Println(result)
	// Output: 0.0.0.0/5, 8.0.0.0/7, 10.42.42.1/32, 11.0.0.0/8, 12.0.0.0/6, 16.0.0.0/4, 32.0.0.0/3, 64.0.0.0/2, 128.0.0.0/1
}
