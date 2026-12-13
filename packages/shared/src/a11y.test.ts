import { describe, expect, it } from 'vitest';
import { describeState } from './a11y';
import type { PlayState } from './types';

const base: PlayState = { pos: [0, 1], moves: [[1, 1], [0, 2]], goalsLeft: 2, status: 'playing', visited: [[0, 0]] };

describe('describeState', () => {
	it('says where you are, what is left and where you can go', () => {
		expect(describeState(base)).toBe('Row 1, column 2. 2 goals left. You can go down or right.');
	});

	it('handles one goal, the last goal and a single exit', () => {
		expect(describeState({ ...base, goalsLeft: 1, moves: [[0, 2]] })).toBe(
			'Row 1, column 2. 1 goal left. You can go right.'
		);
		expect(describeState({ ...base, goalsLeft: 0, moves: [[0, 0], [1, 1], [0, 2]] })).toBe(
			'Row 1, column 2. All goals collected: head for the finish. You can go left, down or right.'
		);
	});

	it('says how the game ended', () => {
		expect(describeState({ ...base, status: 'won' })).toBe('Solved. Every goal collected and the finish reached.');
		expect(describeState({ ...base, status: 'lostFinishEarly' })).toBe(
			'Lost: you reached the finish with 2 goals left.'
		);
		expect(describeState({ ...base, status: 'lostTrapped' })).toBe('Lost: no cell left to move to.');
	});
});
