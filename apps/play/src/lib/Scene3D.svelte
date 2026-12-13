<script lang="ts">
	import { T, useTask, useThrelte } from '@threlte/core';
	import { interactivity, type IntersectionEvent } from '@threlte/extras';
	import type { CellEvent } from '@maze/shared/Board.svelte';
	import { posKey, type Maze, type PlayState, type Pos } from '@maze/shared/types.ts';
	import { Color, PerspectiveCamera, Vector3, type Mesh } from 'three';

	let { maze, state: play, oncell }: { maze: Maze; state: PlayState; oncell: (e: CellEvent) => void } = $props();

	interactivity();
	const { invalidate, scene } = useThrelte();

	const css = (name: string) => new Color(getComputedStyle(document.documentElement).getPropertyValue(name).trim() || '#888');
	const colors = {
		bg: css('--bg'),
		floor: css('--floor'),
		wall: css('--wall'),
		trail: css('--trail-hatch'),
		lit: css('--lit'),
		player: css('--player'),
		goal: css('--goal'),
		finish: css('--finish')
	};
	scene.background = colors.bg;
	const still = matchMedia('(prefers-reduced-motion: reduce)').matches;

	const rows = $derived(maze.rows.length);
	const cols = $derived(maze.rows[0].length);
	const cells = $derived(
		maze.rows.flatMap((row, r) => [...row].map((ch, c) => ({ r, c, ch, key: `${r},${c}` })))
	);
	const walls = $derived(cells.filter((x) => x.ch === '#'));
	const visited = $derived(new Set(play.visited.map(posKey)));
	const lit = $derived(play.status === 'playing' ? play.moves : []);
	const goals = $derived(cells.filter((x) => x.ch === 'o' && !visited.has(x.key) && posKey(play.pos) !== x.key));
	const finish = $derived(cells.find((x) => x.ch === 'F'));

	// World: x = column, z = row, the maze centred on the origin.
	const wx = (c: number) => c - (cols - 1) / 2;
	const wz = (r: number) => r - (rows - 1) / 2;

	// Trail heights rise towards a full wall; the player glides; the camera follows.
	const heights = new Map<string, number>();
	let trailMeshes: Record<string, Mesh> = $state({});
	let player = $state<Mesh>();
	let camera = $state<PerspectiveCamera>();
	let spin = $state(0);
	const target = new Vector3();
	const look = new Vector3();

	useTask((delta) => {
		const k = still ? 1 : Math.min(1, delta * 10);
		for (const key of visited) {
			const h = heights.get(key) ?? 0.02;
			const next = h + (0.8 - h) * (still ? 1 : Math.min(1, delta * 6));
			heights.set(key, next);
			const m = trailMeshes[key];
			if (m) {
				m.scale.y = next;
				m.position.y = next / 2;
			}
		}
		if (player) {
			target.set(wx(play.pos[1]), 0.35, wz(play.pos[0]));
			player.position.lerp(target, k);
		}
		if (camera && player) {
			const span = Math.max(rows, cols);
			// Small mazes stay centred; big ones follow the player so the cells stay large.
			const follow = span > 13 ? 1 : 0.25;
			target.set(player.position.x * follow, 0, player.position.z * follow);
			look.lerp(target, k * 0.6);
			camera.position.set(look.x, span * 0.55 + 4, look.z + span * 0.38 + 3);
			camera.lookAt(look.x, 0, look.z);
		}
		spin += delta;
	});

	let pressed = false;
	function toCell(e: IntersectionEvent<PointerEvent>): Pos | null {
		const c = Math.round(e.point.x + (cols - 1) / 2);
		const r = Math.round(e.point.z + (rows - 1) / 2);
		return r >= 0 && r < rows && c >= 0 && c < cols ? [r, c] : null;
	}
	let last = '';
	function emit(e: IntersectionEvent<PointerEvent>, phase: CellEvent['phase']) {
		const pos = toCell(e);
		if (!pos) return;
		if ((phase === 'move' || phase === 'hover') && posKey(pos) === last) return;
		last = posKey(pos);
		oncell({ pos, phase, pointerType: e.nativeEvent.pointerType });
		invalidate();
	}

	$effect(() => {
		const release = () => (pressed = false);
		addEventListener('pointerup', release);
		addEventListener('pointercancel', release);
		return () => {
			removeEventListener('pointerup', release);
			removeEventListener('pointercancel', release);
		};
	});
