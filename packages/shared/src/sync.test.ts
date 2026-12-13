import { describe, expect, it } from 'vitest';
import { IDBFactory } from 'fake-indexeddb';
import { openStore } from './store';
import { pullLibrary, sync, type SyncApi } from './sync';
import type { Maze } from './types';

const maze: Maze = { v: 1, name: 'One', rows: ['SoF'] };

function fakeApi(): SyncApi & { pushed: string[] } {
	const api = {
		pushed: [] as string[],
		async push(changes: { id: string }[]) {
			api.pushed.push(...changes.map((c) => c.id));
			return { rev: 7, accepted: changes.map((c) => c.id).filter((id) => id !== 'bad'), rejected: [{ id: 'bad', error: 'no start' }] };
		},
		async pull(since: number) {
			return {
				rev: 8,
				changes: since < 8 ? [{ id: 'remote', name: 'Remote', maze, status: 'published' as const, rev: 8, updatedAt: 1, deleted: false }] : []
			};
		},
		async library() {
			return [{ id: 'lib', name: 'Lib', maze, rev: 2, updatedAt: 1 }];
		}
	};
	return api;
}

describe('sync', () => {
	it('pushes dirty mazes, pulls changes since the last rev and remembers it', async () => {
		const store = await openStore({ factory: new IDBFactory() });
		await store.saveMaze({ id: 'mine', name: 'Mine', maze, status: 'draft', source: 'mine', updatedAt: 0 });
		await store.saveMaze({ id: 'bad', name: 'Bad', maze, status: 'draft', source: 'mine', updatedAt: 0 });
		const api = fakeApi();
		const result = await sync(store, api);
		expect(api.pushed).toEqual(expect.arrayContaining(['mine', 'bad']));
		expect(result).toEqual({ pushed: 1, pulled: 1, rejected: [{ id: 'bad', error: 'no start' }] });
		expect((await store.dirty()).map((r) => r.id)).toEqual(['bad']);
		expect((await store.getMaze('remote'))?.source).toBe('mine');
		expect(await store.lastRev()).toBe(8);
	});

	it('pulls the public library for players without an account', async () => {
		const store = await openStore({ factory: new IDBFactory() });
		expect(await pullLibrary(store, fakeApi())).toBe(1);
		const lib = await store.getMaze('lib');
		expect(lib?.source).toBe('library');
		expect(lib?.status).toBe('published');
	});
});
