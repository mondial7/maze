import type { SyncApi, RemoteChange } from './sync';
import type { LockedCell, Maze, Params, Pos, Report } from './types';

export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string,
		readonly body?: unknown
	) {
		super(message);
	}
}

/** The network is not there: the apps keep working offline and say so where it matters. */
export class OfflineError extends Error {
	constructor() {
		super('You are offline. This needs a connection.');
	}
}

export interface Critique {
	summary: string;
	suggestions: { text: string; cells: { row: number; col: number }[] }[];
}

export interface DesignResult {
	maze: Maze;
	report: Report;
	notes: string;
	ok: boolean;
}

export interface ReviewItem {
	id: string;
	maze: Maze;
	report: Report;
	source: string;
	state: 'pending' | 'accepted' | 'dropped';
	created: number;
}

export interface BatchJob {
	id: string;
	brief: string;
	count: number;
	done: number;
	state: string;
	error?: string;
}

/** Client for the Go server. Same origin in production, so base is usually ''. */
export class ApiClient implements SyncApi {
	private base: string;
	private token?: string;
	private fetcher: typeof fetch;

	constructor(opts: { base?: string; token?: string; fetch?: typeof fetch } = {}) {
		this.base = opts.base ?? '';
		this.token = opts.token;
		this.fetcher = opts.fetch ?? fetch.bind(globalThis);
	}

	private async call<T>(method: string, path: string, body?: unknown): Promise<T> {
		const headers = new Headers({ Accept: 'application/json' });
		if (body !== undefined) headers.set('Content-Type', 'application/json');
		if (this.token) headers.set('Authorization', `Bearer ${this.token}`);
		let res: Response;
		try {
			res = await this.fetcher(this.base + path, {
				method,
				headers,
				body: body === undefined ? undefined : JSON.stringify(body)
			});
		} catch {
			throw new OfflineError();
		}
		const data = await res.json().catch(() => undefined);
		if (!res.ok) {
			const message = (data as { error?: string } | undefined)?.error ?? `${res.status} ${res.statusText}`;
			throw new ApiError(res.status, message, data);
		}
		return data as T;
	}

	health = () => this.call<{ ok: boolean }>('GET', '/api/health');
	library = () => this.call<{ id: string; name: string; maze: Maze; rev: number; updatedAt: number }[]>('GET', '/api/mazes');
	push = (changes: Omit<RemoteChange, 'rev'>[]) =>
		this.call<{ rev: number; accepted: string[]; rejected: { id: string; error: string }[] }>('POST', '/api/sync', { changes });
	pull = (since: number) => this.call<{ rev: number; changes: RemoteChange[] }>('GET', `/api/sync?since=${since}`);
	publish = (id: string) => this.call<unknown>('POST', `/api/mazes/${encodeURIComponent(id)}/publish`);
	unpublish = (id: string) => this.call<unknown>('POST', `/api/mazes/${encodeURIComponent(id)}/unpublish`);

	brief = (text: string) => this.call<Params>('POST', '/api/ai/brief', { text });
	design = (req: { maze: Maze; instruction: string; locked: { row: number; col: number }[]; minSolutions: number; maxSolutions: number }) =>
		this.call<DesignResult>('POST', '/api/ai/design', req);
	critique = (maze: Maze) => this.call<Critique>('POST', '/api/ai/critique', { maze });
	batch = (brief: string, count: number) => this.call<{ jobId: string }>('POST', '/api/ai/batch', { brief, count });
	batchJob = (id: string) => this.call<BatchJob>('GET', `/api/ai/batch/${encodeURIComponent(id)}`);
	review = () => this.call<ReviewItem[]>('GET', '/api/review');
	accept = (id: string) => this.call<{ id: string; name: string; maze: Maze }>('POST', `/api/review/${encodeURIComponent(id)}/accept`);
	drop = (id: string) => this.call<unknown>('POST', `/api/review/${encodeURIComponent(id)}/drop`);
	generate = (params: Params, locked: LockedCell[]) => this.call<{ maze: Maze; report: Report }>('POST', '/api/generate', { params, locked });
}

export type { Pos };
