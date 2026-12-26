import { test, expect } from '@playwright/test';
import { cfg } from '../../../core/config';
import { newGuestCookie } from '../../../core/utils/guest';

// Product owner's answers (answer:r-xxxxxxxx/1): a row id is a plain decimal integer; the guest session id
// is not returned in a body; content type and 405 answers are to be tightened; security headers are wanted.
test.describe('Cart / API contract (owner-confirmed)', () => {
  let headers: Record<string, string>;

  test.beforeEach(() => {
    headers = { Cookie: newGuestCookie(), 'Content-Type': 'application/json' };
  });

  test('@api @regression a cart item id spelled with a leading zero is refused', async ({ request }) => {
    const created = await (await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: 3, quantity: 1 } })).json();
    const res = await request.put(`${cfg.API_URL}/cart/0${created.id}`, { headers, data: { quantity: 2 } });
    expect(res.status()).toBe(400);
  });

  test('@api @regression the guest session id is not returned in the response body', async ({ request }) => {
    const cookieValue = headers.Cookie.split('=')[1];
    const res = await request.post(`${cfg.API_URL}/cart`, { headers, data: { bookId: 3, quantity: 1 } });
    expect(await res.text()).not.toContain(cookieValue);
  });

  test('@api @regression a body that is not declared as JSON is refused', async ({ request }) => {
    const res = await request.post(`${cfg.API_URL}/cart`, {
      headers: { Cookie: headers.Cookie, 'Content-Type': 'text/plain' },
      data: JSON.stringify({ bookId: 3, quantity: 1 }),
    });
    expect(res.status()).toBeGreaterThanOrEqual(400);
    expect(res.status()).toBeLessThan(500);
  });

  test('@api @regression an unsupported method answers 405 with an Allow header', async ({ request }) => {
    const res = await request.patch(`${cfg.API_URL}/cart`, { headers, data: {} });
    expect(res.status()).toBe(405);
    expect(res.headers()['allow']).toBeTruthy();
  });

  test('@api @regression API answers carry X-Content-Type-Options: nosniff', async ({ request }) => {
    const res = await request.get(`${cfg.API_URL}/cart`, { headers });
    expect(res.headers()['x-content-type-options']).toBe('nosniff');
  });
});
