<script lang="ts">
	import Board, { type CellEvent } from '@maze/shared/Board.svelte';
	import { describeState } from '@maze/shared/a11y.ts';
	import { BUILTINS } from '@maze/shared/builtins.ts';
	import { fitCell } from '@maze/shared/geometry.ts';
	import { GameSession, type Direction, type StepEvent } from '@maze/shared/session.ts';
	import { decodeMaze, encodeMaze } from '@maze/shared/share.ts';
	import type { Maze } from '@maze/shared/types.ts';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { app, BASE } from '#lib/app.svelte.ts';
	import { loadCatalog, nextEntry } from '#lib/catalog.ts';
	import Maze3D from '#lib/Maze3D.svelte';

	let session = $state<GameSession | null>(null);
	let mazeId = $state('');
	let hint = $state('');
	let notFound = $state(false);
	let planning = $state(false);
	let announcement = $state('');
	let boxW = $state(0);
	let boxH = $state(0);
	let dialog = $state<HTMLDialogElement>();
	let copied = $state(false);
	// GameSession is a plain class; view is its reactive snapshot, refreshed after every change.
	type View = Pick<GameSession, 'maze' | 'state' | 'moves' | 'plan' | 'mode'>;
	let s = $state<View | null>(null);

	function refresh() {
		s = session ? { maze: session.maze, state: session.state, moves: [...session.moves], plan: [...session.plan], mode: session.mode } : null;
	}

	const play = $derived(s?.state);
	const maze = $derived(s?.maze);
	// The stage's padding (var(--space-2) each side) is not room for the board. Phones get a smaller
	// minimum cell, so boards up to ~18 columns still fit an iPhone's width instead of scrolling.
	const minCell = $derived(boxW && boxW < 600 ? 20 : 28);
	const cell = $derived(maze ? fitCell(boxW - 16, boxH - 16, maze.rows.length, maze.rows[0].length, minCell, 72) : 40);
	const over = $derived(play && play.status !== 'playing');
	const totalGoals = $derived(maze ? maze.rows.join('').split('o').length - 1 : 0);

	$effect(() => {
		const engine = app.engine;
		const store = app.store;
		if (!engine || !store) return;
		const params = page.url.searchParams;
		load(params.get('id'), params.get('m'));
	});

	async function load(id: string | null, code: string | null) {
		const { engine, store } = app;
		if (!engine || !store) return;
		let found: Maze | null = null;
		hint = '';
		if (code) {
			found = decodeMaze(code);
			id = found ? `shared-${code.slice(0, 24)}` : null;
			if (found && id && !(await store.getMaze(id))) {
				await store.applyRemote([{ id, name: found.name, maze: found, status: 'published', source: 'shared', updatedAt: Date.now() }]);
			}
		} else if (id) {
			const b = BUILTINS.find((x) => x.id === id);
			found = b?.maze ?? (await store.getMaze(id))?.maze ?? null;
			hint = b?.hint ?? '';
		}
		if (!found || !id) {
			notFound = true;
			return;
		}
		try {
			engine.analyze(found);
		} catch {
			notFound = true;
			return;
		}
		const progress = await store.getProgress(id);
		const resume = progress && progress.status === 'playing' ? progress.moves : [];
		mazeId = id;
		session = new GameSession(engine, found, { mode: app.settings.mode }, resume);
		planning = false;
		announcement = describeState(session.state);
		refresh();
	}

	function changed(event: StepEvent | null) {
		if (!session || !event) return;
		refresh();
		announcement = describeState(session.state);
		buzz(event);
		save();
		// Wait before the dialog: you see your last step land, and the tap that ended the game
		// cannot fall through as a click on the dialog's buttons (a ghost click on phones).
		if (session.state.status !== 'playing') setTimeout(() => dialog?.showModal(), 450);
	}

	function buzz(event: StepEvent) {
		if (!app.settings.haptics || !('vibrate' in navigator)) return;
		const patterns: Record<StepEvent, number | number[]> = {
			move: 8,
			goal: [18, 30, 18],
			won: [20, 40, 20, 40, 60],
			lostFinishEarly: [60, 40, 60],
			lostTrapped: [60, 40, 60]
		};
		navigator.vibrate(patterns[event]);
	}

	async function save() {
		if (!session || !app.store) return;
		const prev = await app.store.getProgress(mazeId);
		const won = session.state.status === 'won';
		await app.store.saveProgress({
			mazeId,
			moves: $state.snapshot(session.moves) as [number, number][],
			status: prev?.status === 'won' && !won ? 'won' : session.state.status,
			solvedAt: won ? Date.now() : prev?.solvedAt,
			bestMoves: won ? Math.min(prev?.bestMoves ?? Infinity, session.moves.length) : prev?.bestMoves
		});
	}

	function onCell(e: CellEvent) {
		if (!session || over) return;
		const hover = app.settings.input === 'hover' && e.pointerType === 'mouse';
		if (planning) {
			if (e.phase === 'down' || e.phase === 'move') {
				if (session.planTo(e.pos)) refresh();
			}
			return;
		}
		if (e.phase === 'down' || e.phase === 'move' || (hover && e.phase === 'hover')) {
			changed(session.step(e.pos));
		}
	}

	const KEYS: Record<string, Direction> = {
		ArrowUp: 'up',
		ArrowDown: 'down',
		ArrowLeft: 'left',
		ArrowRight: 'right',
		w: 'up',
		s: 'down',
		a: 'left',
		d: 'right'
	};

	function onKey(e: KeyboardEvent) {
		if (!session) return;
		const dir = KEYS[e.key];
		if (dir) {
			e.preventDefault();
			if (!over) changed(session.stepDir(dir));
		} else if (e.key === 'p') {
			togglePlan();
		} else if (e.key === 'Enter' && session.plan.length) {
			changed(session.walkPlan());
		} else if ((e.key === 'u' || e.key === 'Backspace') && session.mode === 'relaxed') {
			undo();
		}
	}

	function togglePlan() {
		planning = !planning;
		if (!planning) session?.clearPlan();
		refresh();
	}

	function undo() {
		if (session?.undo()) {
			dialog?.close();
			refresh();
			announcement = describeState(session.state);
			save();
		}
	}

	function restart() {
		dialog?.close();
		session?.restart();
		planning = false;
		refresh();
		if (session) announcement = describeState(session.state);
		save();
	}

	async function next() {
		dialog?.close();
		if (!app.store) return;
		const n = nextEntry(await loadCatalog(app.store), mazeId);
		await goto(n ? `${BASE}/play?id=${encodeURIComponent(n.id)}` : `${BASE}/`);
	}

	async function share() {
		if (!maze) return;
		const url = `${location.origin}${BASE}/play?m=${encodeMaze(maze)}`;
		if (navigator.share) {
			await navigator.share({ title: `Maze: ${maze.name}`, url }).catch(() => {});
		} else {
			await navigator.clipboard.writeText(url);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		}
	}

	const endTitle = $derived(
		play?.status === 'won' ? 'Solved' : play?.status === 'lostFinishEarly' ? 'Too early' : 'Trapped'
	);
	const endText = $derived(
		!play
			? ''
			: play.status === 'won'
				? `Every goal collected, in ${s?.moves.length} steps.`
				: play.status === 'lostFinishEarly'
					? `You reached the finish with ${play.goalsLeft} ${play.goalsLeft === 1 ? 'goal' : 'goals'} left.`
					: 'No cell left to move to. Every cell behind you is a wall now.'
	);
