<script lang="ts">
	import '@maze/shared/tokens.css';
	import { onMount } from 'svelte';
	import { app } from '#lib/app.svelte.ts';

	let { children } = $props();

	onMount(() => {
		app.start();
	});
</script>

<svelte:head>
	<title>Maze</title>
</svelte:head>

<a class="skip-link" href="#main">Skip to the game</a>

{#if app.error}
	<p class="fatal" role="alert">The game engine could not start: {app.error}</p>
{/if}

{@render children()}

{#if !app.online}
	<p class="offline" role="status">Offline. Every maze on this device still plays.</p>
{/if}

<style>
	.fatal,
	.offline {
		margin: var(--space-3);
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-m);
		background: var(--surface-2);
		font-size: 14px;
	}

	.offline {
		position: fixed;
		inset: auto var(--space-3) calc(var(--space-3) + env(safe-area-inset-bottom)) auto;
		margin: 0;
		box-shadow: var(--shadow);
		z-index: 20;
	}
</style>
