<script lang="ts">
	import '@maze/shared/tokens.css';
	import { onMount } from 'svelte';
	import { studio } from '#lib/studio.svelte.ts';

	let { children } = $props();

	onMount(() => {
		studio.start();
	});
</script>

<svelte:head>
	<title>Maze Studio</title>
</svelte:head>

<a class="skip-link" href="#main">Skip to content</a>

{#if studio.error}
	<p class="fatal" role="alert">The Studio could not start: {studio.error}</p>
{/if}

{@render children()}

<style>
	.fatal {
		margin: var(--space-3);
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-m);
		background: var(--surface-2);
	}
</style>
