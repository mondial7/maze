import { beforeAll, describe, expect, it } from 'vitest';
import { loadEngineForNode } from './engine-node';
import type { Engine } from './engine';
import { GameSession } from './session';
import type { Maze } from './types';

// S . o
// . # .
// . . F
const loop: Maze = { v: 1, name: 'Loop', rows: ['S.o', '.#.', '..F'] };

let engine: Engine;
beforeAll(async () => {
	engine = await loadEngineForNode();
});

describe('GameSession', () => {
	it('steps onto a lit cell and reports the event', () => {
		const s = new GameSession(engine, loop);
		expect(s.step([0, 1])).toBe('move');
		expect(s.state.pos).toEqual([0, 1]);
		expect(s.step([0, 2])).toBe('goal');
		expect(s.state.goalsLeft).toBe(0);
	});

	it('ignores a cell that is not lit', () => {
		const s = new GameSession(engine, loop);
		expect(s.step([2, 2])).toBeNull();
		expect(s.moves).toEqual([]);
	});

	it('steps by direction for the keyboard', () => {
		const s = new GameSession(engine, loop);
		expect(s.stepDir('down')).toBe('move');
		expect(s.state.pos).toEqual([1, 0]);
		expect(s.stepDir('right')).toBeNull(); // a wall
	});

	it('reports winning and losing', () => {
		const won = new GameSession(engine, loop);
		won.step([0, 1]);
		won.step([0, 2]);
		won.step([1, 2]);
		expect(won.step([2, 2])).toBe('won');

		const lost = new GameSession(engine, loop);
		lost.step([1, 0]);
		lost.step([2, 0]);
		lost.step([2, 1]);
		expect(lost.step([2, 2])).toBe('lostFinishEarly');
	});

	it('undoes only in relaxed mode', () => {
		const classic = new GameSession(engine, loop);
		classic.step([0, 1]);
		expect(classic.undo()).toBe(false);
		expect(classic.moves).toHaveLength(1);

		const relaxed = new GameSession(engine, loop, { mode: 'relaxed' });
		relaxed.step([1, 0]);
		relaxed.step([2, 0]);
		relaxed.step([2, 1]);
		relaxed.step([2, 2]); // lost early
		expect(relaxed.undo()).toBe(true);
		expect(relaxed.state.status).toBe('playing');
		expect(relaxed.state.pos).toEqual([2, 1]);
	});

	it('restarts and resumes from saved moves', () => {
		const s = new GameSession(engine, loop, {}, [[0, 1]]);
		expect(s.state.pos).toEqual([0, 1]);
		s.restart();
		expect(s.moves).toEqual([]);
		expect(s.state.pos).toEqual([0, 0]);
	});

	describe('plan (pencil route)', () => {
		it('extends from the player through open neighbours only', () => {
			const s = new GameSession(engine, loop);
			expect(s.planTo([0, 1])).toBe(true);
			expect(s.planTo([0, 2])).toBe(true);
			expect(s.planTo([2, 2])).toBe(false); // not next to the plan's end
			expect(s.planTo([1, 1])).toBe(false); // wall
			expect(s.plan).toEqual([[0, 1], [0, 2]]);
		});

		it('cuts back when drawing over itself', () => {
			const s = new GameSession(engine, loop);
			s.planTo([0, 1]);
			s.planTo([0, 2]);
			s.planTo([1, 2]);
			s.planTo([0, 1]);
			expect(s.plan).toEqual([[0, 1]]);
		});

		it('is consumed as the player walks it and dropped when they leave it', () => {
			const s = new GameSession(engine, loop);
			s.planTo([0, 1]);
			s.planTo([0, 2]);
			s.step([0, 1]);
			expect(s.plan).toEqual([[0, 2]]);
			const t = new GameSession(engine, loop);
			t.planTo([0, 1]);
			t.step([1, 0]);
			expect(t.plan).toEqual([]);
		});

		it('walks the next planned step', () => {
			const s = new GameSession(engine, loop);
			s.planTo([0, 1]);
			expect(s.walkPlan()).toBe('move');
			expect(s.state.pos).toEqual([0, 1]);
			expect(s.walkPlan()).toBeNull();
		});
	});
});
