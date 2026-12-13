<!--
	The maze board, shared by Play and Studio. Drawn in SVG so it stays sharp and light on phones.
	Shapes carry the meaning, not colour alone: goal = diamond, finish = flag, start = ring,
	trail = hatched wall, lit cell = outlined square, player = solid disc.
	It reports pointer activity as cell events and leaves the rules to its parent.
-->
<script lang="ts" module>
	import type { Pos } from './types';

	export type CellEvent = {
		pos: Pos;
		phase: 'down' | 'move' | 'up' | 'hover';
		pointerType: string;
	};
</script>

<script lang="ts">
	import { cellAt } from './geometry';
	import { posKey } from './types';

	let {
		rows,
		cell = 40,
		visited = [],
		lit = [],
		player,
		plan = [],
		solutions = [],
		locked = [],
		marks = [],
		cursor,
		showStart = true,
		label = 'Maze board',
		describedby,
		oncell,
		onkeydown,
		tabindex = 0,
		decorative = false
	}: {
		rows: string[];
		cell?: number;
		visited?: Pos[];
		lit?: Pos[];
		player?: Pos;
		plan?: Pos[];
		solutions?: Pos[][];
		locked?: Pos[];
		marks?: Pos[];
		/** The keyboard cursor, for editing without a pointer. */
		cursor?: Pos;
		showStart?: boolean;
		label?: string;
		describedby?: string;
		oncell?: (e: CellEvent) => void;
		onkeydown?: (e: KeyboardEvent) => void;
		tabindex?: number;
		/** A thumbnail: hidden from assistive tech and not focusable. */
		decorative?: boolean;
	} = $props();

	const nRows = $derived(rows.length);
	const nCols = $derived(rows[0]?.length ?? 0);
	const width = $derived(nCols * cell);
	const height = $derived(nRows * cell);

	const visitedSet = $derived(new Set(visited.map(posKey)));
	const litSet = $derived(new Set(lit.map(posKey)));
	const lockedSet = $derived(new Set(locked.map(posKey)));

	const center = (p: Pos) => `${p[1] * cell + cell / 2},${p[0] * cell + cell / 2}`;
	const planLine = $derived(player && plan.length ? [player, ...plan].map(center).join(' ') : '');
	const solutionDash = ['', '6 4', '2 4'];
	// Small boards (thumbnails) draw solid walls: gaps and rounding turn them into dots.
	const gap = $derived(cell >= 16 ? 1 : 0);
	const round = $derived(cell >= 16 ? cell * 0.18 : 0);

	let svg: SVGSVGElement;
	let last = '';

	function toCell(e: PointerEvent): Pos | null {
		const box = svg.getBoundingClientRect();
		return cellAt(e.clientX - box.left, e.clientY - box.top, box.width, box.height, nRows, nCols);
	}

	function emit(e: PointerEvent, phase: CellEvent['phase']) {
		const pos = toCell(e);
		if (!pos) return;
		const key = posKey(pos);
		if ((phase === 'move' || phase === 'hover') && key === last) return;
		last = key;
		oncell?.({ pos, phase, pointerType: e.pointerType });
	}

	function down(e: PointerEvent) {
		if (e.button !== 0) return;
		svg.setPointerCapture(e.pointerId);
		last = '';
		emit(e, 'down');
	}

	function move(e: PointerEvent) {
		emit(e, svg.hasPointerCapture(e.pointerId) ? 'move' : 'hover');
	}

	function up(e: PointerEvent) {
		if (svg.hasPointerCapture(e.pointerId)) svg.releasePointerCapture(e.pointerId);
		emit(e, 'up');
		last = '';
	}
</script>

<!-- role="application" is the right role for a keyboard-driven game board; the linter does not count it as interactive. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<svg
	bind:this={svg}
	class="board"
	viewBox="0 0 {width} {height}"
	width={width}
	height={height}
	role={decorative ? 'presentation' : 'application'}
	aria-hidden={decorative || undefined}
	aria-label={decorative ? undefined : label}
	aria-describedby={describedby}
	tabindex={decorative ? -1 : tabindex}
	onpointerdown={down}
	onpointermove={move}
	onpointerup={up}
	onpointercancel={up}
	onpointerleave={() => (last = '')}
	{onkeydown}
