import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { startEngine, type Engine } from './engine';

/** Loads the real WASM engine in Node, for tests. Run scripts/build-wasm.sh first. */
export async function loadEngineForNode(): Promise<Engine> {
	const dir = fileURLToPath(new URL('../engine/', import.meta.url));
	if (!('Go' in globalThis)) {
		// wasm_exec.js is a classic script that sets globalThis.Go.
		new Function(await readFile(dir + 'wasm_exec.js', 'utf8'))();
	}
	const module = await WebAssembly.compile(await readFile(dir + 'maze.wasm'));
	return startEngine(module);
}
