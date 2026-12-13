import type { LockedCell, Maze, Params, Pos, Report } from './types';

/** The engine running in a worker: the same calls as Engine, answered asynchronously. */
export interface AsyncEngine {
	analyze(maze: Maze): Promise<Report>;
	solve(maze: Maze, limit: number): Promise<Pos[][]>;
	generate(params: Params, locked: LockedCell[]): Promise<{ maze: Maze; report: Report }>;
	importLegacy(data: string): Promise<Maze[]>;
}

export function startEngineWorker(base = ''): AsyncEngine {
	const worker = new Worker(`${base}/engine/worker.js`);
	const pending = new Map<number, { resolve: (v: string) => void; reject: (e: Error) => void }>();
	let next = 0;
	worker.onmessage = (e: MessageEvent<{ id: number; result?: string; error?: string }>) => {
		const p = pending.get(e.data.id);
		if (!p) return;
		pending.delete(e.data.id);
		if (e.data.error) p.reject(new Error(e.data.error));
		else p.resolve(e.data.result ?? '');
	};
	const call = <T>(fn: string, ...args: unknown[]) =>
		new Promise<string>((resolve, reject) => {
			const id = next++;
			pending.set(id, { resolve, reject });
			worker.postMessage({ id, fn, args });
		}).then((json) => {
			const value = JSON.parse(json);
			if (value && typeof value === 'object' && 'error' in value) throw new Error(value.error);
			return value as T;
		});
	const s = JSON.stringify;
	return {
		analyze: (maze) => call<Report>('analyze', s(maze)),
		solve: (maze, limit) => call<{ paths: Pos[][] }>('solve', s(maze), limit).then((r) => r.paths),
		generate: (params, locked) => call<{ maze: Maze; report: Report }>('generate', s(params), s(locked)),
		importLegacy: (data) => call<{ mazes: Maze[] }>('importLegacy', data).then((r) => r.mazes)
	};
}
