import { defineConfig, devices } from '@playwright/test';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

// The real Go server serves both builds from one origin, as in production.
// The token is a throwaway value that exists only for these tests.
export const TOKEN = 'e2e-test-token';
const db = join(mkdtempSync(join(tmpdir(), 'maze-e2e-')), 'maze.db');

export default defineConfig({
	testDir: 'e2e',
	workers: 1,
	use: { baseURL: 'http://localhost:8099', channel: 'chrome' },
	webServer: {
		command: 'go run ./cmd/server',
		cwd: '../..',
		url: 'http://localhost:8099/api/health',
		reuseExistingServer: false,
		timeout: 120_000,
		env: {
			MAZE_ADDR: ':8099',
			MAZE_DB: db,
			MAZE_TOKEN: TOKEN,
			MAZE_PLAY_DIR: 'apps/play/build',
			MAZE_STUDIO_DIR: 'apps/studio/build'
		}
	},
	projects: [
		{ name: 'desktop', use: { ...devices['Desktop Chrome'], channel: 'chrome' } },
		{ name: 'phone', use: { ...devices['Pixel 7'], channel: 'chrome' } }
	]
});
