package main

import (
	"flag"
	"fmt"
	"os"

	allowedips "github.com/savely-krasovsky/wireguard-allowed-ips"
)

func main() {
	allowed := flag.String("allowed-ips", allowedips.DefaultAllowedPrefixes, "comma-separated prefixes to allow")
	disallowed := flag.String("disallowed-ips", allowedips.DefaultDisallowedPrefixes, "comma-separated prefixes to exclude")
	flag.Parse()

	result, err := allowedips.Calculate(*allowed, *disallowed)
	if err != nil {
		fmt.Fprintf(os.Stderr, "wireguard-allowed-ips: %v\n", err)
		os.Exit(2)
	}

	fmt.Println(result)
}
