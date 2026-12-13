<!--
	The 3D view: same game, same controls. Falls back to a notice when WebGL is missing.
-->
<script lang="ts">
	import { Canvas } from '@threlte/core';
	import type { CellEvent } from '@maze/shared/Board.svelte';
	import type { Maze, PlayState } from '@maze/shared/types.ts';
	import Scene3D from './Scene3D.svelte';

	let {
		maze,
		state: play,
		oncell,
		onkeydown
	}: { maze: Maze; state: PlayState; oncell: (e: CellEvent) => void; onkeydown: (e: KeyboardEvent) => void } = $props();

	const webgl = (() => {
		try {
			return !!document.createElement('canvas').getContext('webgl2');
		} catch {
			return false;
		}
	})();
</script>

{#if webgl}
	<!-- role="application": a keyboard-driven game view; the linter does not count it as interactive. -->
	<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
	<div class="view" role="application" aria-label="Maze {maze.name}, 3D view. Use the arrow keys to move." aria-describedby="status" tabindex="0" {onkeydown}>
		<Canvas>
			<Scene3D {maze} state={play} {oncell} />
		</Canvas>
	</div>
{:else}
	<p class="card notice">3D needs WebGL, which this browser does not offer. The 2D view plays the same game.</p>
{/if}

<style>
	.view {
		position: absolute;
		inset: 0;
		touch-action: none;
		border-radius: var(--radius-m);
		overflow: hidden;
	}

	.notice {
		padding: var(--space-5);
		max-width: 420px;
	}
</style>
