<script lang="ts">
	import Board from '@maze/shared/Board.svelte';
	import type { MazeRecord } from '@maze/shared/store.ts';
	import { goto } from '$app/navigation';
	import { studio, BASE } from '#lib/studio.svelte.ts';
	import { EditorDoc, MAX_SIZE, MIN_SIZE } from '#lib/editor.ts';
	import SyncStatus from '#lib/SyncStatus.svelte';

	let mazes = $state<MazeRecord[]>([]);
	let rows = $state(11);
	let cols = $state(11);
	let legacy = $state('');
	let importMessage = $state('');
	let newDialog = $state<HTMLDialogElement>();
	let importDialog = $state<HTMLDialogElement>();

	async function refresh() {
		if (!studio.store) return;
		mazes = (await studio.store.listMazes())
			.filter((m) => m.source === 'mine')
			.sort((a, b) => b.updatedAt - a.updatedAt);
	}

	$effect(() => {
		void studio.syncState;
		if (studio.store) refresh();
	});

	async function create() {
		const id = crypto.randomUUID();
		const doc = EditorDoc.blank(rows, cols);
		await studio.save({ id, name: 'Untitled maze', maze: { v: 1, name: 'Untitled maze', rows: doc.rows }, status: 'draft', source: 'mine', updatedAt: Date.now() });
		newDialog?.close();
		await goto(`${BASE}/edit?id=${id}`);
	}

	async function runImport() {
		if (!studio.engine || !studio.store) return;
		try {
			const list = await studio.engine.importLegacy(legacy);
			for (const maze of list) {
				await studio.save({ id: crypto.randomUUID(), name: maze.name, maze, status: 'draft', source: 'mine', updatedAt: Date.now() });
			}
			importMessage = `Imported ${list.length} ${list.length === 1 ? 'maze' : 'mazes'}.`;
			legacy = '';
			await refresh();
		} catch (e) {
			importMessage = e instanceof Error ? e.message : String(e);
		}
	}

	async function remove(m: MazeRecord) {
		if (!confirm(`Delete “${m.name}”? It will also be removed from the server at the next sync.`)) return;
		await studio.store?.deleteMaze(m.id);
		studio.syncSoon(0);
		await refresh();
	}

	const goals = (m: MazeRecord) => m.maze.rows.join('').split('o').length - 1;
</script>

<svelte:head>
	<title>Maze Studio</title>
</svelte:head>

<header class="top">
	<h1><span class="wordmark">maze</span> <span class="studio">studio</span></h1>
	<nav aria-label="Studio">
		<a class="btn ghost" href="{BASE}/review">AI review</a>
		<a class="btn ghost" href="{BASE}/settings">Settings</a>
	</nav>
</header>

