import type { Pos } from './types';

/** The cell under a point on a board of width × height pixels; null off the board. */
export function cellAt(x: number, y: number, width: number, height: number, rows: number, cols: number): Pos | null {
	if (x < 0 || y < 0 || x >= width || y >= height) return null;
	return [Math.floor((y / height) * rows), Math.floor((x / width) * cols)];
}

/**
 * The cell size, in whole pixels, that fits a board in the space given. It never drops below
 * min (a comfortable tap target; bigger boards then scroll) and never grows past max.
 */
export function fitCell(width: number, height: number, rows: number, cols: number, min = 28, max = 72): number {
	const fit = Math.floor(Math.min(width / cols, height / rows));
	return Math.max(min, Math.min(max, fit));
}
