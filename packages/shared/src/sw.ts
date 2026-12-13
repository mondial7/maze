/// <reference lib="webworker" />
// Offline first, shared by both apps' service workers. Every built file, static file and
// prerendered page is cached at install; the API always goes to the network; anything else is
// served from the cache when offline, with the app shell as the fallback for unknown pages.

export interface ServiceWorkerOptions {
	/** Cache name prefix, one per app, so the two apps never evict each other. */
	name: string;
	version: string;
	/** Paths relative to the app's base path, as $app/manifest gives them. */
	files: string[];
	/** Path prefixes this worker leaves alone (the other app, the API). */
	skip: string[];
	/** Prerendered page that boots the app on any route, relative to the base path. */
	shell: string;
}

export function installServiceWorker(opts: ServiceWorkerOptions): void {
	const sw = self as unknown as ServiceWorkerGlobalScope;
	const scope = new URL(sw.registration.scope).pathname;
	const abs = (p: string) => new URL(p.replace(/^\//, ''), sw.registration.scope).pathname;
	const cacheName = `${opts.name}-${opts.version}`;
	const files = new Set(opts.files.map(abs));
	const shell = abs(opts.shell);

	sw.addEventListener('install', (event) => {
		event.waitUntil(
			caches
				.open(cacheName)
				.then((c) => c.addAll([...files]))
				.then(() => sw.skipWaiting())
		);
	});

	sw.addEventListener('activate', (event) => {
		event.waitUntil(
			caches
				.keys()
				.then((keys) => Promise.all(keys.filter((k) => k.startsWith(`${opts.name}-`) && k !== cacheName).map((k) => caches.delete(k))))
				.then(() => sw.clients.claim())
		);
	});

	sw.addEventListener('fetch', (event) => {
		const url = new URL(event.request.url);
		if (event.request.method !== 'GET' || url.origin !== location.origin) return;
		if (!url.pathname.startsWith(scope) || opts.skip.some((p) => url.pathname.startsWith(p))) return;
		event.respondWith(
			(async () => {
				const cache = await caches.open(cacheName);
				if (files.has(url.pathname)) {
					const hit = await cache.match(url.pathname);
					if (hit) return hit;
				}
				try {
					const res = await fetch(event.request);
					if (res.ok && res.type === 'basic') cache.put(event.request, res.clone());
					return res;
				} catch {
					const hit = (await cache.match(event.request, { ignoreSearch: event.request.mode === 'navigate' })) ?? (await cache.match(shell));
					return hit ?? Response.error();
				}
			})()
		);
	});
}