</script>

<T.PerspectiveCamera makeDefault bind:ref={camera} fov={45} near={0.1} far={500} />

<T.AmbientLight intensity={0.9} />
<T.DirectionalLight position={[6, 14, 8]} intensity={1.6} />

<!-- The floor catches every pointer: the hit point says which cell is under the finger. -->
<T.Mesh
	rotation.x={-Math.PI / 2}
	onpointerdown={(e: IntersectionEvent<PointerEvent>) => {
		pressed = true;
		last = '';
		emit(e, 'down');
	}}
	onpointermove={(e: IntersectionEvent<PointerEvent>) => emit(e, pressed ? 'move' : 'hover')}
	onpointerup={(e: IntersectionEvent<PointerEvent>) => {
		pressed = false;
		emit(e, 'up');
	}}
>
	<T.PlaneGeometry args={[cols, rows]} />
	<T.MeshStandardMaterial color={colors.floor} />
</T.Mesh>

{#each walls as w (w.key)}
	<T.Mesh position={[wx(w.c), 0.4, wz(w.r)]}>
		<T.BoxGeometry args={[0.96, 0.8, 0.96]} />
		<T.MeshStandardMaterial color={colors.wall} />
	</T.Mesh>
{/each}

{#each play.visited as v (posKey(v))}
	<T.Mesh position={[wx(v[1]), 0.01, wz(v[0])]} scale.y={0.02} bind:ref={trailMeshes[posKey(v)]}>
		<T.BoxGeometry args={[0.92, 1, 0.92]} />
		<T.MeshStandardMaterial color={colors.trail} />
	</T.Mesh>
{/each}

{#each lit as l (posKey(l))}
	<T.Mesh position={[wx(l[1]), 0.015, wz(l[0])]} rotation.x={-Math.PI / 2}>
		<T.PlaneGeometry args={[0.78, 0.78]} />
		<T.MeshStandardMaterial color={colors.lit} emissive={colors.lit} emissiveIntensity={0.35} transparent opacity={0.55} />
	</T.Mesh>
{/each}

{#each goals as g (g.key)}
	<T.Mesh position={[wx(g.c), 0.45 + (still ? 0 : Math.sin(spin * 2 + g.c) * 0.05), wz(g.r)]} rotation.y={still ? 0 : spin}>
		<T.OctahedronGeometry args={[0.24]} />
		<T.MeshStandardMaterial color={colors.goal} emissive={colors.goal} emissiveIntensity={0.25} metalness={0.3} roughness={0.35} />
	</T.Mesh>
{/each}

{#if finish}
	<T.Group position={[wx(finish.c), 0, wz(finish.r)]}>
		<T.Mesh position={[-0.15, 0.4, 0]}>
			<T.CylinderGeometry args={[0.03, 0.03, 0.8]} />
			<T.MeshStandardMaterial color={colors.finish} />
		</T.Mesh>
		<T.Mesh position={[0.05, 0.66, 0]}>
			<T.BoxGeometry args={[0.38, 0.24, 0.02]} />
			<T.MeshStandardMaterial color={colors.finish} />
		</T.Mesh>
	</T.Group>
{/if}

<T.Mesh bind:ref={player} position={[wx(play.pos[1]), 0.35, wz(play.pos[0])]}>
	<T.SphereGeometry args={[0.3, 32, 16]} />
	<T.MeshStandardMaterial color={colors.player} roughness={0.4} />
</T.Mesh>
