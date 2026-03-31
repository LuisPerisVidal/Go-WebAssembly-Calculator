# Go WebAssembly Calculator

A calculator built with Go and WebAssembly using the modern `go:wasmexport` directive (Go 1.24+), running entirely in the browser without `wasm_exec.js`.

![Calculator screenshot](capture.png)

## Why this approach?

Before Go 1.24, running Go in the browser required `wasm_exec.js` (a ~20KB runtime shim) and the `syscall/js` package to bridge Go and JavaScript. This was verbose and tightly coupled to the JS environment.

Go 1.24 introduced `//go:wasmexport`, which lets you export Go functions directly as native WebAssembly exports. Combined with the `wasip1` target and `-buildmode=c-shared` (reactor mode), this gives you a clean, standards-based WASM module where exported functions are called directly from JavaScript — no bridge needed.

## How it works

### 1. Write Go functions with `//go:wasmexport`

```go
//go:wasmexport add
func add(a, b float64) float64 {
    return a + b
}

//go:wasmexport multiply
func multiply(a, b float64) float64 {
    return a * b
}

func main() {}
```

The `//go:wasmexport` directive is a **compiler directive**, not a regular comment. It tells the Go compiler to include the function as a named export in the resulting `.wasm` binary.

### 2. Build as a WASI reactor module

```bash
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o calculator.wasm
```

Key flags:
- `GOOS=wasip1 GOARCH=wasm` targets the WASI standard instead of the legacy `js/wasm`
- `-buildmode=c-shared` builds a **reactor module** that exports `_initialize` instead of `_start`. This is critical: a command module (`_start`) runs `main()` and then shuts down the Go runtime, making any subsequent function calls crash with an invalid memory address error. A reactor module keeps the runtime alive.

### 3. Load in the browser with a minimal WASI shim

Since browsers don't natively support WASI, you need a small shim that implements the required WASI syscalls. The shim is roughly 40 lines of JavaScript that stubs out filesystem, clock, and environment functions:

```javascript
const wasiShim = {
    "wasi_snapshot_preview1": {
        fd_write(fd, iovs_ptr, iovs_len, nwritten_ptr) { /* ... */ },
        proc_exit(code) { /* ... */ },
        clock_time_get(id, precision, out_ptr) { /* ... */ },
        random_get(buf, len) {
            crypto.getRandomValues(new Uint8Array(wasm.instance.exports.memory.buffer, buf, len));
            return 0;
        },
        // ... other stubs returning 0
    }
};
```

### 4. Initialize and call exported functions

```javascript
const wasm = await WebAssembly.instantiateStreaming(fetch("calculator.wasm"), wasiShim);
wasm.instance.exports._initialize();

// Call Go functions directly — no bridge, no wasm_exec.js
const result = wasm.instance.exports.add(2, 3); // 5
const root = wasm.instance.exports.sqrt(16);     // 4
```

## Project structure

```
.
├── main.go            # Go functions with //go:wasmexport
├── go.mod             # Go module definition
├── calculator.wasm    # Compiled WASM binary
└── index.html         # UI + WASI shim + calculator logic
```

## Requirements

- **Go 1.24+** (for `//go:wasmexport` support)
- A local HTTP server (WASM cannot load from `file://`)

## Getting started

Clone the repo and build:

```bash
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o calculator.wasm
```

Serve locally:

```bash
python3 -m http.server 8080
```

Open `http://localhost:8080` in your browser.

## Common pitfalls

| Problem | Cause | Fix |
|---|---|---|
| `invalid memory address` after calling exports | Built as command module (`_start`) | Use `-buildmode=c-shared` so it exports `_initialize` instead |
| Exported functions not found in JS | Missing `//go:wasmexport` directive | Add the directive directly above each function (no blank line between) |
| `CompileError` in browser | WASI imports not provided | Include the WASI shim object when calling `instantiateStreaming` |
| Module loads but functions return wrong types | Passing JS strings instead of numbers | `go:wasmexport` only works with numeric types and pointers — use `float64`, `int32`, etc. |

## References

- [Extensible Wasm Applications with Go](https://go.dev/blog/wasmexport) — Official Go blog post on `go:wasmexport`
- [WASI support in Go](https://go.dev/blog/wasi) — Background on the `wasip1` port
- [WebAssembly on MDN](https://developer.mozilla.org/en-US/docs/WebAssembly) — Browser WASM APIs
