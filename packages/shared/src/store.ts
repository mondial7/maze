import { openDB, type DBSchema, type IDBPDatabase } from 'idb';
import type { Maze, Pos, Status } from './types';

/** Where a maze came from: shipped with the app, the public library, the owner's own, or a link. */
export type Source = 'builtin' | 'library' | 'mine' | 'shared';

export interface MazeRecord {
	id: string;
	name: string;
	maze: Maze;
	status: 'draft' | 'published';
	source: Source;
	updatedAt: number;
	rev?: number;
	dirty?: boolean;
	deleted?: boolean;
	locked?: Pos[];
}

export interface Progress {
	mazeId: string;
	moves: Pos[];
	status: Status;
	solvedAt?: number;
	bestMoves?: number;
}

interface MazeDB extends DBSchema {
	mazes: { key: string; value: MazeRecord };
	progress: { key: string; value: Progress };
	kv: { key: string; value: unknown };
}

export interface Store {
	saveMaze(r: MazeRecord): Promise<void>;
	getMaze(id: string): Promise<MazeRecord | undefined>;
	listMazes(): Promise<MazeRecord[]>;
	deleteMaze(id: string): Promise<void>;
	dirty(): Promise<MazeRecord[]>;
	markClean(ids: string[], rev: number): Promise<void>;
	applyRemote(records: MazeRecord[]): Promise<number>;
	saveProgress(p: Progress): Promise<void>;
	getProgress(id: string): Promise<Progress | undefined>;
	listProgress(): Promise<Progress[]>;
	getSetting<T>(key: string, fallback?: T): Promise<T>;
	setSetting(key: string, value: unknown): Promise<void>;
	lastRev(): Promise<number>;
	setLastRev(rev: number): Promise<void>;
}

/** Opens the app's IndexedDB. Both apps share one origin, so they share these mazes. */
export async function openStore(opts: { name?: string; factory?: IDBFactory; now?: () => number } = {}): Promise<Store> {
	const now = opts.now ?? Date.now;
	if (opts.factory) (globalThis as { indexedDB?: IDBFactory }).indexedDB = opts.factory;
	const db: IDBPDatabase<MazeDB> = await openDB<MazeDB>(opts.name ?? 'maze', 1, {
		upgrade(db) {
			db.createObjectStore('mazes', { keyPath: 'id' });
			db.createObjectStore('progress', { keyPath: 'mazeId' });
			db.createObjectStore('kv');
		}
	});

	return {
		async saveMaze(r) {
			await db.put('mazes', { ...r, updatedAt: now(), dirty: true });
		},
		getMaze: (id) => db.get('mazes', id),
		async listMazes() {
			return (await db.getAll('mazes')).filter((r) => !r.deleted);
		},
		async deleteMaze(id) {
			const r = await db.get('mazes', id);
			if (r) await db.put('mazes', { ...r, deleted: true, dirty: true, updatedAt: now() });
		},
		async dirty() {
			return (await db.getAll('mazes')).filter((r) => r.dirty);
		},
		async markClean(ids, rev) {
			const tx = db.transaction('mazes', 'readwrite');
			for (const id of ids) {
				const r = await tx.store.get(id);
				if (r) await tx.store.put({ ...r, dirty: false, rev });
			}
			await tx.done;
		},
		async applyRemote(records) {
			const tx = db.transaction('mazes', 'readwrite');
			let applied = 0;
			for (const incoming of records) {
				const mine = await tx.store.get(incoming.id);
				if (mine && mine.updatedAt > incoming.updatedAt) continue;
				await tx.store.put({ ...incoming, dirty: false });
				applied++;
			}
			await tx.done;
			return applied;
		},
		async saveProgress(p) {
			await db.put('progress', p);
		},
		getProgress: (id) => db.get('progress', id),
		listProgress: () => db.getAll('progress'),
		async getSetting<T>(key: string, fallback?: T) {
			const v = await db.get('kv', `setting:${key}`);
			return (v === undefined ? fallback : v) as T;
		},
		async setSetting(key, value) {
			await db.put('kv', value, `setting:${key}`);
		},
		async lastRev() {
			return ((await db.get('kv', 'lastRev')) as number | undefined) ?? 0;
		},
		async setLastRev(rev) {
			await db.put('kv', rev, 'lastRev');
		}
	};
}
