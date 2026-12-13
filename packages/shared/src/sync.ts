import type { MazeRecord, Store } from './store';
import type { Maze } from './types';

export interface RemoteChange {
	id: string;
	name: string;
	maze: Maze;
	status: 'draft' | 'published';
	rev: number;
	updatedAt: number;
	deleted: boolean;
}

/** What sync needs from the server, so tests can use a fake. */
export interface SyncApi {
	push(changes: Omit<RemoteChange, 'rev'>[]): Promise<{ rev: number; accepted: string[]; rejected: { id: string; error: string }[] }>;
	pull(since: number): Promise<{ rev: number; changes: RemoteChange[] }>;
	library(): Promise<{ id: string; name: string; maze: Maze; rev: number; updatedAt: number }[]>;
}

export interface SyncResult {
	pushed: number;
	pulled: number;
	rejected: { id: string; error: string }[];
}

/** The owner's sync: push local changes, then pull everything newer than the last rev seen. */
export async function sync(store: Store, api: SyncApi): Promise<SyncResult> {
	const dirty = (await store.dirty()).filter((r) => r.source === 'mine');
	let pushed = 0;
	let rejected: SyncResult['rejected'] = [];
	if (dirty.length) {
		const res = await api.push(
			dirty.map((r) => ({ id: r.id, name: r.name, maze: r.maze, status: r.status, updatedAt: r.updatedAt, deleted: !!r.deleted }))
		);
		await store.markClean(res.accepted, res.rev);
		pushed = res.accepted.length;
		rejected = res.rejected;
	}
	const { rev, changes } = await api.pull(await store.lastRev());
	const pulled = await store.applyRemote(changes.map((c): MazeRecord => ({ ...c, source: 'mine' })));
	await store.setLastRev(rev);
	return { pushed, pulled, rejected };
}

/** The player's sync: fetch the published library, no account needed. */
export async function pullLibrary(store: Store, api: Pick<SyncApi, 'library'>): Promise<number> {
	const list = await api.library();
	return store.applyRemote(
		list.map((m): MazeRecord => ({ ...m, status: 'published', source: 'library' }))
	);
}
