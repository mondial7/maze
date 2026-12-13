<script lang="ts">
	import { app, BASE, type Settings } from '#lib/app.svelte.ts';

	const options: { key: keyof Settings; legend: string; choices: { value: string | boolean; label: string; help: string }[] }[] = [
		{
			key: 'input',
			legend: 'How you move',
			choices: [
				{ value: 'drag', label: 'Drag or tap', help: 'Press and drag through the lit cells, or tap them one by one. Lifting your finger just pauses.' },
				{ value: 'hover', label: 'Classic hover', help: 'The original game: the mouse moves you as soon as it touches a lit cell. Mouse only.' }
			]
		},
		{
			key: 'mode',
			legend: 'Mistakes',
			choices: [
				{ value: 'classic', label: 'Classic', help: 'No undo. Every step is final, as the game was designed.' },
				{ value: 'relaxed', label: 'Relaxed', help: 'Undo steps, even after losing.' }
			]
		},
		{
			key: 'view',
			legend: 'View',
			choices: [
				{ value: '2d', label: '2D', help: 'Flat board, light on any phone.' },
				{ value: '3d', label: '3D', help: 'The walls rise behind you. Needs WebGL.' }
			]
		},
		{
			key: 'haptics',
			legend: 'Vibration',
			choices: [
				{ value: true, label: 'On', help: 'A tick on every step, a pattern for goals and endings.' },
				{ value: false, label: 'Off', help: '' }
			]
		}
	];
</script>

<svelte:head>
	<title>Settings · Maze</title>
</svelte:head>

<main id="main">
	<header>
		<a class="btn ghost" href="{BASE}/">Back</a>
		<h1>Settings</h1>
	</header>

	{#each options as o (o.key)}
		<fieldset class="card">
			<legend>{o.legend}</legend>
			{#each o.choices as ch (String(ch.value))}
				<label class="choice">
					<input
						type="radio"
						name={String(o.key)}
						checked={app.settings[o.key] === ch.value}
						onchange={() => app.saveSettings({ [o.key]: ch.value })}
					/>
					<span>
						<strong>{ch.label}</strong>
						{#if ch.help}<small>{ch.help}</small>{/if}
					</span>
				</label>
			{/each}
		</fieldset>
	{/each}

	<p class="note">Settings stay on this device. A game in progress keeps the mistakes setting it started with.</p>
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

	fieldset {
		margin: 0;
		padding: var(--space-4);
		display: grid;
		gap: var(--space-2);
	}

	legend {
		font-weight: 700;
		padding: 0 var(--space-2);
	}

	.choice {
		display: flex;
		gap: var(--space-3);
		align-items: flex-start;
		min-height: var(--tap);
		padding: var(--space-2);
		border-radius: var(--radius-s);
		cursor: pointer;
	}

	.choice:hover {
		background: var(--surface-2);
	}

	.choice input {
		margin-top: 4px;
		width: 20px;
		height: 20px;
		accent-color: var(--ink);
	}

	.choice span {
		display: grid;
	}

	small {
		color: var(--muted);
		font-size: 14px;
	}

	.note {
		color: var(--muted);
		font-size: 14px;
	}
</style>
