import { test, expect, cartOf, quantities, addViaBrowser, browserCall, GUEST_ON_WEBKIT } from '../../../core/fixtures/cart.fixture';
import type { Page } from '@playwright/test';

const add = (page: Page, body: unknown) => browserCall(page, 'POST', '/api/cart', body);

test.describe('API: POST /api/cart',  => {
  test.beforeEach(async ({ page, browserName }) => {
    test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
    await page.goto('/');
  });

  test('@smoke @regression @api @cart adds and then sums on the same line', async ({ page }) => {
    const first = await add(page, { bookId: 3, quantity: 2 });
    const second = await add(page, { bookId: 3, quantity: 1 });
    expect([first.status, second.status]).toEqual([201, 201]);
    expect(second.body).toMatchObject({ id: first.body.id, bookId: 3, quantity: 3 });
    expect(await cartOf(page)).toHaveLength(1);
  });

  const refused: [string, unknown, number, string | undefined][] = [
    ['quantity 0', { bookId: 3, quantity: 0 }, 400, 'VALIDATION_ERROR'],
    ['quantity -1', { bookId: 3, quantity: -1 }, 400, 'VALIDATION_ERROR'],
    ['quantity 1.5', { bookId: 3, quantity: 1.5 }, 400, 'VALIDATION_ERROR'],
    ['quantity 1000', { bookId: 3, quantity: 1000 }, 400, 'VALIDATION_ERROR'],
    ['quantity as text', { bookId: 3, quantity: '2' }, 400, 'VALIDATION_ERROR'],
    ['quantity null', { bookId: 3, quantity: null }, 400, 'VALIDATION_ERROR'],
    ['quantity missing', { bookId: 3 }, 400, 'VALIDATION_ERROR'],
    ['bookId 0', { bookId: 0, quantity: 1 }, 400, 'VALIDATION_ERROR'],
    ['bookId 1.5', { bookId: 1.5, quantity: 1 }, 400, 'VALIDATION_ERROR'],
    ['bookId as text', { bookId: '3', quantity: 1 }, 400, 'VALIDATION_ERROR'],
    ['unreadable body', '{oops', 400, undefined],
    ['unknown book', { bookId: 99999, quantity: 1 }, 404, 'BOOK_NOT_FOUND'],
    ['out of stock', { bookId: 11, quantity: 1 }, 400, 'OUT_OF_STOCK'],
    ['above stock', { bookId: 7, quantity: 5 }, 400, 'INSUFFICIENT_STOCK'],
  ];
  for (const [name, body, status, code] of refused) {
    test(`@regression @api @cart refuses ${name}`, async ({ page }) => {
      const answer = await add(page, body);
      expect(answer.status, JSON.stringify(answer.body)).toBe(status);
      if (code) expect(answer.body.code).toBe(code);
      expect(await cartOf(page)).toEqual([]);
    });
  }

  test('@regression @api @cart keeps a line at 999 when the stock is higher', async ({ page, shop }) => {
    const book = await shop.book({ stockQuantity: 1500 });
    await addViaBrowser(page, book.id, 999);
    const [line] = await cartOf(page);
    expect((await browserCall(page, 'PUT', `/api/cart/${line.id}`, { quantity: 1000 })).status).toBe(400);
    expect.soft((await add(page, { bookId: book.id, quantity: 1 })).status, '999 + 1').toBe(400);
    expect(quantities(await cartOf(page))).toEqual({ [book.id]: 999 });
  });

  test('@regression @api @cart answers an oversized bookId with a client error', async ({ page }) => {
    const answer = await add(page, { bookId: 99999999999, quantity: 1 });
    expect(answer.status, JSON.stringify(answer.body)).toBeGreaterThanOrEqual(400);
    expect(answer.status, JSON.stringify(answer.body)).toBeLessThan(500);
  });

  test('@regression @api @cart answers an oversized cart item id with a client error', async ({ page }) => {
    const answer = await browserCall(page, 'PUT', '/api/cart/99999999999', { quantity: 1 });
    expect(answer.status, JSON.stringify(answer.body)).toBeGreaterThanOrEqual(400);
    expect(answer.status, JSON.stringify(answer.body)).toBeLessThan(500);
  });

  test('@regression @api @cart two first adds of a new guest end in one cart', async ({ page, context }) => {
    // Let the page's own cart request finish first, or it sets the cookie again after the clearing
    await page.waitForLoadState('networkidle');
    await context.clearCookies;
    const statuses = await page.evaluate(async  => Promise.all([5, 6].map(async (bookId) =>
      (await fetch('/api/cart', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ bookId, quantity: 1 }) })).status,
    )));
    expect(await cartOf(page), `answers ${statuses}`).toHaveLength(statuses.filter((s) => s === 201).length);
  });
});