</script>

<svelte:head>
	<title>{maze ? `${maze.name} · Maze` : 'Maze'}</title>
</svelte:head>

<div class="screen">
	<header class="bar">
		<a class="btn ghost" href="{BASE}/" aria-label="All mazes">
			<svg width="20" height="20" viewBox="0 0 20 20" aria-hidden="true"><path d="M12.5 4 6.5 10l6 6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
		</a>
		<h1>{maze?.name ?? ''}</h1>
		{#if play}
			<p class="goals" aria-label="{totalGoals - play.goalsLeft} of {totalGoals} goals collected">
				{#each { length: totalGoals } as _, i (i)}
					<span class="gem" class:got={i < totalGoals - play.goalsLeft} aria-hidden="true"></span>
				{/each}
			</p>
		{/if}
	</header>

	<main id="main" class="stage" bind:clientWidth={boxW} bind:clientHeight={boxH}>
		{#if notFound}
			<div class="card notice">
				<h2>This maze is not on this device</h2>
				<p>It may not have synced yet, or the link is broken.</p>
				<a class="btn primary" href="{BASE}/">See all mazes</a>
			</div>
		{:else if s && play && maze}
			{#if hint && s.moves.length === 0}
				<p class="hint">{hint}</p>
			{/if}
			{#if app.settings.view === '3d'}
				<Maze3D {maze} state={play} oncell={onCell} onkeydown={onKey} />
			{:else}
				<div class="scroll">
					<Board
						rows={maze.rows}
						{cell}
						visited={play.visited}
						lit={over || planning ? [] : play.moves}
						player={play.pos}
						plan={s.plan}
						showStart={false}
						label="Maze {maze.name}. Use the arrow keys to move."
						describedby="status"
						oncell={onCell}
						onkeydown={onKey}
					/>
				</div>
			{/if}
		{/if}
		<p id="status" class="visually-hidden" aria-live="polite">{announcement}</p>
	</main>

	{#if s && play}
		<nav class="tools" aria-label="Game tools">
			<button class="btn" aria-pressed={planning} onclick={togglePlan} disabled={over} title="Sketch a route without moving (P)">
				<svg width="18" height="18" viewBox="0 0 20 20" aria-hidden="true"><path d="M3 17l1-4L14 3l3 3L7 16zM12 5l3 3" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" /></svg>
				Plan
			</button>
			{#if s.plan.length}
				<button class="btn" onclick={() => changed(session?.walkPlan() ?? null)} title="Take the next planned step (Enter)">Walk</button>
			{/if}
			{#if s.mode === 'relaxed'}
				<button class="btn" onclick={undo} disabled={s.moves.length === 0} title="Undo (U)">Undo</button>
			{/if}
			<button class="btn" onclick={restart} disabled={s.moves.length === 0}>Restart</button>
			<button class="btn" onclick={() => app.saveSettings({ view: app.settings.view === '2d' ? '3d' : '2d' })} aria-label="Switch to {app.settings.view === '2d' ? '3D' : '2D'} view">
				{app.settings.view === '2d' ? '3D' : '2D'}
			</button>
			<button class="btn ghost" onclick={share}>{copied ? 'Link copied' : 'Share'}</button>
		</nav>
	{/if}
</div>

<dialog bind:this={dialog} class="card end" aria-labelledby="end-title">
	<h2 id="end-title">{endTitle}</h2>
	<p>{endText}</p>
	<div class="end-actions">
		{#if play?.status === 'won'}
			<button class="btn primary" onclick={next}>Next maze</button>
			<button class="btn" onclick={restart}>Play again</button>
		{:else}
			<button class="btn primary" onclick={restart}>Try again</button>
			{#if s?.mode === 'relaxed'}
				<button class="btn" onclick={undo}>Undo last step</button>
			{/if}
		{/if}
		<button class="btn ghost" onclick={() => dialog?.close()}>Look at the board</button>
	</div>
</dialog>

<style>
	.screen {
		display: grid;
		grid-template-rows: auto 1fr auto;
		height: 100dvh;
	}

	.bar {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: calc(var(--space-2) + env(safe-area-inset-top)) var(--space-3) var(--space-2);
	}

	.bar h1 {
		flex: 1;
		font-size: 18px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.goals {
		display: flex;
		gap: 6px;
		margin: 0;
	}

	.gem {
		width: 14px;
		height: 14px;
		transform: rotate(45deg) scale(0.8);
		border: 2px solid var(--goal);
		border-radius: 2px;
		transition: background var(--fast) var(--ease);
	}

	.gem.got {
		background: var(--goal);
	}

	.stage {
		position: relative;
		min-height: 0;
		min-width: 0;
		display: grid;
		/* minmax(0, …) keeps a board wider than the screen from stretching the track (and being
		   clipped on both sides): it stays in the stage and scrolls instead. */
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: minmax(0, 1fr);
		place-items: center;
		padding: var(--space-2);
	}

	.scroll {
		max-width: 100%;
		max-height: 100%;
		overflow: auto;
		overscroll-behavior: contain;
	}

	.hint {
		position: absolute;
		top: var(--space-2);
		left: 50%;
		transform: translateX(-50%);
		margin: 0;
		padding: var(--space-2) var(--space-4);
		border-radius: 999px;
		background: var(--surface);
		box-shadow: var(--shadow);
		font-size: 14px;
		font-weight: 600;
		width: max-content;
		max-width: calc(100% - var(--space-5));
		text-align: center;
		z-index: 2;
	}

	.tools {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-2);
		padding: var(--space-2) var(--space-3) calc(var(--space-3) + env(safe-area-inset-bottom));
	}

	.notice {
		display: grid;
		gap: var(--space-3);
		justify-items: start;
		max-width: 420px;
		padding: var(--space-5);
	}

	.notice p {
		margin: 0;
		color: var(--muted);
	}

	.end {
		max-width: min(420px, calc(100vw - 32px));
		padding: var(--space-5);
		color: var(--ink);
	}

	.end::backdrop {
		background: rgb(0 0 0 / 0.35);
		backdrop-filter: blur(2px);
	}

	.end h2 {
		font-size: 28px;
	}

	.end p {
		color: var(--muted);
	}

	.end-actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	@media (max-width: 480px) {
		.end-actions .btn {
			flex: 1 1 100%;
		}
	}
</style>
