import type { Engine } from './engine';
import { samePos, type Maze, type PlayState, type Pos } from './types';

export type Mode = 'classic' | 'relaxed';
export type Direction = 'up' | 'down' | 'left' | 'right';
/** What a step did, for sound, haptics and announcements. */
export type StepEvent = 'move' | 'goal' | 'won' | 'lostFinishEarly' | 'lostTrapped';

export const DIRECTIONS: Record<Direction, Pos> = {
	up: [-1, 0],
	down: [1, 0],
	left: [0, -1],
	right: [0, 1]
};

/**
 * One play-through. The moves are the whole state: the engine replays them, so undo and resume
 * need nothing else. Classic mode never undoes, as the original game; relaxed mode rewinds.
 */
export class GameSession {
	moves: Pos[];
	state: PlayState;
	plan: Pos[] = [];
	readonly mode: Mode;

	constructor(
		private engine: Engine,
		readonly maze: Maze,
		opts: { mode?: Mode } = {},
		moves: Pos[] = []
	) {
		this.mode = opts.mode ?? 'classic';
		this.moves = [...moves];
		this.state = engine.play(maze, this.moves);
	}

	canStep(p: Pos): boolean {
		return this.state.status === 'playing' && this.state.moves.some((m) => samePos(m, p));
	}

	step(p: Pos): StepEvent | null {
		if (!this.canStep(p)) return null;
		const goalsBefore = this.state.goalsLeft;
		this.moves = [...this.moves, p];
		this.state = this.engine.play(this.maze, this.moves);
		this.plan = this.plan.length && samePos(this.plan[0], p) ? this.plan.slice(1) : [];
		if (this.state.status !== 'playing') return this.state.status;
		return this.state.goalsLeft < goalsBefore ? 'goal' : 'move';
	}

	stepDir(d: Direction): StepEvent | null {
		const [dr, dc] = DIRECTIONS[d];
		return this.step([this.state.pos[0] + dr, this.state.pos[1] + dc]);
	}

	undo(): boolean {
		if (this.mode !== 'relaxed' || this.moves.length === 0) return false;
		this.moves = this.moves.slice(0, -1);
		this.state = this.engine.play(this.maze, this.moves);
		this.plan = [];
		return true;
	}

	restart(): void {
		this.moves = [];
		this.plan = [];
		this.state = this.engine.play(this.maze, this.moves);
	}

	/**
	 * Draws the pencil route to p: it must be an open, unvisited neighbour of the route's end.
	 * Drawing over a cell already on the route cuts the route back to it. Returns whether it changed.
	 */
	planTo(p: Pos): boolean {
		const at = this.plan.findIndex((q) => samePos(q, p));
		if (at >= 0) {
			this.plan = this.plan.slice(0, at + 1);
			return true;
		}
		const end = this.plan.at(-1) ?? this.state.pos;
		const next = Math.abs(end[0] - p[0]) + Math.abs(end[1] - p[1]) === 1;
		if (!next || !this.isOpen(p) || samePos(p, this.state.pos)) return false;
		this.plan = [...this.plan, p];
		return true;
	}

	clearPlan(): void {
		this.plan = [];
	}

	walkPlan(): StepEvent | null {
		return this.plan.length ? this.step(this.plan[0]) : null;
	}

	private isOpen(p: Pos): boolean {
		const ch = this.maze.rows[p[0]]?.[p[1]];
		if (ch === undefined || ch === '#') return false;
		return !this.state.visited.some((v) => samePos(v, p));
	}
}
