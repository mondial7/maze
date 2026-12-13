// Runs the engine off the main thread, so solving and generating never freeze the editor.
// Classic worker: served next to maze.wasm and wasm_exec.js in /engine/.
importScripts('wasm_exec.js');

const ready = (async () => {
	const go = new Go();
	const { instance } = await WebAssembly.instantiateStreaming(fetch('maze.wasm'), go.importObject);
	go.run(instance);
	while (!self.mazeEngine) await new Promise((r) => setTimeout(r, 5));
	return self.mazeEngine;
})();

self.onmessage = async (e) => {
	const { id, fn, args } = e.data;
	try {
		const engine = await ready;
		self.postMessage({ id, result: engine[fn](...args) });
	} catch (err) {
		self.postMessage({ id, error: String(err) });
	}
};
