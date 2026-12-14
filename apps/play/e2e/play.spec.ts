import { expect, test, type Page } from '@playwright/test';

const shots = process.env.SHOTS;

async function boardGeometry(page: Page, rows: number, cols: number) {
	const box = (await page.getByRole('application').boundingBox())!;
	return (r: number, c: number) => ({ x: box.x + ((c + 0.5) * box.width) / cols, y: box.y + ((r + 0.5) * box.height) / rows });
}

test.beforeEach(async ({ page }) => {
	page.on('pageerror', (e) => {
		throw e;
	});
});

test('home lists the tutorials and the originals', async ({ page }, info) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { name: 'Learn the rules' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'The originals' })).toBeVisible();
	await expect(page.getByRole('link', { name: /Maze 1/ })).toBeVisible();
	if (shots) await page.screenshot({ path: `${shots}/home-${info.project.name}.png`, fullPage: true });
});

test('the keyboard solves the first tutorial', async ({ page }) => {
	await page.goto('/play?id=tutorial-1');
	const board = page.getByRole('application');
	await board.focus();
	await page.keyboard.press('ArrowRight');
	await expect(page.locator('#status')).toContainText('Row 2, column 2');
	await page.keyboard.press('ArrowRight');
	await page.keyboard.press('ArrowRight');
	await page.keyboard.press('ArrowRight');
	await expect(page.getByRole('dialog')).toContainText('Solved');
});

test('dragging through the cells solves the second tutorial', async ({ page, isMobile }, info) => {
	test.skip(isMobile, 'mouse drag is the desktop path');
	await page.goto('/play?id=tutorial-2');
	await expect(page.getByRole('application')).toBeVisible();
	const at = await boardGeometry(page, 5, 7);
	const route: [number, number][] = [[1, 0], [1, 1], [1, 2], [1, 3], [1, 4], [1, 5], [2, 5], [3, 5], [3, 4], [3, 3], [4, 3]];
	await page.mouse.move(at(...route[0]).x, at(...route[0]).y);
	await page.mouse.down();
	for (const p of route.slice(1)) await page.mouse.move(at(...p).x, at(...p).y, { steps: 4 });
	await page.mouse.up();
	await expect(page.getByRole('dialog')).toContainText('Solved');
	if (shots) await page.screenshot({ path: `${shots}/solved-${info.project.name}.png` });
});

test('reaching the finish before the goals loses', async ({ page }) => {
	await page.goto('/play?id=tutorial-2');
	await page.getByRole('application').focus();
	for (const k of ['ArrowRight', 'ArrowDown', 'ArrowDown', 'ArrowRight', 'ArrowRight', 'ArrowDown']) await page.keyboard.press(k);
	await expect(page.getByRole('dialog')).toContainText('Too early');
});

test('tapping cells one by one works on a phone', async ({ page, isMobile }, info) => {
	test.skip(!isMobile, 'touch path');
	await page.goto('/play?id=tutorial-1');
	await expect(page.getByRole('application')).toBeVisible();
	if (shots) await page.screenshot({ path: `${shots}/game-${info.project.name}.png` });
	const at = await boardGeometry(page, 3, 5);
	for (const c of [1, 2, 3, 4]) await page.touchscreen.tap(at(1, c).x, at(1, c).y);
	await expect(page.getByRole('dialog')).toContainText('Solved');
});

test('progress survives a reload', async ({ page }) => {
	await page.goto('/play?id=original-1');
	await page.getByRole('application').focus();
	await page.keyboard.press('ArrowDown');
	await expect(page.locator('#status')).toContainText('Row 2, column 2');
	await expect
		.poll(() =>
			page.evaluate(
				() =>
					new Promise((resolve) => {
						const req = indexedDB.open('maze');
						req.onsuccess = () => {
							const get = req.result.transaction('progress').objectStore('progress').get('original-1');
							get.onsuccess = () => resolve(get.result?.moves.length ?? 0);
						};
					})
			)
		)
		.toBe(1);
	await page.reload();
	await expect(page.locator('#status')).toContainText('Row 2, column 2');
});

test('the app keeps working offline after the first visit', async ({ page, context }) => {
	await page.goto('/');
	await page.evaluate(async () => {
		await navigator.serviceWorker.ready;
	});
	await page.reload(); // now controlled by the service worker
	await context.setOffline(true);
	await page.goto('/play?id=original-2');
	await expect(page.getByRole('application')).toBeVisible();
	await expect(page.getByRole('status').filter({ hasText: 'Offline' })).toBeVisible();
});

test('the 3D view plays with the keyboard', async ({ page, isMobile }, info) => {
	test.skip(isMobile, 'one 3D check is enough');
	await page.goto('/play?id=tutorial-3');
	await page.getByRole('button', { name: 'Switch to 3D view' }).click();
	const view = page.getByRole('application', { name: /3D view/ });
	await expect(view.locator('canvas')).toBeVisible();
	await view.focus();
	for (const k of ['ArrowRight', 'ArrowDown', 'ArrowDown', 'ArrowDown']) await page.keyboard.press(k);
	await expect(page.locator('#status')).toContainText('Row 5, column 2');
	await page.waitForTimeout(600);
	if (shots) await page.screenshot({ path: `${shots}/3d-${info.project.name}.png` });
});

test('a wide maze fits an iPhone-sized screen', async ({ page }) => {
	await page.setViewportSize({ width: 393, height: 852 });
	const rows = ['#################', 'S...............F', '#################'];
	const code = Buffer.from(JSON.stringify({ v: 1, name: 'Wide', rows })).toString('base64url');
	await page.goto(`/play?m=${code}`);
	const box = (await page.getByRole('application').boundingBox())!;
	expect(box.x).toBeGreaterThanOrEqual(0);
	expect(box.x + box.width).toBeLessThanOrEqual(393);
});
