import type { LockedCell, Maze, Params, PlayState, Pos, Report } from './types';

/** The functions cmd/wasm puts on globalThis.mazeEngine: JSON strings in and out. */
export interface RawEngine {
	play(maze: string, moves: string): string;
	analyze(maze: string): string;
	solve(maze: string, limit: number): string;
	generate(params: string, locked: string): string;
	importLegacy(data: string): string;
}

/** The engine with types. Engine errors are thrown; a play state carries its own error instead. */
export interface Engine {
	play(maze: Maze, moves: Pos[]): PlayState;
	analyze(maze: Maze): Report;
	solve(maze: Maze, limit: number): Pos[][];
	generate(params: Params, locked: LockedCell[]): { maze: Maze; report: Report };
	importLegacy(data: string): Maze[];
}

function parse<T>(json: string): T {
	const value = JSON.parse(json);
	if (value && typeof value === 'object' && 'error' in value && !('status' in value)) {
		throw new Error(value.error);
	}
	return value as T;
}

export function wrapEngine(raw: RawEngine): Engine {
	const s = JSON.stringify;
	return {
		play: (maze, moves) => JSON.parse(raw.play(s(maze), s(moves))) as PlayState,
		analyze: (maze) => parse<Report>(raw.analyze(s(maze))),
		solve: (maze, limit) => parse<{ paths: Pos[][] }>(raw.solve(s(maze), limit)).paths,
		generate: (params, locked) => parse<{ maze: Maze; report: Report }>(raw.generate(s(params), s(locked))),
		importLegacy: (data) => parse<{ mazes: Maze[] }>(raw.importLegacy(data)).mazes
	};
}

interface GoRuntime {
	importObject: WebAssembly.Imports;
	run(instance: WebAssembly.Instance): Promise<void>;
}

/** Starts Go's runtime on a compiled module and waits for mazeEngine to appear. */
export async function startEngine(module: WebAssembly.Module): Promise<Engine> {
	const g = globalThis as unknown as { Go: new () => GoRuntime; mazeEngine?: RawEngine };
	const go = new g.Go();
	const instance = await WebAssembly.instantiate(module, go.importObject);
	void go.run(instance);
	for (let i = 0; !g.mazeEngine; i++) {
		if (i > 200) throw new Error('engine did not start');
		await new Promise((r) => setTimeout(r, 5));
	}
	return wrapEngine(g.mazeEngine);
}

let browserEngine: Promise<Engine> | undefined;

/** Loads the engine in the browser from `${base}/engine/`, once. */
export function loadEngine(base = ''): Promise<Engine> {
	browserEngine ??= (async () => {
		if (!('Go' in globalThis)) {
			await new Promise<void>((resolve, reject) => {
				const script = document.createElement('script');
				script.src = `${base}/engine/wasm_exec.js`;
				script.onload = () => resolve();
				script.onerror = () => reject(new Error('could not load the engine loader'));
				document.head.append(script);
			});
		}
		const module = await WebAssembly.compileStreaming(fetch(`${base}/engine/maze.wasm`));
		return startEngine(module);
	})();
	return browserEngine;
}
