import type { Maze } from './types';

/** Encodes a maze as URL-safe base64 of its JSON, so a link carries the whole maze. */
export function encodeMaze(maze: Maze): string {
	const bytes = new TextEncoder().encode(JSON.stringify({ v: maze.v, name: maze.name, rows: maze.rows }));
	let bin = '';
	for (const b of bytes) bin += String.fromCharCode(b);
	return btoa(bin).replaceAll('+', '-').replaceAll('/', '_').replace(/=+$/, '');
}

/** Decodes a share code; null when it is not a v1 maze. The engine still validates the grid. */
export function decodeMaze(code: string): Maze | null {
	try {
		const bin = atob(code.replaceAll('-', '+').replaceAll('_', '/'));
		const value = JSON.parse(new TextDecoder().decode(Uint8Array.from(bin, (c) => c.charCodeAt(0))));
		const ok =
			value?.v === 1 &&
			typeof value.name === 'string' &&
			Array.isArray(value.rows) &&
			value.rows.length > 0 &&
			value.rows.every((r: unknown) => typeof r === 'string');
		return ok ? { v: 1, name: value.name, rows: value.rows } : null;
	} catch {
		return null;
	}
}
