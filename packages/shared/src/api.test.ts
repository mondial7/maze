import { describe, expect, it } from 'vitest';
import { ApiClient, ApiError, OfflineError } from './api';

type Call = { url: string; init?: RequestInit };

function fakeFetch(status: number, body: unknown, calls: Call[] = []): typeof fetch {
	return (async (url: string, init?: RequestInit) => {
		calls.push({ url, init });
		return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
	}) as typeof fetch;
}

describe('ApiClient', () => {
	it('sends the owner token and JSON body', async () => {
		const calls: Call[] = [];
		const api = new ApiClient({ base: 'https://m.example', token: 't0k', fetch: fakeFetch(200, { rev: 1, accepted: [], rejected: [] }, calls) });
		await api.push([]);
		expect(calls[0].url).toBe('https://m.example/api/sync');
		expect(calls[0].init?.method).toBe('POST');
		expect(new Headers(calls[0].init?.headers).get('Authorization')).toBe('Bearer t0k');
		expect(calls[0].init?.body).toBe('{"changes":[]}');
	});

	it('pulls since a rev', async () => {
		const calls: Call[] = [];
		const api = new ApiClient({ base: '', fetch: fakeFetch(200, { rev: 3, changes: [] }, calls) });
		expect(await api.pull(2)).toEqual({ rev: 3, changes: [] });
		expect(calls[0].url).toBe('/api/sync?since=2');
	});

	it('turns error responses into ApiError with the server message', async () => {
		const api = new ApiClient({ base: '', fetch: fakeFetch(503, { error: 'AI role "critic" is not configured' }) });
		const err = await api.critique({ v: 1, name: 'x', rows: ['SF'] }).catch((e) => e);
		expect(err).toBeInstanceOf(ApiError);
		expect(err.status).toBe(503);
		expect(err.message).toMatch(/not configured/);
	});

	it('reports being offline as OfflineError', async () => {
		const api = new ApiClient({
			base: '',
			fetch: (async () => {
				throw new TypeError('Failed to fetch');
			}) as typeof fetch
		});
		await expect(api.library()).rejects.toBeInstanceOf(OfflineError);
	});
});
