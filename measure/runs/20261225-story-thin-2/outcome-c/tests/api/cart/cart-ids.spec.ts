import { test, expect } from '@playwright/test';
import { cfg } from '../../../core/config';
import { newGuestCookie } from '../../../core/utils/guest';

// BUG-D6: an id above 2147483647 reaches the database unchecked and gives 500.
// The id just under the limit gives a clean 404, so a 4xx is the expected answer for both.
const JUST_UNDER_LIMIT = 2147483647;
const OVER_LIMIT = 2147483648;

test.describe('Cart / Ids outside the database range', () => {
  let headers: Record<string, string>;

  test.beforeEach(() => {
    headers = { Cookie: newGuestCookie(), 'Content-Type': 'application/json' };
  });

  test('@api @regression adding a book id just under the 32-bit limit answers 404', async ({ request }) => {
    const res = await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: JUST_UNDER_LIMIT, quantity: 1 } });
    expect(res.status()).toBe(404);
  });

  test('@api @regression adding a book id above the 32-bit limit answers a client error, not 500', async ({ request }) => {
    const res = await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: OVER_LIMIT, quantity: 1 } });
    expect(res.status()).toBeGreaterThanOrEqual(400);
    expect(res.status()).toBeLessThan(500);
  });

  test('@api @regression changing a cart item id above the 32-bit limit answers a client error, not 500', async ({ request }) => {
    const res = await request.put(`${cfg.API_URL}/cart/${OVER_LIMIT}`, { headers, data: { quantity: 1 } });
    expect(res.status()).toBeGreaterThanOrEqual(400);
    expect(res.status()).toBeLessThan(500);
  });
});