<main id="main">
	<section class="actions">
		<button class="btn primary" onclick={() => newDialog?.showModal()}>New maze</button>
		<button class="btn" onclick={() => importDialog?.showModal()}>Import from the old app</button>
		<SyncStatus />
	</section>

	{#if studio.store && mazes.length === 0}
		<div class="card empty">
			<h2>No mazes yet</h2>
			<p>Start from a blank board and draw, or open the Generate panel in the editor and tweak what it builds.</p>
		</div>
	{/if}

	<ul class="grid">
		{#each mazes as m (m.id)}
			<li class="card tile">
				<a class="open" href="{BASE}/edit?id={m.id}">
					<div class="thumb">
						<Board rows={m.maze.rows} cell={Math.max(4, Math.floor(132 / Math.max(m.maze.rows.length, m.maze.rows[0].length)))} decorative />
					</div>
					<h3>{m.name}</h3>
				</a>
				<p class="meta">
					<span class="chip" class:pub={m.status === 'published'}>{m.status === 'published' ? 'Published' : 'Draft'}</span>
					{m.maze.rows.length}×{m.maze.rows[0].length} · {goals(m)} goals
					{#if m.dirty}<span title="Not synced yet">· unsynced</span>{/if}
				</p>
				<button class="btn ghost del" onclick={() => remove(m)} aria-label="Delete {m.name}">Delete</button>
			</li>
		{/each}
	</ul>
</main>

<dialog bind:this={newDialog} class="card dlg" aria-labelledby="new-title">
	<form method="dialog" onsubmit={(e) => (e.preventDefault(), create())}>
		<h2 id="new-title">New maze</h2>
		<div class="row">
			<label class="field">Rows <input type="number" min={MIN_SIZE} max={MAX_SIZE} bind:value={rows} required /></label>
			<label class="field">Columns <input type="number" min={MIN_SIZE} max={MAX_SIZE} bind:value={cols} required /></label>
		</div>
		<p class="help">Walls round the edge, open floor inside. You can resize later from any side.</p>
		<div class="row">
			<button class="btn primary" type="submit">Create</button>
			<button class="btn ghost" type="button" onclick={() => newDialog?.close()}>Cancel</button>
		</div>
	</form>
</dialog>

<dialog bind:this={importDialog} class="card dlg" aria-labelledby="imp-title">
	<h2 id="imp-title">Import from the old app</h2>
	<label class="field">
		Paste the old mazelist.json, or the Firestore export
		<textarea rows="6" bind:value={legacy} spellcheck="false"></textarea>
	</label>
	{#if importMessage}<p role="status">{importMessage}</p>{/if}
	<div class="row">
		<button class="btn primary" onclick={runImport} disabled={!legacy.trim()}>Import</button>
		<button class="btn ghost" onclick={() => importDialog?.close()}>Close</button>
	</div>
</dialog>

<style>
	.top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		max-width: 1200px;
		margin: 0 auto;
		padding: calc(var(--space-3) + env(safe-area-inset-top)) var(--space-4) var(--space-3);
	}

	h1 {
		font-size: 30px;
		display: flex;
		align-items: baseline;
		gap: var(--space-2);
	}

	.studio {
		font-size: 15px;
		text-transform: uppercase;
		letter-spacing: 0.12em;
		color: var(--muted);
	}

	nav {
		display: flex;
		gap: var(--space-1);
	}

	main {
		max-width: 1200px;
		margin: 0 auto;
		padding: 0 var(--space-4) var(--space-6);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}

	.empty {
		padding: var(--space-5);
		max-width: 520px;
	}

	.empty p {
		color: var(--muted);
	}

	.grid {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
		gap: var(--space-3);
	}

	.tile {
		position: relative;
		padding: var(--space-3);
		display: grid;
		gap: var(--space-2);
	}

	.open {
		display: grid;
		gap: var(--space-2);
		text-decoration: none;
	}

	.thumb {
		display: grid;
		place-items: center;
		aspect-ratio: 1;
		background: var(--surface-2);
		border-radius: var(--radius-m);
		overflow: hidden;
		transition: transform var(--fast) var(--ease);
	}

	.open:hover .thumb {
		transform: scale(1.02);
	}

	h3 {
		font-size: 16px;
	}

	.meta {
		margin: 0;
		font-size: 13px;
		color: var(--muted);
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		align-items: center;
	}

	.chip.pub {
		background: var(--ok);
		color: var(--surface);
	}

	.del {
		justify-self: start;
		font-size: 13px;
		color: var(--muted);
		padding: 0 var(--space-2);
	}

	.dlg {
		max-width: min(480px, calc(100vw - 32px));
		padding: var(--space-5);
		color: var(--ink);
	}

	.dlg::backdrop {
		background: rgb(0 0 0 / 0.35);
	}

	.dlg h2 {
		margin-bottom: var(--space-4);
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
		margin-top: var(--space-3);
	}

	.help {
		color: var(--muted);
		font-size: 14px;
	}

	textarea {
		font-family: var(--font-num);
		font-size: 13px;
	}
</style>
