import { describe, expect, it } from 'vitest';
import { EditorDoc } from './editor';

const small = () => EditorDoc.blank(5, 5);

describe('EditorDoc', () => {
	it('starts blank: walls round the edge, path inside', () => {
		expect(small().rows).toEqual(['#####', '#...#', '#...#', '#...#', '#####']);
	});

	it('paints a cell and reports whether it changed', () => {
		const d = small();
		expect(d.paint([1, 1], '#')).toBe(true);
		expect(d.paint([1, 1], '#')).toBe(false);
		expect(d.rows[1]).toBe('##..#');
	});

	it('keeps one start and one finish', () => {
		const d = small();
		d.paint([1, 1], 'S');
		d.paint([3, 3], 'S');
		expect(d.rows.join('').split('S').length - 1).toBe(1);
		expect(d.rows[3][3]).toBe('S');
		expect(d.rows[1][1]).toBe('.');
	});

	it('never paints a locked cell', () => {
		const d = small();
		d.toggleLock([2, 2]);
		expect(d.paint([2, 2], '#')).toBe(false);
		expect(d.isLocked([2, 2])).toBe(true);
		d.toggleLock([2, 2]);
		expect(d.isLocked([2, 2])).toBe(false);
	});

	it('undoes a whole drag stroke in one step, and redoes it', () => {
		const d = small();
		d.beginStroke();
		d.paint([1, 1], '#');
		d.paint([1, 2], '#');
		d.endStroke();
		d.paint([3, 3], 'o');
		expect(d.undo()).toBe(true);
		expect(d.rows[3][3]).toBe('.');
		expect(d.undo()).toBe(true);
		expect(d.rows[1]).toBe('#...#');
		expect(d.undo()).toBe(false);
		expect(d.redo()).toBe(true);
		expect(d.rows[1]).toBe('###.#');
	});

	it('a new change clears the redo history', () => {
		const d = small();
		d.paint([1, 1], '#');
		d.undo();
		d.paint([2, 2], '#');
		expect(d.redo()).toBe(false);
	});

	it('grows and shrinks from any side within 5 to 41, shifting locks', () => {
		const d = small();
		d.toggleLock([1, 1]);
		d.resize('top', 1);
		d.resize('left', 1);
		expect(d.rows).toHaveLength(6);
		expect(d.rows[0]).toBe('######');
		expect(d.isLocked([2, 2])).toBe(true);
		d.resize('bottom', -1);
		expect(d.rows).toHaveLength(5);
		expect(small().resize('right', -1)).toBe(false); // already at the minimum
	});

	it('resizing is undoable', () => {
		const d = small();
		d.resize('right', 1);
		d.undo();
		expect(d.rows[0]).toHaveLength(5);
	});

	it('gives locked cells with their contents for the generator', () => {
		const d = small();
		d.paint([1, 1], 'o');
		d.toggleLock([1, 1]);
		expect(d.lockedCells()).toEqual([{ row: 1, col: 1, cell: 'o' }]);
	});

	it('replaces the whole board, undoably, keeping locks inside it', () => {
		const d = small();
		d.toggleLock([1, 1]);
		d.replace(['#S#', '#.#', '#F#', '#.#', '###']);
		expect(d.rows[0]).toBe('#S#');
		expect(d.isLocked([1, 1])).toBe(true);
		d.undo();
		expect(d.rows[0]).toBe('#####');
	});
});
