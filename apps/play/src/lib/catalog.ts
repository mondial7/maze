import { BUILTINS } from '@maze/shared/builtins.ts';
import type { MazeRecord, Progress, Store } from '@maze/shared/store.ts';
import type { Maze } from '@maze/shared/types.ts';

export interface Entry {
	id: string;
	maze: Maze;
	hint?: string;
	group: Group;
	progress?: Progress;
}

export type Group = 'tutorial' | 'originals' | 'starters' | 'library' | 'mine' | 'shared';

export const GROUP_TITLES: Record<Group, string> = {
	tutorial: 'Learn the rules',
	originals: 'The originals',
	starters: 'Starters',
	library: 'Library',
	mine: 'From your Studio',
	shared: 'Shared with you'
};

/** Every maze playable on this device: built in, synced or opened from a link. */
export async function loadCatalog(store: Store): Promise<Entry[]> {
	const [records, progress] = await Promise.all([store.listMazes(), store.listProgress()]);
	const byId = new Map(progress.map((p) => [p.mazeId, p]));
	const builtins: Entry[] = BUILTINS.map((b) => ({ id: b.id, maze: b.maze, hint: b.hint, group: b.group, progress: byId.get(b.id) }));
	const stored: Entry[] = records
		.filter((r: MazeRecord) => r.source !== 'builtin')
		.map((r) => ({ id: r.id, maze: r.maze, group: r.source as Group, progress: byId.get(r.id) }));
	return [...builtins, ...stored];
}

export function nextEntry(entries: Entry[], id: string): Entry | undefined {
	const i = entries.findIndex((e) => e.id === id);
	return i >= 0 ? entries.slice(i + 1).find((e) => e.progress?.status !== 'won') ?? entries[i + 1] : undefined;
}
