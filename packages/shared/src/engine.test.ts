import { describe, expect, it, beforeAll } from 'vitest';
import { loadEngineForNode } from './engine-node';
import type { Engine } from './engine';

const corridor = { v: 1 as const, name: 'Corridor', rows: ['S.oF'] };

describe('engine (real WASM)', () => {
	let engine: Engine;
	beforeAll(async () => {
		engine = await loadEngineForNode();
	});

	it('plays moves and reports the state', () => {
		const s = engine.play(corridor, [[0, 1]]);
		expect(s.pos).toEqual([0, 1]);
		expect(s.moves).toEqual([[0, 2]]);
		expect(s.goalsLeft).toBe(1);
		expect(s.status).toBe('playing');
		expect(s.visited).toEqual([[0, 0]]);
	});

	it('wins at the finish with all goals', () => {
		expect(engine.play(corridor, [[0, 1], [0, 2], [0, 3]]).status).toBe('won');
	});

	it('analyzes a maze', () => {
		const r = engine.analyze(corridor);
		expect(r.solutions).toBe(1);
		expect(r.difficulty).toBe('easy');
	});

	it('generates a maze within the request', () => {
		const { maze, report } = engine.generate(
			{ rows: 9, cols: 9, goals: 2, minSolutions: 1, maxSolutions: 1, length: 0.8, decoys: 0.4, seed: 1 },
			[]
		);
		expect(maze.rows).toHaveLength(9);
		expect(report.solutions).toBe(1);
	});

	it('throws the engine error for a bad maze', () => {
		expect(() => engine.analyze({ v: 1, name: 'bad', rows: ['...'] })).toThrow(/start/);
	});
});
