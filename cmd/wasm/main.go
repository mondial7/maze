//go:build js && wasm

// Command wasm exposes the bridge to JavaScript as globalThis.mazeEngine.
// Every function takes and returns JSON strings; see package bridge.
package main

import (
	"syscall/js"

	"github.com/mondial7/maze/bridge"
)

func main() {
	str := func(args []js.Value, i int) string { return args[i].String() }
	js.Global().Set("mazeEngine", js.ValueOf(map[string]any{
		"play":         js.FuncOf(func(_ js.Value, a []js.Value) any { return bridge.Play(str(a, 0), str(a, 1)) }),
		"analyze":      js.FuncOf(func(_ js.Value, a []js.Value) any { return bridge.Analyze(str(a, 0)) }),
		"solve":        js.FuncOf(func(_ js.Value, a []js.Value) any { return bridge.Solve(str(a, 0), a[1].Int()) }),
		"generate":     js.FuncOf(func(_ js.Value, a []js.Value) any { return bridge.Generate(str(a, 0), str(a, 1)) }),
		"importLegacy": js.FuncOf(func(_ js.Value, a []js.Value) any { return bridge.ImportLegacy(str(a, 0)) }),
	}))
	if g := js.Global(); g.Get("dispatchEvent").Type() == js.TypeFunction {
		g.Call("dispatchEvent", g.Get("Event").New("maze-engine-ready"))
	}
	select {}
}
