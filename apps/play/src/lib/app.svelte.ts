import { loadEngine, type Engine } from '@maze/shared/engine.ts';
import { openStore, type Store } from '@maze/shared/store.ts';
import { ApiClient } from '@maze/shared/api.ts';
import { resolve } from '$app/paths';
import { pullLibrary } from '@maze/shared/sync.ts';
import type { Mode } from '@maze/shared/session.ts';

export interface Settings {
	/** drag: press and drag through cells (or tap). hover: the original mouse-over moves. */
	input: 'drag' | 'hover';
	mode: Mode;
	view: '2d' | '3d';
	haptics: boolean;
}

/** The app's base path without a trailing slash: '' at the root. */
export const BASE = resolve('/').replace(/\/$/, '');

const DEFAULTS: Settings = { input: 'drag', mode: 'classic', view: '2d', haptics: true };

class App {
	engine = $state<Engine | null>(null);
	store = $state<Store | null>(null);
	settings = $state<Settings>({ ...DEFAULTS });
	online = $state(typeof navigator === 'undefined' ? true : navigator.onLine);
	error = $state('');
	/** Bumps when the library arrives from the server, so lists redraw. */
	libraryVersion = $state(0);
	api = new ApiClient();
	private started?: Promise<void>;

	start(): Promise<void> {
		this.started ??= (async () => {
			addEventListener('online', () => (this.online = true));
			addEventListener('offline', () => (this.online = false));
			try {
				const [engine, store] = await Promise.all([loadEngine(BASE), openStore()]);
				this.settings = { ...DEFAULTS, ...(await store.getSetting<Partial<Settings>>('play', {})) };
				this.store = store;
				this.engine = engine;
				if (this.online)
					pullLibrary(store, this.api)
						.then((n) => n > 0 && this.libraryVersion++)
						.catch(() => {});
			} catch (e) {
				this.error = e instanceof Error ? e.message : String(e);
			}
		})();
		return this.started;
	}

	async saveSettings(next: Partial<Settings>) {
		this.settings = { ...this.settings, ...next };
		await this.store?.setSetting('play', $state.snapshot(this.settings));
	}
}

export const app = new App();
