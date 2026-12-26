import { test, expect, findBook } from '../../../core/fixtures/guestCart.fixture';
import { LoginPage } from '../../../core/pages/LoginPage';
import { NavBar } from '../../../core/pages/NavBar';
import { cfg } from '../../../core/config';

/*
 * Case (group g1, API with a signed-in side): a cart line belongs to one owner (REQ-14; the person's answer r-xxxxxxxx/5(b)).
 * Start: stand after ../reset-stand.sh; guest A with a line of 2 copies of "1984"; the regular user (USER_EMAIL) signed in
 * through the UI in its own browser context, with an empty cart. Cleanup: both carts are cleared.
 */
test('@api @regression CHK-51 a signed-in user cannot change or remove a guest line, and a guest cannot touch the user line', async ({ guest, browser }) => {
  const book = await findBook('1984');
  const guestLine = (await (await guest.add(book.id, 2)).json()) as { id: number };

  const ctx = await browser.newContext({ storageState: { cookies: [], origins: [] } });
  try {
    const page = await ctx.newPage();
    await page.goto(cfg.BASE_URL);
    await new LoginPage(page).login(process.env.USER_EMAIL!, process.env.USER_PASSWORD!);
    await expect(new NavBar(page).logoutButton).toBeVisible();

    const put = await ctx.request.put(`${cfg.API_URL}/cart/${guestLine.id}`, { data: { quantity: 5 } });
    expect(put.status()).toBe(404);
    expect((await put.json()).code).toBe('CART_ITEM_NOT_FOUND');
    const del = await ctx.request.delete(`${cfg.API_URL}/cart/${guestLine.id}`);
    expect(del.status()).toBe(404);
    expect((await del.json()).code).toBe('CART_ITEM_NOT_FOUND');
    expect((await guest.lines()).map((l) => [l.id, l.quantity])).toEqual([[guestLine.id, 2]]);

    // The other way: the user's own line is out of reach for the guest.
    const userLine = (await (await ctx.request.post(`${cfg.API_URL}/cart`, { data: { bookId: book.id, quantity: 1 } })).json()) as { id: number };
    const guestPut = await guest.update(userLine.id, 4);
    expect(guestPut.status()).toBe(404);
    const guestDel = await guest.remove(userLine.id);
    expect(guestDel.status()).toBe(404);
    const userLines = (await (await ctx.request.get(`${cfg.API_URL}/cart`)).json()) as Array<{ id: number; quantity: number }>;
    expect(userLines.map((l) => [l.id, l.quantity])).toEqual([[userLine.id, 1]]);
    await ctx.request.delete(`${cfg.API_URL}/cart`);
  } finally {
    await ctx.close();
  }
});
