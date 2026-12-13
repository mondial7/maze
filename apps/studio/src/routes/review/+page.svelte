<script lang="ts">
	import Board from '@maze/shared/Board.svelte';
	import type { BatchJob, ReviewItem } from '@maze/shared/api.ts';
	import { studio, BASE } from '#lib/studio.svelte.ts';

	let items = $state<ReviewItem[]>([]);
	let brief = $state('');
	let count = $state(5);
	let job = $state<BatchJob | null>(null);
	let error = $state('');
	let loading = $state(false);

	async function load() {
		if (!studio.connected) return;
		loading = true;
		try {
			items = await studio.api.review();
			error = '';
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		if (studio.connected) load();
	});

	async function startBatch(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		try {
			const { jobId } = await studio.api.batch(brief, count);
			poll(jobId);
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		}
	}

	async function poll(id: string) {
		job = await studio.api.batchJob(id);
		await load();
		if (job.state === 'running' || job.state === 'queued') setTimeout(() => poll(id), 2000);
	}

	async function accept(item: ReviewItem) {
		await studio.api.accept(item.id);
		await studio.syncNow(); // brings the accepted maze in as a draft
		await load();
	}

	async function drop(item: ReviewItem) {
		await studio.api.drop(item.id);
		await load();
	}
</script>

<svelte:head>
	<title>AI review · Maze Studio</title>
</svelte:head>

<main id="main">
	<header>
		<a class="btn ghost" href="{BASE}/">Back</a>
		<h1>AI review</h1>
	</header>

	{#if !studio.connected}
		<p class="card notice">The review queue lives on the server: connect with your token in <a href="{BASE}/settings">Settings</a>.</p>
	{:else}
		<form class="card batch" onsubmit={startBatch}>
			<h2>Generate a pack</h2>
			<p class="help">The AI turns the description into settings once; the generator builds each maze and the solver checks it. Nothing reaches your library until you accept it.</p>
			<label class="field">Description <textarea rows="2" bind:value={brief} required placeholder="Ten medium 13×13 mazes, two solutions each, lots of decoys"></textarea></label>
			<label class="field">How many <input type="number" min="1" max="50" bind:value={count} /></label>
			<button class="btn primary" type="submit">Start</button>
			{#if job}<p role="status">{job.done} of {job.count} built · {job.state}{job.error ? `: ${job.error}` : ''}</p>{/if}
		</form>

		{#if error}<p class="err" role="alert">{error}</p>{/if}
		{#if loading && !items.length}<p role="status">Loading…</p>{/if}
		{#if !loading && !items.length}<p class="help">Nothing waiting for review.</p>{/if}

		<ul class="grid">
			{#each items as item (item.id)}
				<li class="card tile">
					<div class="thumb"><Board rows={item.maze.rows} cell={Math.max(4, Math.floor(160 / Math.max(item.maze.rows.length, item.maze.rows[0].length)))} decorative /></div>
					<h3>{item.maze.name}</h3>
					<p class="help">{item.report.solutions} {item.report.solutions === 1 ? 'solution' : 'solutions'} · {Math.round(item.report.coverage * 100)}% coverage · {item.report.difficulty}</p>
					<div class="row">
						<button class="btn primary" onclick={() => accept(item)}>Accept</button>
						<button class="btn ghost" onclick={() => drop(item)}>Drop</button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</main>

<style>
	main {
		max-width: 1100px;
		margin: 0 auto;
		padding: calc(var(--space-3) + env(safe-area-inset-top)) var(--space-4) var(--space-6);
		display: grid;
		gap: var(--space-4);
	}

	header {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	.batch,
	.notice {
		display: grid;
		gap: var(--space-3);
		padding: var(--space-5);
		max-width: 640px;
	}

	.help {
		margin: 0;
		color: var(--muted);
		font-size: 14px;
	}

	.err {
		color: var(--bad);
	}

	.grid {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
		gap: var(--space-3);
	}

	.tile {
		display: grid;
		gap: var(--space-2);
		padding: var(--space-3);
	}

	.thumb {
		display: grid;
		place-items: center;
		aspect-ratio: 1;
		background: var(--surface-2);
		border-radius: var(--radius-m);
	}

	.row {
		display: flex;
		gap: var(--space-2);
	}
</style>
