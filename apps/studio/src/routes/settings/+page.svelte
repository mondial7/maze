<script lang="ts">
	import { studio, BASE } from '#lib/studio.svelte.ts';

	let token = $state('');
	let check = $state('');
	$effect(() => {
		token = studio.token;
	});

	async function saveAndCheck(e: SubmitEvent) {
		e.preventDefault();
		await studio.setToken(token);
		check = 'Checking…';
		try {
			await studio.api.health();
			await studio.api.pull(Number.MAX_SAFE_INTEGER);
			check = 'Connected: the server accepted the token.';
		} catch (err) {
			check = err instanceof Error ? err.message : String(err);
		}
	}
</script>

<svelte:head>
	<title>Settings · Maze Studio</title>
</svelte:head>

<main id="main">
	<header>
		<a class="btn ghost" href="{BASE}/">Back</a>
		<h1>Settings</h1>
	</header>

	<form class="card" onsubmit={saveAndCheck}>
		<h2>Server</h2>
		<p class="help">
			The Studio works fully offline. The token connects it to your server for sync between devices, publishing to the
			Play library, and the AI tools. It is the <code>MAZE_TOKEN</code> the server runs with, and it stays on this device.
		</p>
		<label class="field">
			Owner token
			<input type="password" bind:value={token} autocomplete="off" spellcheck="false" />
		</label>
		<div class="row">
			<button class="btn primary" type="submit">Save and check</button>
			{#if studio.token}<button class="btn ghost" type="button" onclick={() => studio.setToken('')}>Forget token</button>{/if}
		</div>
		{#if check}<p role="status">{check}</p>{/if}
	</form>
</main>

<style>
	main {
		max-width: 640px;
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

	form {
		display: grid;
		gap: var(--space-3);
		padding: var(--space-5);
	}

	.help {
		margin: 0;
		color: var(--muted);
	}

	.row {
		display: flex;
		gap: var(--space-2);
	}
</style>
