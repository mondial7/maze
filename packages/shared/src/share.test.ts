import { describe, expect, it } from 'vitest';
import { decodeMaze, encodeMaze } from './share';

describe('share links', () => {
	it('round-trips a maze through a URL-safe string', () => {
		const maze = { v: 1 as const, name: 'Spiral · ünïcode', rows: ['#S#', '#o#', '#F#'] };
		const code = encodeMaze(maze);
		expect(code).toMatch(/^[A-Za-z0-9_-]+$/);
		expect(decodeMaze(code)).toEqual(maze);
	});

	it('returns null for anything that is not a maze', () => {
		expect(decodeMaze('!!!')).toBeNull();
		expect(decodeMaze(encodeMaze({ v: 1, name: 'x', rows: [] }).slice(0, 3))).toBeNull();
		expect(decodeMaze(btoa('{"v":2,"rows":["SF"]}'))).toBeNull();
	});
});
