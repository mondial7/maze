import { expect, test, type Page } from '@playwright/test';
import { TOKEN } from '../playwright.config';

const shots = process.env.SHOTS;

test.beforeEach(async ({ page }) => {
	page.on('pageerror', (e) => {
		throw e;
	});
});

async function newMaze(page: Page) {
	await page.goto('/studio/');
	await page.getByRole('button', { name: 'New maze' }).click();
	await page.getByRole('button', { name: 'Create' }).click();
	await expect(page).toHaveURL(/\/studio\/edit\?id=/);
	await expect(page.getByRole('application')).toBeVisible();
}

async function cellAt(page: Page, rows: number, cols: number) {
	const box = (await page.getByRole('application').boundingBox())!;
	return (r: number, c: number) => ({ x: box.x + ((c + 0.5) * box.width) / cols, y: box.y + ((r + 0.5) * box.height) / rows });
}

test('draw a maze by hand and watch the solver judge it', async ({ page, isMobile }, info) => {
	await newMaze(page);
	await expect(page.getByText('Not a valid maze yet')).toBeVisible(); // no start or finish yet
	const at = await cellAt(page, 11, 11);
	const tap = async (r: number, c: number) => (isMobile ? page.touchscreen.tap(at(r, c).x, at(r, c).y) : page.mouse.click(at(r, c).x, at(r, c).y));

	await page.getByRole('button', { name: /^Start/ }).click();
	await tap(1, 1);
	await page.getByRole('button', { name: /^Finish/ }).click();
	await tap(1, 3);
	// An open room has far too many routes.
	await expect(page.getByText('More than 3 solutions')).toBeVisible();

	// Wall it into a corridor: S . F along row 1, with row 2 walled last.
	await page.getByRole('button', { name: /^Wall/ }).click();
	if (isMobile) {
		for (let c = 4; c <= 9; c++) await tap(1, c);
		for (const c of [9, 8, 7, 6, 5, 4, 3, 1, 2]) await tap(2, c);
	} else {
		await page.mouse.move(at(1, 4).x, at(1, 4).y);
		await page.mouse.down();
		for (let c = 5; c <= 9; c++) await page.mouse.move(at(1, c).x, at(1, c).y, { steps: 3 });
		await page.mouse.up();
		await page.mouse.move(at(2, 1).x, at(2, 1).y);
		await page.mouse.down();
		for (let c = 2; c <= 9; c++) await page.mouse.move(at(2, c).x, at(2, c).y, { steps: 3 });
		await page.mouse.up();
	}
	await expect(page.getByText('✓ 1 solution')).toBeVisible();
	if (shots) await page.screenshot({ path: `${shots}/studio-draw-${info.project.name}.png` });

	// Block the corridor, then undo it.
	await tap(1, 2);
	await expect(page.getByText('✕ No solution')).toBeVisible();
	await page.getByRole('button', { name: 'Undo', exact: true }).click();
	await expect(page.getByText('✓ 1 solution')).toBeVisible();
});

test('generate a maze offline-capable in the worker, then tweak it', async ({ page }, info) => {
	await newMaze(page);
	await page.getByRole('tab', { name: 'Generate' }).click();
	await page.getByRole('button', { name: 'Generate', exact: true }).click();
	await page.getByRole('tab', { name: 'Check' }).click();
	await expect(page.getByText('✓ 1 solution')).toBeVisible();
	await page.getByLabel('Show solutions on the board').check();
	await expect(page.locator('polyline.solution')).toHaveCount(1);
	if (shots) await page.screenshot({ path: `${shots}/studio-generate-${info.project.name}.png` });
});

test('AI without a configured model says so instead of failing silently', async ({ page }) => {
	await page.goto('/studio/settings');
	await page.getByLabel('Owner token').fill(TOKEN);
	await page.getByRole('button', { name: 'Save and check' }).click();
	await expect(page.getByText('Connected')).toBeVisible();
	await newMaze(page);
	await page.getByRole('tab', { name: 'AI' }).click();
	await page.getByRole('button', { name: 'Critique this maze' }).click();
	await expect(page.getByRole('alert')).toContainText(/MAZE_AI_CRITIC|not configured/i);
});

test('publish from the Studio and find the maze in the Play library', async ({ page, isMobile }) => {
	test.skip(isMobile, 'one publish round trip is enough');
	await page.goto('/studio/settings');
	await page.getByLabel('Owner token').fill(TOKEN);
	await page.getByRole('button', { name: 'Save and check' }).click();
	await expect(page.getByText('Connected')).toBeVisible();

	await newMaze(page);
	await page.getByRole('textbox', { name: 'Maze name' }).fill('Published by e2e');
	await page.getByRole('tab', { name: 'Generate' }).click();
	await page.getByRole('button', { name: 'Generate', exact: true }).click();
	await page.getByRole('tab', { name: 'Check' }).click();
	await expect(page.getByText('✓ 1 solution')).toBeVisible();
	await page.getByRole('button', { name: 'Publish to the library' }).click();
	await expect(page.getByText('Published: it is in the Play library now.')).toBeVisible();

	// A fresh player, no token: the library comes from the server.
	const player = await page.context().browser()!.newPage();
	await player.goto(`${test.info().project.use.baseURL}/`);
	await expect(player.getByRole('heading', { name: 'Library' })).toBeVisible();
	await expect(player.getByRole('link', { name: /Published by e2e/ })).toBeVisible();
	await player.close();
});

test('the Studio keeps working offline after the first visit', async ({ page, context }) => {
	await page.goto('/studio/');
	await page.evaluate(() => navigator.serviceWorker.ready);
	await page.reload();
	await context.setOffline(true);
	await newMaze(page);
	await expect(page.getByText('Not a valid maze yet')).toBeVisible();
});
