import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
	testDir: 'e2e',
	fullyParallel: true,
	use: { baseURL: 'http://localhost:4179', channel: 'chrome' },
	webServer: { command: 'npx vite preview --port 4179 --strictPort', port: 4179, reuseExistingServer: false },
	projects: [
		{ name: 'desktop', use: { ...devices['Desktop Chrome'], channel: 'chrome' } },
		{ name: 'phone', use: { ...devices['Pixel 7'], channel: 'chrome' } }
	]
});
