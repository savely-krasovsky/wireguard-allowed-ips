# WireGuard AllowedIPs calculator

A small Go library, command-line tool, and browser WebAssembly application for
calculating WireGuard `AllowedIPs` lists with exclusions.

Rules use longest-prefix-match semantics. A more-specific `AllowedIPs` prefix
overrides a broader `DisallowedIPs` prefix; an identical `DisallowedIPs` prefix
wins over its `AllowedIPs` counterpart. This lets a client exclude private
networks while keeping selected VPN services reachable:

```text
AllowedIPs:    0.0.0.0/0, ::/0, 10.42.42.1/32, fd42:10:42::1/128
DisallowedIPs: 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, fc00::/7, fe80::/10
```

The live calculator is available at
https://krasovs.ky/2021/07/04/wireguard-allowed-ips.html.

## Development

Run the native tests and CLI:

```sh
go test ./...
go run ./cmd/wireguard-allowed-ips
```

Build the browser application and copy the matching Go runtime support file:

```sh
GOOS=js GOARCH=wasm go build -trimpath -buildvcs=false -ldflags="-s -w" -o wireguard.wasm ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
```

`wireguard.wasm` and `wasm_exec.js` must come from the same Go major release.
Serve this directory over HTTP and open `wasm_exec.html`; browsers cannot load
the application directly from a `file://` URL.

Build the same CLI for a WASI Preview 1 runtime:

```sh
GOOS=wasip1 GOARCH=wasm go build -trimpath -buildvcs=false -ldflags="-s -w" -o wireguard-wasi.wasm ./cmd/wireguard-allowed-ips
```

The browser-specific `syscall/js` bridge lives in `cmd/wasm`; all calculation
logic remains in the platform-independent root package.
