<script lang="ts">
	import { studio, BASE } from '#lib/studio.svelte.ts';

	const label = $derived(
		{
			idle: 'Not synced yet',
			syncing: 'Syncing…',
			done: 'Synced',
			offline: 'Offline: saved on this device',
			'no-token': 'Saved on this device',
			error: 'Sync failed'
		}[studio.syncState]
	);
</script>

<div class="sync" role="status">
	<span class="dot {studio.syncState}" aria-hidden="true"></span>
	<span>{label}</span>
	{#if studio.syncState === 'no-token'}
		<a href="{BASE}/settings">Connect</a>
	{:else if studio.syncState === 'error' || studio.syncState === 'done'}
		<button class="link" onclick={() => studio.syncNow()}>Sync now</button>
	{/if}
	{#if studio.syncMessage}
		<small>{studio.syncMessage}</small>
	{/if}
</div>

<style>
	.sync {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		font-size: 13px;
		color: var(--muted);
	}

	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--muted);
	}

	.dot.done {
		background: var(--ok);
	}

	.dot.error {
		background: var(--bad);
	}

	.dot.syncing {
		background: var(--warn);
	}

	.link {
		border: 0;
		background: none;
		padding: var(--space-2);
		color: inherit;
		font: inherit;
		text-decoration: underline;
		cursor: pointer;
		min-height: var(--tap);
	}

	a {
		display: inline-flex;
		align-items: center;
		min-height: var(--tap);
	}

	small {
		flex-basis: 100%;
	}
</style>
