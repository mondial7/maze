/** A maze in the v1 format: one string per row, one character per cell. */
export interface Maze {
	v: 1;
	name: string;
	rows: string[];
}

/** Cell characters of the text form. */
export const CELL = { wall: '#', path: '.', goal: 'o', start: 'S', finish: 'F' } as const;
export type CellChar = (typeof CELL)[keyof typeof CELL];

/** A [row, col] pair. */
export type Pos = [number, number];

export type Status = 'playing' | 'won' | 'lostFinishEarly' | 'lostTrapped';

export interface PlayState {
	pos: Pos;
	moves: Pos[];
	goalsLeft: number;
	status: Status;
	visited: Pos[];
	error?: string;
}

export type Difficulty = 'unsolvable' | 'easy' | 'medium' | 'hard' | 'expert';

export interface Report {
	openCells: number;
	solutions: number;
	complete: boolean;
	pathCells: number;
	coverage: number;
	decoyCells: number;
	decisions: number;
	effort: number;
	difficulty: Difficulty;
}

export interface Params {
	name?: string;
	rows: number;
	cols: number;
	goals: number;
	minSolutions: number;
	maxSolutions: number;
	length: number;
	decoys: number;
	seed: number;
}

export interface LockedCell {
	row: number;
	col: number;
	cell: CellChar;
}

export const samePos = (a: Pos, b: Pos) => a[0] === b[0] && a[1] === b[1];
export const posKey = (p: Pos) => `${p[0]},${p[1]}`;
