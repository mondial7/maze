import { beforeAll, describe, expect, it } from 'vitest';
import { loadEngineForNode } from './engine-node';
import type { Engine } from './engine';
import { BUILTINS } from './builtins';

let engine: Engine;
beforeAll(async () => {
	engine = await loadEngineForNode();
});

describe('built-in mazes', () => {
	it('have unique ids', () => {
		expect(new Set(BUILTINS.map((b) => b.id)).size).toBe(BUILTINS.length);
	});

	it.each(BUILTINS.map((b) => [b.maze.name, b] as const))('%s has 1 to 3 solutions', (_, b) => {
		const r = engine.analyze(b.maze);
		expect(r.solutions).toBeGreaterThanOrEqual(1);
		expect(r.solutions).toBeLessThanOrEqual(3);
	});

	it("keep Marco's originals unique, as he designed them", () => {
		for (const id of ['original-1', 'original-2']) {
			const b = BUILTINS.find((x) => x.id === id)!;
			expect(engine.analyze(b.maze).solutions).toBe(1);
		}
	});
});
