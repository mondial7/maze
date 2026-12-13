<script lang="ts">
	import Board, { type CellEvent } from '@maze/shared/Board.svelte';
	import { fitCell } from '@maze/shared/geometry.ts';
	import type { MazeRecord } from '@maze/shared/store.ts';
	import type { CellChar, Maze, Params, Pos, Report } from '@maze/shared/types.ts';
	import { ApiError, type Critique, type DesignResult } from '@maze/shared/api.ts';
	import { page } from '$app/state';
	import { studio, BASE } from '#lib/studio.svelte.ts';
	import { EditorDoc, type Side } from '#lib/editor.ts';
	import SyncStatus from '#lib/SyncStatus.svelte';

	type Tool = CellChar | 'lock' | 'pan';
	const TOOLS: { id: Tool; label: string; key: string }[] = [
		{ id: '#', label: 'Wall', key: '1' },
		{ id: '.', label: 'Path', key: '2' },
		{ id: 'o', label: 'Goal', key: '3' },
		{ id: 'S', label: 'Start', key: '4' },
		{ id: 'F', label: 'Finish', key: '5' },
		{ id: 'lock', label: 'Lock', key: 'l' },
		{ id: 'pan', label: 'Move', key: 'm' }
	];

	let record = $state<MazeRecord | null>(null);
	let doc: EditorDoc | null = null;
	let rows = $state<string[]>([]);
	let locked = $state<Pos[]>([]);
	let canUndo = $state(false);
	let canRedo = $state(false);
	let name = $state('');
	let tool = $state<Tool>('#');
	let zoom = $state(0); // 0 = fit
	let cursor = $state<Pos>([1, 1]);
	let boxW = $state(0);
	let boxH = $state(0);
	let missing = $state(false);

	let report = $state<Report | null>(null);
	let analyzeError = $state('');
	let showSolutions = $state(false);
	let solutions = $state<Pos[][]>([]);
	let panel = $state<'check' | 'generate' | 'ai' | 'size'>('check');

	let params = $state<Params>({ rows: 11, cols: 11, goals: 3, minSolutions: 1, maxSolutions: 1, length: 0.8, decoys: 0.5, seed: 1 });
	let keepLocked = $state(true);
	let generating = $state(false);
	let genError = $state('');

	let brief = $state('');
	let instruction = $state('');
	let aiBusy = $state('');
	let aiError = $state('');
	let critique = $state<Critique | null>(null);
	let marks = $state<Pos[]>([]);
	let proposal = $state<DesignResult | null>(null);
	let publishMessage = $state('');

	const maze = $derived<Maze>({ v: 1, name, rows });
	const fit = $derived(rows.length ? fitCell(boxW - 8, boxH - 8, rows.length, rows[0].length, 18, 56) : 32);
	const cell = $derived(zoom || fit);
	const solutionsOk = $derived(!!report && report.solutions >= 1 && report.solutions <= 3);

	$effect(() => {
		const store = studio.store;
		const id = page.url.searchParams.get('id');
		if (!store || !id) return;
		store.getMaze(id).then((r) => {
			if (!r || r.deleted) return void (missing = true);
			record = r;
			doc = new EditorDoc(r.maze.rows, r.locked ?? []);
			name = r.name;
			params = { ...params, rows: r.maze.rows.length, cols: r.maze.rows[0].length };
			refresh(false);
		});
	});

	/** Pulls the doc's state into the reactive view, then analyses and saves. */
	function refresh(changed = true) {
		if (!doc) return;
		rows = [...doc.rows];
		locked = doc.lockedPositions();
		canUndo = doc.canUndo();
		canRedo = doc.canRedo();
		cursor = [Math.min(cursor[0], rows.length - 1), Math.min(cursor[1], rows[0].length - 1)];
		analyzeSoon();
		if (changed) saveSoon();
	}

	let analyzeTimer: ReturnType<typeof setTimeout>;
	let analyzeRun = 0;
	function analyzeSoon() {
		clearTimeout(analyzeTimer);
		analyzeTimer = setTimeout(async () => {
			const engine = studio.engine;
			if (!engine) return;
			const run = ++analyzeRun;
			try {
				const r = await engine.analyze(maze);
				const paths = showSolutions && r.solutions > 0 ? await engine.solve(maze, 3) : [];
				if (run !== analyzeRun) return;
				report = r;
				solutions = paths;
				analyzeError = '';
			} catch (e) {
				if (run !== analyzeRun) return;
				report = null;
				solutions = [];
				analyzeError = e instanceof Error ? e.message : String(e);
			}
		}, 120);
	}

	let saveTimer: ReturnType<typeof setTimeout>;
	function saveSoon() {
		clearTimeout(saveTimer);
		saveTimer = setTimeout(() => {
			if (!record || !doc) return;
			// Any edit takes a published maze back to draft until it is published again.
			record = { ...record, name, maze: { v: 1, name, rows: [...doc.rows] }, locked: doc.lockedPositions(), status: 'draft' };
			studio.save($state.snapshot(record) as MazeRecord);
		}, 400);
	}

	function apply(p: Pos) {
		if (!doc) return;
		if (tool === 'lock') doc.toggleLock(p);
		else if (tool !== 'pan') doc.paint(p, tool);
		refresh();
	}

	let lockStroke: Set<string> | null = null;
	function onCell(e: CellEvent) {
		if (!doc || tool === 'pan') return;
		if (e.phase === 'down') {
			doc.beginStroke();
			lockStroke = new Set();
		}
		if (e.phase === 'down' || e.phase === 'move') {
			// A lock stroke toggles each cell once, however the finger wanders.
			const k = `${e.pos[0]},${e.pos[1]}`;
			if (tool === 'lock' && lockStroke?.has(k)) return;
			lockStroke?.add(k);
			cursor = e.pos;
			apply(e.pos);
		}
		if (e.phase === 'up') {
			doc.endStroke();
			lockStroke = null;
			refresh(false);
		}
	}

	const ARROWS: Record<string, Pos> = { ArrowUp: [-1, 0], ArrowDown: [1, 0], ArrowLeft: [0, -1], ArrowRight: [0, 1] };
	function onBoardKey(e: KeyboardEvent) {
		const d = ARROWS[e.key];
		if (d) {
			e.preventDefault();
			cursor = [Math.max(0, Math.min(rows.length - 1, cursor[0] + d[0])), Math.max(0, Math.min(rows[0].length - 1, cursor[1] + d[1]))];
			if (e.shiftKey) apply(cursor);
		} else if (e.key === ' ' || e.key === 'Enter') {
			e.preventDefault();
			apply(cursor);
		}
	}

	function onWindowKey(e: KeyboardEvent) {
		const target = e.target as HTMLElement;
		if (target.closest('input, textarea, select')) return;
		const mod = e.metaKey || e.ctrlKey;
		if (mod && e.key.toLowerCase() === 'z') {
			e.preventDefault();
			e.shiftKey ? redo() : undo();
			return;
		}
		if (mod || e.altKey) return;
		const t = TOOLS.find((x) => x.key === e.key.toLowerCase());
		if (t) tool = t.id;
	}

	function undo() {
		if (doc?.undo()) refresh();
	}

	function redo() {
		if (doc?.redo()) refresh();
	}

	function resize(side: Side, delta: 1 | -1) {
		if (doc?.resize(side, delta)) refresh();
	}

	function rename() {
		saveSoon();
	}

	$effect(() => {
		void showSolutions;
		analyzeSoon();
	});

	async function generate() {
		if (!studio.engine || !doc) return;
		generating = true;
		genError = '';
		try {
			const { maze: m } = await studio.engine.generate($state.snapshot(params), keepLocked ? doc.lockedCells() : []);
			doc.replace(m.rows);
			refresh();
		} catch (e) {
			genError = e instanceof Error ? e.message : String(e);
		} finally {
			generating = false;
		}
	}

	function reroll() {
		params.seed = Math.floor(Math.random() * 1_000_000);
		generate();
	}

	function aiFailed(e: unknown) {
		aiError = e instanceof ApiError && e.status === 503 ? `${e.message}. Set it up on the server to use this.` : e instanceof Error ? e.message : String(e);
	}

	async function fromBrief() {
		aiBusy = 'brief';
		aiError = '';
		try {
			const p = await studio.api.brief(brief);
			params = { ...params, ...p, seed: p.seed || params.seed };
			panel = 'generate';
			await generate();
		} catch (e) {
			aiFailed(e);
		} finally {
			aiBusy = '';
		}
	}

	async function askDesigner() {
		if (!doc) return;
		aiBusy = 'design';
		aiError = '';
		proposal = null;
		try {
			proposal = await studio.api.design({
				maze: $state.snapshot(maze) as Maze,
				instruction,
				locked: doc.lockedPositions().map(([row, col]) => ({ row, col })),
				minSolutions: params.minSolutions,
				maxSolutions: params.maxSolutions
			});
		} catch (e) {
			aiFailed(e);
		} finally {
			aiBusy = '';
		}
	}

	function acceptProposal() {
		if (!proposal || !doc) return;
		doc.replace(proposal.maze.rows);
		proposal = null;
		refresh();
	}

	async function askCritic() {
		aiBusy = 'critic';
		aiError = '';
		try {
			critique = await studio.api.critique($state.snapshot(maze) as Maze);
		} catch (e) {
			aiFailed(e);
		} finally {
			aiBusy = '';
		}
	}

	async function publish(on: boolean) {
		if (!record) return;
		publishMessage = '';
		try {
			clearTimeout(saveTimer);
			await studio.save({ ...($state.snapshot(record) as MazeRecord), name, maze: $state.snapshot(maze) as Maze, locked: doc?.lockedPositions() });
			await studio.syncNow();
			await (on ? studio.api.publish(record.id) : studio.api.unpublish(record.id));
			record = { ...record, status: on ? 'published' : 'draft' };
			await studio.store?.applyRemote([{ ...($state.snapshot(record) as MazeRecord), updatedAt: Date.now() }]);
			publishMessage = on ? 'Published: it is in the Play library now.' : 'Back to draft.';
		} catch (e) {
			publishMessage = e instanceof Error ? e.message : String(e);
		}
	}

	const PANELS = ['check', 'generate', 'ai', 'size'] as const;
	function onTabKey(e: KeyboardEvent) {
		const step = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
		if (!step) return;
		e.preventDefault();
		panel = PANELS[(PANELS.indexOf(panel) + step + PANELS.length) % PANELS.length];
		requestAnimationFrame(() => document.getElementById(`tab-${panel}`)?.focus());
	}

	const pct = (n: number) => `${Math.round(n * 100)}%`;
