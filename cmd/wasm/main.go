//go:build js && wasm

package main

import (
	"syscall/js"

	allowedips "github.com/savely-krasovsky/wireguard-allowed-ips"
)

const (
	apiName    = "wireguardAllowedIPs"
	readyEvent = "wireguard-allowed-ips:ready"
)

// Keep the callback reachable for the lifetime of the WebAssembly program.
var calculateFunc js.Func

func calculate(_ js.Value, args []js.Value) any {
	if len(args) != 2 {
		return map[string]any{
			"error": "expected AllowedIPs and DisallowedIPs",
		}
	}

	result, err := allowedips.Calculate(args[0].String(), args[1].String())
	if err != nil {
		return map[string]any{"error": err.Error()}
	}

	return map[string]any{"allowedIPs": result}
}

func main() {
	calculateFunc = js.FuncOf(calculate)

	api := js.Global().Get("Object").New()
	api.Set("calculate", calculateFunc)
	js.Global().Set(apiName, api)

	event := js.Global().Get("Event").New(readyEvent)
	js.Global().Call("dispatchEvent", event)

	select {}
}
