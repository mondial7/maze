import { describe, expect, it } from 'vitest';
import { cellAt, fitCell } from './geometry';

describe('cellAt', () => {
	it('maps a point on the board to its cell', () => {
		expect(cellAt(5, 5, 100, 100, 10, 10)).toEqual([0, 0]);
		expect(cellAt(95, 15, 100, 100, 10, 10)).toEqual([1, 9]);
		expect(cellAt(50, 45, 100, 50, 5, 10)).toEqual([4, 5]);
	});

	it('is null off the board', () => {
		expect(cellAt(-1, 5, 100, 100, 10, 10)).toBeNull();
		expect(cellAt(5, 100, 100, 100, 10, 10)).toBeNull();
	});
});

describe('fitCell', () => {
	it('fits the board in the space, whole pixels', () => {
		expect(fitCell(400, 600, 10, 10)).toBe(40);
		expect(fitCell(1000, 300, 10, 20)).toBe(30);
	});

	it('never goes below the tap minimum, so big mazes scroll instead', () => {
		expect(fitCell(320, 320, 41, 41, 28)).toBe(28);
	});

	it('caps the size on big screens', () => {
		expect(fitCell(4000, 4000, 5, 5, 28, 96)).toBe(96);
	});
});