</script>

<svelte:window onkeydown={onWindowKey} />

<svelte:head>
	<title>{name || 'Editor'} · Maze Studio</title>
</svelte:head>

{#if missing}
	<main id="main" class="missing">
		<h1>This maze is not on this device</h1>
		<a class="btn primary" href="{BASE}/">Back to your mazes</a>
	</main>
{:else}
	<div class="editor">
		<header class="bar">
			<a class="btn ghost" href="{BASE}/" aria-label="Your mazes">
				<svg width="20" height="20" viewBox="0 0 20 20" aria-hidden="true"><path d="M12.5 4 6.5 10l6 6" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
			</a>
			<label class="name">
				<span class="visually-hidden">Maze name</span>
				<input bind:value={name} oninput={rename} maxlength="60" />
			</label>
			<button class="btn ghost" onclick={undo} disabled={!canUndo} aria-label="Undo" title="Undo (Ctrl/Cmd+Z)">
				<svg width="18" height="18" viewBox="0 0 20 20" aria-hidden="true"><path d="M7 5 3 9l4 4M3 9h9a5 5 0 0 1 0 10h-2" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
			</button>
			<button class="btn ghost" onclick={redo} disabled={!canRedo} aria-label="Redo" title="Redo (Shift+Ctrl/Cmd+Z)">
				<svg width="18" height="18" viewBox="0 0 20 20" aria-hidden="true"><path d="M13 5l4 4-4 4M17 9H8a5 5 0 0 0 0 10h2" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
			</button>
			<a class="btn" href="/play?id={record?.id ?? ''}" target="_blank" rel="noopener">Test play</a>
		</header>

		<section class="canvas" bind:clientWidth={boxW} bind:clientHeight={boxH} aria-label="Board">
			<div class="scroll" class:pan={tool === 'pan'}>
				{#if rows.length}
					<Board
						{rows}
						{cell}
						{locked}
						{marks}
						{cursor}
						solutions={showSolutions ? solutions : []}
						label="Maze editor. Arrow keys move the cursor, Space paints with the current tool, Shift+arrows paints while moving."
						oncell={onCell}
						onkeydown={onBoardKey}
					/>
				{/if}
			</div>
			<div class="zoom" role="group" aria-label="Zoom">
				<button class="btn" onclick={() => (zoom = Math.max(12, cell - 6))} aria-label="Zoom out">−</button>
				<button class="btn" onclick={() => (zoom = 0)} aria-pressed={zoom === 0}>Fit</button>
				<button class="btn" onclick={() => (zoom = Math.min(96, cell + 6))} aria-label="Zoom in">+</button>
			</div>
		</section>

		<div class="tools" role="toolbar" aria-label="Paint tool">
			{#each TOOLS as t (t.id)}
				<button class="tool" aria-pressed={tool === t.id} onclick={() => (tool = t.id)} title="{t.label} ({t.key.toUpperCase()})">
					<svg width="22" height="22" viewBox="0 0 22 22" aria-hidden="true">
						{#if t.id === '#'}<rect x="3" y="3" width="16" height="16" rx="3" fill="var(--wall)" />
						{:else if t.id === '.'}<rect x="3" y="3" width="16" height="16" rx="3" fill="var(--floor)" stroke="var(--line)" stroke-width="1.5" />
						{:else if t.id === 'o'}<polygon points="11,3 19,11 11,19 3,11" fill="var(--goal)" />
						{:else if t.id === 'S'}<circle cx="11" cy="11" r="6" fill="none" stroke="var(--muted)" stroke-width="2.5" />
						{:else if t.id === 'F'}<path d="M6 3v16M6 4h10l-3 4 3 4H6" fill="var(--finish)" stroke="var(--finish)" stroke-width="2" stroke-linejoin="round" />
						{:else if t.id === 'lock'}<rect x="3" y="3" width="16" height="16" rx="3" fill="none" stroke="var(--locked)" stroke-width="2" stroke-dasharray="4 3" />
						{:else}<path d="M11 2v18M2 11h18M11 2l-3 3m3-3 3 3M11 20l-3-3m3 3 3-3M2 11l3-3m-3 3 3 3M20 11l-3-3m3 3-3 3" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />{/if}
					</svg>
					<span>{t.label}</span>
				</button>
			{/each}
		</div>

		<aside class="side">
			<div class="tabs" role="tablist" aria-label="Panels" tabindex="-1" onkeydown={onTabKey}>
				{#each [['check', 'Check'], ['generate', 'Generate'], ['ai', 'AI'], ['size', 'Size']] as [id, label] (id)}
					<button role="tab" id="tab-{id}" aria-selected={panel === id} tabindex={panel === id ? 0 : -1} aria-controls="panel-{id}" onclick={() => (panel = id as typeof panel)}>{label}</button>
				{/each}
			</div>

			{#if panel === 'check'}
				<div id="panel-check" role="tabpanel" aria-labelledby="tab-check" class="panel">
					<div class="verdict" class:ok={solutionsOk} class:bad={!solutionsOk} aria-live="polite">
						{#if analyzeError}
							<strong>Not a valid maze yet</strong>
							<span>{analyzeError}</span>
						{:else if !report}
							<strong>Checking…</strong>
						{:else if report.solutions === 0}
							<strong>✕ No solution</strong>
							<span>Nobody can finish this maze as it stands.</span>
						{:else if report.solutions > 3}
							<strong>⚠ More than 3 solutions</strong>
							<span>Mazes may have 1 to 3. Close a loop or two.</span>
						{:else}
							<strong>✓ {report.solutions} {report.solutions === 1 ? 'solution' : 'solutions'}</strong>
							<span>Ready to publish.</span>
						{/if}
					</div>
					{#if report && report.solutions > 0}
						<dl class="stats">
							<div><dt>Path</dt><dd>{report.pathCells} cells</dd></div>
							<div><dt>Coverage</dt><dd>{pct(report.coverage)}</dd></div>
							<div><dt>Decoy cells</dt><dd>{report.decoyCells}</dd></div>
							<div><dt>Choices on the way</dt><dd>{report.decisions}</dd></div>
							<div><dt>Difficulty</dt><dd>{report.difficulty}</dd></div>
							{#if !report.complete}<div><dt>Search</dt><dd>stopped early: board too open</dd></div>{/if}
						</dl>
					{/if}
					<label class="check">
						<input type="checkbox" bind:checked={showSolutions} disabled={!report || report.solutions === 0} />
						Show solutions on the board
					</label>

					<div class="publish">
						{#if record?.status === 'published'}
							<button class="btn" onclick={() => publish(false)} disabled={!studio.connected}>Unpublish</button>
						{:else}
							<button class="btn primary" onclick={() => publish(true)} disabled={!studio.connected || !solutionsOk}>Publish to the library</button>
						{/if}
						{#if !studio.connected}<p class="help">Publishing needs a connection and the server token in Settings.</p>{/if}
						{#if publishMessage}<p role="status">{publishMessage}</p>{/if}
					</div>
					<SyncStatus />
				</div>
			{:else if panel === 'generate'}
				<div id="panel-generate" role="tabpanel" aria-labelledby="tab-generate" class="panel">
					<p class="help">Builds a maze solution first, checked by the solver. Works offline.</p>
					<div class="grid2">
						<label class="field">Rows <input type="number" min="5" max="41" bind:value={params.rows} /></label>
						<label class="field">Columns <input type="number" min="5" max="41" bind:value={params.cols} /></label>
						<label class="field">Goals <input type="number" min="0" max="20" bind:value={params.goals} /></label>
						<label class="field">Seed <input type="number" min="0" bind:value={params.seed} /></label>
						<label class="field">Fewest solutions
							<select bind:value={params.minSolutions}>{#each [1, 2, 3] as n (n)}<option value={n}>{n}</option>{/each}</select>
						</label>
						<label class="field">Most solutions
							<select bind:value={params.maxSolutions}>{#each [1, 2, 3] as n (n)}<option value={n}>{n}</option>{/each}</select>
						</label>
					</div>
					<label class="field">Route length: {pct(params.length)} of the longest
						<input type="range" min="0" max="1" step="0.05" bind:value={params.length} />
					</label>
					<label class="field">Decoys: {pct(params.decoys)} of side branches kept
						<input type="range" min="0" max="1" step="0.05" bind:value={params.decoys} />
					</label>
					<label class="check"><input type="checkbox" bind:checked={keepLocked} /> Keep my locked cells ({locked.length})</label>
					<div class="row">
						<button class="btn primary" onclick={generate} disabled={generating}>{generating ? 'Generating…' : 'Generate'}</button>
						<button class="btn" onclick={reroll} disabled={generating}>New seed</button>
					</div>
					{#if genError}<p class="err" role="alert">{genError}</p>{/if}
					<p class="help">Generating replaces the board. Undo brings yours back.</p>
				</div>
			{:else if panel === 'ai'}
				<div id="panel-ai" role="tabpanel" aria-labelledby="tab-ai" class="panel">
					{#if !studio.connected}
						<p class="notice">AI needs a connection and the server token. Everything else in the Studio works offline. <a href="{BASE}/settings">Settings</a></p>
					{/if}
					<label class="field">Describe a maze
						<textarea rows="3" bind:value={brief} placeholder="A hard 15×15 with a long spiral and a tempting decoy room in the bottom left"></textarea>
					</label>
					<button class="btn" onclick={fromBrief} disabled={!studio.connected || !brief.trim() || !!aiBusy}>{aiBusy === 'brief' ? 'Thinking…' : 'Generate from the description'}</button>

					<label class="field">Ask the designer to change this maze
						<textarea rows="3" bind:value={instruction} placeholder="Make the top half a decoy, keep my locked cells"></textarea>
					</label>
					<button class="btn" onclick={askDesigner} disabled={!studio.connected || !instruction.trim() || !!aiBusy}>{aiBusy === 'design' ? 'Designing… (the solver checks every step)' : 'Ask the designer'}</button>

					{#if proposal}
						<div class="card proposal">
							<Board rows={proposal.maze.rows} cell={Math.max(6, Math.floor(260 / Math.max(proposal.maze.rows.length, proposal.maze.rows[0].length)))} decorative />
							<p><strong>{proposal.ok ? 'Meets the target' : 'Closest it got'}</strong>: {proposal.report.solutions} solutions, {proposal.report.difficulty}. {proposal.notes}</p>
							<div class="row">
								<button class="btn primary" onclick={acceptProposal}>Use this</button>
								<button class="btn ghost" onclick={() => (proposal = null)}>Drop</button>
							</div>
						</div>
					{/if}

					<button class="btn" onclick={askCritic} disabled={!studio.connected || !!aiBusy}>{aiBusy === 'critic' ? 'Reading the maze…' : 'Critique this maze'}</button>
					{#if critique}
						<div class="card critique">
							<p>{critique.summary}</p>
							<ul>
								{#each critique.suggestions as sg, i (i)}
									<li>
										<button class="link" onclick={() => (marks = sg.cells.map((c) => [c.row, c.col] as Pos))}>{sg.text}</button>
									</li>
								{/each}
							</ul>
							{#if marks.length}<button class="btn ghost" onclick={() => (marks = [])}>Clear marks</button>{/if}
						</div>
					{/if}
					{#if aiError}<p class="err" role="alert">{aiError}</p>{/if}
				</div>
			{:else}
				<div id="panel-size" role="tabpanel" aria-labelledby="tab-size" class="panel">
					<p class="help">{rows.length} rows × {rows[0]?.length ?? 0} columns. New rows and columns start as wall.</p>
					{#each [['top', 'Top'], ['bottom', 'Bottom'], ['left', 'Left'], ['right', 'Right']] as [side, label] (side)}
						<div class="size-row">
							<span>{label}</span>
							<button class="btn" onclick={() => resize(side as Side, -1)} aria-label="Remove a {side === 'top' || side === 'bottom' ? 'row' : 'column'} at the {side}">−</button>
							<button class="btn" onclick={() => resize(side as Side, 1)} aria-label="Add a {side === 'top' || side === 'bottom' ? 'row' : 'column'} at the {side}">+</button>
						</div>
					{/each}
				</div>
			{/if}
		</aside>
	</div>
{/if}

<style>
	.editor {
		display: grid;
		height: 100dvh;
		grid-template-columns: 1fr minmax(320px, 380px);
		grid-template-rows: auto 1fr auto;
		grid-template-areas: 'bar side' 'canvas side' 'tools side';
	}

	.bar {
		grid-area: bar;
		display: flex;
		align-items: center;
		gap: var(--space-1);
		padding: calc(var(--space-2) + env(safe-area-inset-top)) var(--space-3) var(--space-2);
	}

	.name {
		flex: 1;
		min-width: 0;
	}

	.name input {
		width: 100%;
		min-height: var(--tap);
		padding: 0 var(--space-2);
		border: 1px solid transparent;
		border-radius: var(--radius-s);
		background: transparent;
		color: var(--ink);
		font: inherit;
		font-size: 18px;
		font-weight: 700;
	}

	.name input:hover,
	.name input:focus {
		border-color: var(--line);
		background: var(--surface);
	}

	.canvas {
		grid-area: canvas;
		position: relative;
		min-height: 0;
		display: grid;
		place-items: center;
		padding: var(--space-2);
	}

	.scroll {
		max-width: 100%;
		max-height: 100%;
		overflow: auto;
		overscroll-behavior: contain;
	}

	.scroll.pan :global(.board) {
		touch-action: pan-x pan-y;
		cursor: grab;
	}

	.zoom {
		position: absolute;
		right: var(--space-3);
		bottom: var(--space-3);
		display: flex;
		gap: var(--space-1);
		background: color-mix(in srgb, var(--bg) 80%, transparent);
		border-radius: var(--radius-m);
		padding: var(--space-1);
	}

	.tools {
		grid-area: tools;
		display: flex;
		justify-content: center;
		gap: var(--space-1);
		padding: var(--space-2) var(--space-2) calc(var(--space-2) + env(safe-area-inset-bottom));
		overflow-x: auto;
	}

	.tool {
		display: grid;
		justify-items: center;
		gap: 2px;
		min-width: 56px;
		min-height: 56px;
		padding: var(--space-1) var(--space-2);
		border: 1px solid transparent;
		border-radius: var(--radius-m);
		background: transparent;
		color: var(--ink);
		font: inherit;
		font-size: 12px;
		font-weight: 600;
		cursor: pointer;
		touch-action: manipulation;
		transition: background var(--fast) var(--ease);
	}

	.tool:hover {
		background: var(--surface-2);
	}

	.tool[aria-pressed='true'] {
		background: var(--surface);
		border-color: var(--ink);
		box-shadow: var(--shadow);
	}

	.side {
		grid-area: side;
		border-left: 1px solid var(--line);
		background: var(--surface);
		overflow-y: auto;
		padding-bottom: env(safe-area-inset-bottom);
	}

	.tabs {
		position: sticky;
		top: 0;
		display: flex;
		background: var(--surface);
		border-bottom: 1px solid var(--line);
		z-index: 1;
	}

	.tabs button {
		flex: 1;
		min-height: var(--tap);
		border: 0;
		border-bottom: 3px solid transparent;
		background: none;
		color: var(--muted);
		font: inherit;
		font-weight: 700;
		cursor: pointer;
	}

	.tabs button[aria-selected='true'] {
		color: var(--ink);
		border-bottom-color: var(--ink);
	}

	.panel {
		display: grid;
		gap: var(--space-3);
		padding: var(--space-4);
	}

	.verdict {
		display: grid;
		gap: 2px;
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-m);
		border: 2px solid var(--line);
	}

	.verdict.ok {
		border-color: var(--ok);
	}

	.verdict.bad {
		border-color: var(--bad);
	}

	.verdict strong {
		font-size: 18px;
	}

	.verdict span {
		color: var(--muted);
		font-size: 14px;
	}

	.stats {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-2);
		margin: 0;
	}

	.stats div {
		padding: var(--space-2) var(--space-3);
		background: var(--surface-2);
		border-radius: var(--radius-s);
	}

	.stats dt {
		font-size: 12px;
		color: var(--muted);
	}

	.stats dd {
		margin: 0;
		font-weight: 700;
		font-family: var(--font-num);
	}

	.check {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--tap);
		font-size: 14px;
	}

	.check input {
		width: 20px;
		height: 20px;
		accent-color: var(--ink);
	}

	.publish {
		display: grid;
		gap: var(--space-2);
		justify-items: start;
	}

	.grid2 {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-3);
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.help,
	.notice {
		margin: 0;
		color: var(--muted);
		font-size: 14px;
	}

	.notice {
		padding: var(--space-3);
		background: var(--surface-2);
		border-radius: var(--radius-s);
	}

	.err {
		color: var(--bad);
		margin: 0;
	}

	.proposal,
	.critique {
		padding: var(--space-3);
		display: grid;
		gap: var(--space-2);
		justify-items: start;
		box-shadow: none;
	}

	.critique ul {
		margin: 0;
		padding-left: var(--space-4);
	}

	.link {
		border: 0;
		background: none;
		padding: var(--space-1) 0;
		color: inherit;
		font: inherit;
		text-align: left;
		text-decoration: underline;
		cursor: pointer;
	}

	.size-row {
		display: grid;
		grid-template-columns: 1fr auto auto;
		align-items: center;
		gap: var(--space-2);
	}

	.missing {
		display: grid;
		gap: var(--space-4);
		justify-items: start;
		padding: var(--space-6) var(--space-4);
		max-width: 600px;
		margin: 0 auto;
	}

	/* Phones and narrow windows: board on top, tools in thumb reach, panels below. */
	@media (max-width: 820px) {
		.editor {
			height: auto;
			min-height: 100dvh;
			grid-template-columns: 1fr;
			grid-template-rows: auto 58dvh auto auto;
			grid-template-areas: 'bar' 'canvas' 'tools' 'side';
		}

		.canvas {
			grid-template-rows: 1fr auto;
			gap: var(--space-2);
		}

		.zoom {
			position: static;
			justify-self: end;
		}

		.tool {
			min-width: 48px;
			padding: var(--space-1);
		}

		.tools {
			gap: 0;
			position: sticky;
			bottom: 0;
			justify-content: flex-start;
			background: color-mix(in srgb, var(--bg) 92%, transparent);
			backdrop-filter: blur(8px);
			z-index: 5;
		}

		.side {
			border-left: 0;
			border-top: 1px solid var(--line);
		}
	}
</style>