>
	<defs>
		<pattern id="trail" width="8" height="8" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
			<rect width="8" height="8" fill="var(--trail)" />
			<line x1="0" y1="0" x2="0" y2="8" stroke="var(--trail-hatch)" stroke-width="3" />
		</pattern>
	</defs>

	<rect class="floor" {width} {height} />

	{#each rows as row, r (r)}
		{#each row as ch, c (c)}
			{@const key = `${r},${c}`}
			{@const x = c * cell}
			{@const y = r * cell}
			{#if ch === '#'}
				<rect class="wall" x={x + gap} y={y + gap} width={cell - 2 * gap} height={cell - 2 * gap} rx={round} />
			{:else if visitedSet.has(key)}
				<rect class="trail" x={x + gap} y={y + gap} width={cell - 2 * gap} height={cell - 2 * gap} rx={round} />
			{:else}
				{#if litSet.has(key)}
					<rect class="lit" x={x + cell * 0.12} y={y + cell * 0.12} width={cell * 0.76} height={cell * 0.76} rx={cell * 0.16} />
				{/if}
				{#if ch === 'o'}
					<polygon
						class="goal"
						points="{x + cell / 2},{y + cell * 0.2} {x + cell * 0.8},{y + cell / 2} {x + cell / 2},{y + cell * 0.8} {x + cell * 0.2},{y + cell / 2}"
					/>
				{:else if ch === 'F'}
					<g class="finish">
						<line x1={x + cell * 0.32} y1={y + cell * 0.2} x2={x + cell * 0.32} y2={y + cell * 0.82} />
						<path d="M{x + cell * 0.32} {y + cell * 0.22} h{cell * 0.42} l-{cell * 0.1} {cell * 0.14} l{cell * 0.1} {cell * 0.14} h-{cell * 0.42}z" />
					</g>
				{:else if ch === 'S' && showStart}
					<circle class="start" cx={x + cell / 2} cy={y + cell / 2} r={cell * 0.22} />
				{/if}
			{/if}
			{#if lockedSet.has(key)}
				<rect class="locked" x={x + 2} y={y + 2} width={cell - 4} height={cell - 4} rx={cell * 0.16} />
			{/if}
		{/each}
	{/each}

	{#each marks as m (posKey(m))}
		<circle class="mark" cx={m[1] * cell + cell / 2} cy={m[0] * cell + cell / 2} r={cell * 0.42} />
	{/each}

	{#each solutions as path, i (i)}
		<polyline class="solution" points={path.map(center).join(' ')} stroke-dasharray={solutionDash[i % 3]} style:--n={i} />
	{/each}

	{#if planLine}
		<polyline class="plan" points={planLine} />
	{/if}

	{#if cursor}
		<rect class="cursor" x={cursor[1] * cell + 1.5} y={cursor[0] * cell + 1.5} width={cell - 3} height={cell - 3} rx={cell * 0.16} />
	{/if}

	{#if player}
		<circle class="player" r={cell * 0.3} style:transform="translate({player[1] * cell + cell / 2}px, {player[0] * cell + cell / 2}px)" />
	{/if}
</svg>

<style>
	.board {
		display: block;
		max-width: none;
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
		border-radius: var(--radius-m);
		cursor: pointer;
	}

	.floor {
		fill: var(--floor);
	}

	.wall {
		fill: var(--wall);
	}

	.trail {
		fill: url(#trail);
	}

	.lit {
		fill: color-mix(in srgb, var(--lit) 16%, transparent);
		stroke: var(--lit);
		stroke-width: 2.5;
		animation: breathe 2.4s var(--ease) infinite;
	}

	.goal {
		fill: var(--goal);
		stroke: color-mix(in srgb, var(--goal) 60%, black);
		stroke-width: 1.5;
	}

	.finish line {
		stroke: var(--finish);
		stroke-width: 2.5;
		stroke-linecap: round;
	}

	.finish path {
		fill: var(--finish);
	}

	.start {
		fill: none;
		stroke: var(--muted);
		stroke-width: 2.5;
	}

	.locked {
		fill: none;
		stroke: var(--locked);
		stroke-width: 2;
		stroke-dasharray: 4 3;
	}

	.cursor {
		fill: none;
		stroke: var(--plan);
		stroke-width: 3;
	}

	.mark {
		fill: none;
		stroke: var(--bad);
		stroke-width: 3;
	}

	.solution {
		fill: none;
		stroke: var(--plan);
		stroke-width: 3;
		stroke-linecap: round;
		stroke-linejoin: round;
		opacity: 0.85;
	}

	.plan {
		fill: none;
		stroke: var(--plan);
		stroke-width: 3;
		stroke-dasharray: 2 6;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.player {
		fill: var(--player);
		stroke: var(--surface);
		stroke-width: 2.5;
		transition: transform var(--fast) var(--ease);
	}

	@keyframes breathe {
		50% {
			fill: color-mix(in srgb, var(--lit) 30%, transparent);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.lit {
			animation: none;
		}
	}
</style>
