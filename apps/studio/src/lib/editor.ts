import type { CellChar, LockedCell, Pos } from '@maze/shared/types.ts';

export type Side = 'top' | 'bottom' | 'left' | 'right';

export const MIN_SIZE = 5;
export const MAX_SIZE = 41;

interface Snapshot {
	rows: string[];
	locked: string[];
}

const key = (p: Pos) => `${p[0]},${p[1]}`;
const unkey = (k: string): Pos => k.split(',').map(Number) as Pos;

/**
 * The maze being edited. Every change is undoable; a drag stroke undoes as one step.
 * Start and finish stay unique; locked cells are never painted, and keep their place on resize.
 */
export class EditorDoc {
	rows: string[];
	private locked: Set<string>;
	private past: Snapshot[] = [];
	private future: Snapshot[] = [];
	private stroke: Snapshot | null = null;
	private strokeChanged = false;

	constructor(rows: string[], locked: Pos[] = []) {
		this.rows = [...rows];
		this.locked = new Set(locked.map(key));
	}

	static blank(rows: number, cols: number): EditorDoc {
		const edge = '#'.repeat(cols);
		const inner = '#' + '.'.repeat(cols - 2) + '#';
		return new EditorDoc([edge, ...Array.from({ length: rows - 2 }, () => inner), edge]);
	}

	get size(): [number, number] {
		return [this.rows.length, this.rows[0]?.length ?? 0];
	}

	at(p: Pos): string | undefined {
		return this.rows[p[0]]?.[p[1]];
	}

	isLocked(p: Pos): boolean {
		return this.locked.has(key(p));
	}

	lockedPositions(): Pos[] {
		return [...this.locked].map(unkey);
	}

	lockedCells(): LockedCell[] {
		return this.lockedPositions().map(([row, col]) => ({ row, col, cell: this.at([row, col]) as CellChar }));
	}

	canUndo(): boolean {
		return this.past.length > 0;
	}

	canRedo(): boolean {
		return this.future.length > 0;
	}

	beginStroke(): void {
		this.stroke = this.snapshot();
		this.strokeChanged = false;
	}

	endStroke(): void {
		if (this.stroke && this.strokeChanged) this.commit(this.stroke);
		this.stroke = null;
	}

	paint(p: Pos, ch: CellChar): boolean {
		const cur = this.at(p);
		if (cur === undefined || cur === ch || this.isLocked(p)) return false;
		const before = this.snapshot();
		if (ch === 'S' || ch === 'F') this.rows = this.rows.map((r) => r.replaceAll(ch, '.'));
		this.set(p, ch);
		this.record(before);
		return true;
	}

	toggleLock(p: Pos): void {
		if (this.at(p) === undefined) return;
		const before = this.snapshot();
		if (!this.locked.delete(key(p))) this.locked.add(key(p));
		this.record(before);
	}

	resize(side: Side, delta: 1 | -1): boolean {
		const [rows, cols] = this.size;
		const vertical = side === 'top' || side === 'bottom';
		const next = (vertical ? rows : cols) + delta;
		if (next < MIN_SIZE || next > MAX_SIZE) return false;
		const before = this.snapshot();
		if (vertical) {
			if (delta > 0) side === 'top' ? this.rows.unshift('#'.repeat(cols)) : this.rows.push('#'.repeat(cols));
			else side === 'top' ? this.rows.shift() : this.rows.pop();
		} else {
			this.rows = this.rows.map((r) =>
				delta > 0 ? (side === 'left' ? '#' + r : r + '#') : side === 'left' ? r.slice(1) : r.slice(0, -1)
			);
		}
		const shift: Pos = side === 'top' ? [delta, 0] : side === 'left' ? [0, delta] : [0, 0];
		this.locked = new Set(
			[...this.locked]
				.map(unkey)
				.map(([r, c]): Pos => [r + shift[0], c + shift[1]])
				.filter((p) => this.at(p) !== undefined)
				.map(key)
		);
		this.record(before);
		return true;
	}

	/** Puts a whole new board in place (a generated or AI-designed maze), undoably. */
	replace(rows: string[]): void {
		const before = this.snapshot();
		this.rows = [...rows];
		this.locked = new Set([...this.locked].filter((k) => this.at(unkey(k)) !== undefined));
		this.record(before);
	}

	undo(): boolean {
		const prev = this.past.pop();
		if (!prev) return false;
		this.future.push(this.snapshot());
		this.restore(prev);
		return true;
	}

	redo(): boolean {
		const next = this.future.pop();
		if (!next) return false;
		this.past.push(this.snapshot());
		this.restore(next);
		return true;
	}

	private set(p: Pos, ch: string) {
		const row = this.rows[p[0]];
		this.rows[p[0]] = row.slice(0, p[1]) + ch + row.slice(p[1] + 1);
	}

	private snapshot(): Snapshot {
		return { rows: [...this.rows], locked: [...this.locked] };
	}

	private restore(s: Snapshot) {
		this.rows = [...s.rows];
		this.locked = new Set(s.locked);
	}

	/** Inside a stroke, changes join it; outside, each change is its own undo step. */
	private record(before: Snapshot) {
		if (this.stroke) this.strokeChanged = true;
		else this.commit(before);
	}

	private commit(before: Snapshot) {
		this.past.push(before);
		if (this.past.length > 200) this.past.shift();
		this.future = [];
	}
}
