import { describe, expect, it } from 'vitest';
import { IDBFactory } from 'fake-indexeddb';
import { openStore, type MazeRecord } from './store';
import type { Maze } from './types';

const maze: Maze = { v: 1, name: 'One', rows: ['SoF'] };
let clock = 1000;
const open = () => openStore({ factory: new IDBFactory(), now: () => clock });

const record = (over: Partial<MazeRecord> = {}): MazeRecord => ({
	id: 'a',
	name: 'One',
	maze,
	status: 'draft',
	source: 'mine',
	updatedAt: 1,
	...over
});

describe('store', () => {
	it('keeps mazes, newest change marked dirty and stamped', async () => {
		const s = await open();
		clock = 2000;
		await s.saveMaze(record());
		const got = await s.getMaze('a');
		expect(got?.dirty).toBe(true);
		expect(got?.updatedAt).toBe(2000);
		expect(await s.listMazes()).toHaveLength(1);
	});

	it('deletes with a tombstone so the deletion syncs', async () => {
		const s = await open();
		await s.saveMaze(record());
		await s.deleteMaze('a');
		expect(await s.listMazes()).toHaveLength(0);
		expect((await s.dirty()).map((r) => r.id)).toEqual(['a']);
	});

	it('applies remote changes by last write wins, without marking them dirty', async () => {
		const s = await open();
		clock = 5000;
		await s.saveMaze(record({ name: 'local' }));
		await s.applyRemote([record({ name: 'older remote', updatedAt: 4000, rev: 3 })]);
		expect((await s.getMaze('a'))?.name).toBe('local');
		await s.applyRemote([record({ id: 'b', name: 'new remote', updatedAt: 1, rev: 4 })]);
		const b = await s.getMaze('b');
		expect(b?.name).toBe('new remote');
		expect(b?.dirty).toBeFalsy();
	});

	it('marks pushed records clean', async () => {
		const s = await open();
		await s.saveMaze(record());
		await s.markClean(['a'], 9);
		expect(await s.dirty()).toEqual([]);
		expect((await s.getMaze('a'))?.rev).toBe(9);
	});

	it('remembers progress, settings and the last synced rev', async () => {
		const s = await open();
		await s.saveProgress({ mazeId: 'a', moves: [[0, 1]], status: 'playing' });
		expect((await s.getProgress('a'))?.moves).toEqual([[0, 1]]);
		await s.setSetting('mode', 'relaxed');
		expect(await s.getSetting('mode')).toBe('relaxed');
		expect(await s.getSetting('missing', 'fallback')).toBe('fallback');
		await s.setLastRev(12);
		expect(await s.lastRev()).toBe(12);
	});
});
