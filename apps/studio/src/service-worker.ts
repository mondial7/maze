/// <reference types="@sveltejs/kit" />
/// <reference lib="webworker" />
import { immutable, assets, prerendered } from '$app/manifest';
import { version } from '$app/env';
import { installServiceWorker } from '@maze/shared/sw.ts';

installServiceWorker({
	name: 'maze-studio',
	version,
	files: [...immutable, ...assets, ...prerendered].map((f) => f.path),
	skip: ['/api/'],
	shell: '404.html'
});