test.describe('API: Simultaneous adds by one user',  => {
  const rounds = [
    { name: 'five adds on an existing line', already: 1, sends: 5, each: 1, stock: 20 },
    { name: 'three adds of two with stock for one', already: 2, sends: 3, each: 2, stock: 4 },
    { name: 'two adds on a new line', already: 0, sends: 2, each: 1, stock: 20 },
  ];
  for (const round of rounds) {
    test(`@regression @api @cart ${round.name}: every 201 is counted`, async ({ page, shop }) => {
      await shop.signedIn(page);
      const book = await shop.book({ stockQuantity: round.stock });
      if (round.already) await addViaBrowser(page, book.id, round.already);
      const statuses = await page.evaluate(async ({ bookId, sends, quantity }) => Promise.all(Array.from({ length: sends }, async  =>
        (await fetch('/api/cart', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ bookId, quantity }) })).status,
      )), { bookId: book.id, sends: round.sends, quantity: round.each });
      const lines = await cartOf(page);
      const accepted = statuses.filter((s) => s === 201).length;
      expect(statuses.filter((s) => s >= 500), `answers ${statuses}`).toEqual([]);
      expect(lines).toHaveLength(1);
      expect(lines[0].quantity, `answers ${statuses}`).toBe(round.already + accepted * round.each);
      expect(lines[0].quantity).toBeLessThanOrEqual(round.stock);
    });
  }
});

test.describe('API: Other cart calls',  => {
  test('@regression @api @cart read, set, total, remove and clear stay within their limits and owner', async ({ page, shop, browser }) => {
    await shop.signedIn(page);
    const book = await shop.book({ stockQuantity: 5, price: 10 });
    await addViaBrowser(page, book.id, 2);
    const [line] = await cartOf(page);
    const url = `/api/cart/${line.id}`;

    for (const quantity of [0, -1, 1.5, 1000, 6]) {
      const answer = await browserCall(page, 'PUT', url, { quantity });
      expect(answer.status, `PUT ${quantity}`).toBe(400);
      expect(answer.body.error, `PUT ${quantity}`).toBeTruthy;
      expect(quantities(await cartOf(page))).toEqual({ [book.id]: 2 });
    }
    expect((await browserCall(page, 'PUT', url, { quantity: 5 })).status).toBe(200);
    expect((await browserCall(page, 'GET', '/api/cart/total')).body).toBe(50);

    const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const stranger = await context.newPage;
    await stranger.goto('/');
    expect((await stranger.request.post('/api/cart/merge')).status).toBe(401);
    for (const method of ['PUT', 'DELETE']) {
      const answer = await browserCall(stranger, method, url, method === 'PUT' ? { quantity: 1 } : undefined);
      expect(answer.status, `another owner, ${method}`).toBe(404);
      expect(answer.body.code).toBe('CART_ITEM_NOT_FOUND');
    }
    await context.close;

    expect((await browserCall(page, 'DELETE', url)).status).toBe(200);
    expect((await browserCall(page, 'DELETE', url)).status).toBe(404);
    await addViaBrowser(page, book.id, 1);
    expect((await browserCall(page, 'DELETE', '/api/cart')).status).toBe(200);
    expect(await cartOf(page)).toEqual([]);
  });
});
