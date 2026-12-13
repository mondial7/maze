<script lang="ts">
	import Board from '@maze/shared/Board.svelte';
	import { app, BASE } from '#lib/app.svelte.ts';
	import { GROUP_TITLES, loadCatalog, type Entry, type Group } from '#lib/catalog.ts';

	let entries = $state<Entry[]>([]);

	$effect(() => {
		void app.libraryVersion;
		if (app.store) loadCatalog(app.store).then((e) => (entries = e));
	});

	const groups = $derived(
		(Object.keys(GROUP_TITLES) as Group[])
			.map((g) => ({ g, items: entries.filter((e) => e.group === g) }))
			.filter((x) => x.items.length)
	);
	const solved = $derived(entries.filter((e) => e.progress?.status === 'won').length);
	const goals = (m: Entry['maze']) => m.rows.join('').split('o').length - 1;
</script>

<svelte:head>
	<title>Maze: a path puzzle</title>
</svelte:head>

<header class="top">
	<h1 class="wordmark">maze</h1>
	<a class="btn ghost" href="{BASE}/settings">Settings</a>
</header>

<main id="main">
	<section class="intro">
		<p class="lede">Walk to the flag. Collect every diamond first. Every cell you leave becomes a wall.</p>
		{#if entries.length}
			<p class="chip">{solved} of {entries.length} solved</p>
		{/if}
	</section>

	{#if !app.store}
		<p class="loading" role="status">Loading…</p>
	{/if}

	{#each groups as { g, items } (g)}
		<section class="group" aria-labelledby="g-{g}">
			<h2 id="g-{g}">{GROUP_TITLES[g]}</h2>
			<ul class="grid">
				{#each items as e (e.id)}
					<li>
						<a class="card tile" href="{BASE}/play?id={encodeURIComponent(e.id)}">
							<div class="thumb">
								<Board rows={e.maze.rows} cell={Math.max(4, Math.floor(120 / Math.max(e.maze.rows.length, e.maze.rows[0].length)))} decorative />
							</div>
							<div class="meta">
								<h3>{e.maze.name}</h3>
								<p>
									{e.maze.rows.length}×{e.maze.rows[0].length} · {goals(e.maze)}
									{goals(e.maze) === 1 ? 'goal' : 'goals'}
								</p>
							</div>
							{#if e.progress?.status === 'won'}
								<span class="badge done">Solved</span>
							{:else if e.progress && e.progress.moves.length}
								<span class="badge">In progress</span>
							{/if}
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</main>

<style>
	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: calc(var(--space-3) + env(safe-area-inset-top)) var(--space-4) var(--space-3);
		max-width: 1100px;
		margin: 0 auto;
	}

	.top h1 {
		font-size: 34px;
	}

	main {
		max-width: 1100px;
		margin: 0 auto;
		padding: 0 var(--space-4) calc(var(--space-6) + env(safe-area-inset-bottom));
	}

	.intro {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
		margin-bottom: var(--space-5);
	}

	.lede {
		margin: 0;
		max-width: 46ch;
		font-size: 18px;
		color: var(--muted);
	}

	.group {
		margin-top: var(--space-6);
	}

	.group h2 {
		font-size: 15px;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--muted);
		margin-bottom: var(--space-3);
	}

	.grid {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(168px, 1fr));
		gap: var(--space-3);
	}

	.tile {
		position: relative;
		display: grid;
		gap: var(--space-3);
		padding: var(--space-3);
		text-decoration: none;
		transition:
			transform var(--fast) var(--ease),
			border-color var(--fast) var(--ease);
	}

	.tile:hover {
		transform: translateY(-2px);
		border-color: var(--muted);
	}

	.thumb {
		display: grid;
		place-items: center;
		aspect-ratio: 1;
		background: var(--surface-2);
		border-radius: var(--radius-m);
		overflow: hidden;
	}

	.meta h3 {
		font-size: 16px;
	}

	.meta p {
		margin: 2px 0 0;
		font-size: 13px;
		color: var(--muted);
	}

	.badge {
		position: absolute;
		top: var(--space-4);
		right: var(--space-4);
		padding: 2px var(--space-2);
		border-radius: 999px;
		background: var(--surface);
		font-size: 12px;
		font-weight: 700;
	}

	.badge.done {
		background: var(--ok);
		color: var(--surface);
	}

	.loading {
		color: var(--muted);
	}
</style>
