import type { PlayState, Pos } from './types';

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;

function direction(from: Pos, to: Pos): string {
	if (to[0] < from[0]) return 'up';
	if (to[0] > from[0]) return 'down';
	return to[1] < from[1] ? 'left' : 'right';
}

function list(words: string[]): string {
	return words.length < 2 ? words.join('') : `${words.slice(0, -1).join(', ')} or ${words.at(-1)}`;
}

/** The sentence a screen reader announces after each move. Rows and columns count from 1. */
export function describeState(s: PlayState): string {
	switch (s.status) {
		case 'won':
			return 'Solved. Every goal collected and the finish reached.';
		case 'lostFinishEarly':
			return `Lost: you reached the finish with ${plural(s.goalsLeft, 'goal')} left.`;
		case 'lostTrapped':
			return 'Lost: no cell left to move to.';
	}
	const where = `Row ${s.pos[0] + 1}, column ${s.pos[1] + 1}.`;
	const goals = s.goalsLeft === 0 ? 'All goals collected: head for the finish.' : `${plural(s.goalsLeft, 'goal')} left.`;
	const exits = `You can go ${list(s.moves.map((m) => direction(s.pos, m)))}.`;
	return `${where} ${goals} ${exits}`;
}
