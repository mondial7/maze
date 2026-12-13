import { startEngineWorker, type AsyncEngine } from '@maze/shared/engine-worker.ts';
import { openStore, type MazeRecord, type Store } from '@maze/shared/store.ts';
import { ApiClient, ApiError, OfflineError } from '@maze/shared/api.ts';
import { sync, type SyncResult } from '@maze/shared/sync.ts';
import { resolve } from '$app/paths';

/** The Studio's base path without a trailing slash: '/studio' in production. */
export const BASE = resolve('/').replace(/\/$/, '');

export type SyncState = 'idle' | 'syncing' | 'done' | 'offline' | 'no-token' | 'error';

class Studio {
	engine = $state<AsyncEngine | null>(null);
	store = $state<Store | null>(null);
	token = $state('');
	online = $state(typeof navigator === 'undefined' ? true : navigator.onLine);
	syncState = $state<SyncState>('idle');
	syncMessage = $state('');
	lastSync = $state<SyncResult | null>(null);
	error = $state('');
	private started?: Promise<void>;
	private syncTimer?: ReturnType<typeof setTimeout>;

	get api(): ApiClient {
		return new ApiClient({ token: this.token || undefined });
	}

	/** AI and publishing need the server: online and signed in with the owner token. */
	get connected(): boolean {
		return this.online && !!this.token;
	}

	start(): Promise<void> {
		this.started ??= (async () => {
			addEventListener('online', () => {
				this.online = true;
				this.syncSoon(0);
			});
			addEventListener('offline', () => (this.online = false));
			try {
				this.engine = startEngineWorker(BASE);
				this.store = await openStore();
				this.token = await this.store.getSetting<string>('token', '');
				this.syncSoon(0);
			} catch (e) {
				this.error = e instanceof Error ? e.message : String(e);
			}
		})();
		return this.started;
	}

	async setToken(token: string) {
		this.token = token.trim();
		await this.store?.setSetting('token', this.token);
		this.syncSoon(0);
	}

	async save(record: MazeRecord) {
		await this.store?.saveMaze(record);
		this.syncSoon();
	}

	/** Sync shortly after changes settle, so a drag of edits sends one request. */
	syncSoon(delay = 2000) {
		clearTimeout(this.syncTimer);
		this.syncTimer = setTimeout(() => this.syncNow(), delay);
	}

	async syncNow(): Promise<void> {
		if (!this.store) return;
		if (!this.token) return void (this.syncState = 'no-token');
		if (!this.online) return void (this.syncState = 'offline');
		this.syncState = 'syncing';
		try {
			this.lastSync = await sync(this.store, this.api);
			this.syncState = 'done';
			this.syncMessage = this.lastSync.rejected.length
				? `${this.lastSync.rejected.length} not accepted: ${this.lastSync.rejected.map((r) => r.error).join('; ')}`
				: '';
		} catch (e) {
			this.syncState = e instanceof OfflineError ? 'offline' : 'error';
			this.syncMessage = e instanceof ApiError && e.status === 401 ? 'The server refused the token.' : e instanceof Error ? e.message : String(e);
		}
	}
}

export const studio = new Studio();
