import type { Maze } from './types';

export interface Builtin {
	id: string;
	group: 'tutorial' | 'originals' | 'starters';
	/** One line shown before a tutorial starts. */
	hint?: string;
	maze: Maze;
}

const maze = (name: string, rows: string[]): Maze => ({ v: 1, name, rows });

/** Mazes shipped inside the app, so it is playable offline from the first visit. */
export const BUILTINS: Builtin[] = [
	{
		id: 'tutorial-1',
		group: 'tutorial',
		hint: 'Drag through the lit cells to the finish.',
		maze: maze('First steps', ['#####', 'S...F', '#####'])
	},
	{
		id: 'tutorial-2',
		group: 'tutorial',
		hint: 'Collect every goal first. Reaching the finish early loses.',
		maze: maze('Goals first', ['#######', 'S...o.#', '#.###.#', '#.....#', '###F###'])
	},
	{
		id: 'tutorial-3',
		group: 'tutorial',
		hint: 'Every cell you leave becomes a wall. There is no way back.',
		maze: maze('No way back', ['#########', 'S...#...#', '#.#.#.#.#', '#.#...#.#', '#.#####.#', '#o..o...F', '#########'])
	},
	{
		id: 'original-1',
		group: 'originals',
		maze: maze('Maze 1', ['#S########', '#........#', '#.#.#.##.#', '#.#o#o#..#', '#.#...#.##', '#.#.#.#..#', '#...#.##o#', '#.#..o.#.F', '#..o##...#', '##########'])
	},
	{
		id: 'original-2',
		group: 'originals',
		maze: maze('Maze 2', ['#S########', '#........#', '#.##.###.#', '#......#.#', '#.#.##.#.#', '#.#....#.#', '#.o.##.#o#', '#.###o...#', '#.....##.F', '##########'])
	},
	{
		id: 'starter-1',
		group: 'starters',
		maze: maze('Switchback', ['#########', 'F.....###', '#####.###', '#...#...#', '#.#.###.#', '#.#.#..o#', '#o#.#.#.#', '#.#...###', '#S#######'])
	},
	{
		id: 'starter-2',
		group: 'starters',
		maze: maze('Fork in the road', ['#####S#######', '#...#.#.....#', '#.#.#.#.##..#', '#.#o..#F..#.#', '#.#######.#.#', '#.....##..#.#', '#####.#####.#', '#.###...###.#', '#.#####o###.#', '#.......#...#', '#.#######.###', '#.......o.###', '#############'])
	},
	{
		id: 'starter-3',
		group: 'starters',
		maze: maze('Long way round', ['#######S#########', '#.###...##......#', '#.###.#########.#', '#.#...#..o......#', '#.#.###.#.#####.#', '#...#...#.#.#...#', '#.###.###.#.#.###', '#o..#..##.#...###', '###.#.###.#.###.#', '#.#.#.#...#.##..#', '#.#.###o###.###.#', '#.#.###...#.o...#', '#.#.#####.#####.#', '#...#...#...#F#.#', '#.###.#o###.#.#.#', '#.....#.....#...#', '#################'])
	}
];
