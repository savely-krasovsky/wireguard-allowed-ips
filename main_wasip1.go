//go:build wasm

package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	var allowedPrefixes, disallowedPrefixes string
	flag.StringVar(&allowedPrefixes, "allowed-ips", "0.0.0.0/0", "Allowed IPs")
	flag.StringVar(&disallowedPrefixes, "disallowed-ips", "10.0.0.0/8, 100.64.0.0/10, 172.16.0.0/12, 192.168.0.0/16, 127.0.0.0/8", "Disallowed IPs")
	flag.Parse()

	result, err := calculateAllowedPrefixes(allowedPrefixes, disallowedPrefixes)
	if err != nil {
		fmt.Println("Cannot calculate result: %s", err.Error())
		os.Exit(1)
	}

	fmt.Println(result)
}
