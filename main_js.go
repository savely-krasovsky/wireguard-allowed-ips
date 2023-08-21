//go:build wasm

package main

import "syscall/js"

func calculateAllowedPrefixesJS(this js.Value, args []js.Value) interface{} {
	if len(args) != 2 {
		return js.Error{}
	}

	allowedIPsStr, err := calculateAllowedPrefixes(args[0].String(), args[1].String())
	if err != nil {
		return map[string]interface{}{
			"error": "Invalid IPv4 or IPv6 prefix provided.",
		}
	}

	return map[string]interface{}{
		"allowed_ips": allowedIPsStr,
	}
}

func main() {
	js.Global().Set("calculateAllowedIPs", calculateAllowedPrefixesJS)
	<-make(chan struct{})
}
