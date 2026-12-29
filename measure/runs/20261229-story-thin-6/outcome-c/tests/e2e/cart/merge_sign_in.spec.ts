import { test, expect, signInOnPage, Account } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';
import { CartPage } from '../../../core/pages/CartPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { Browser } from '@playwright/test';

/** Puts books into the account cart from a session of its own. */
async function fillAccountCart(browser: Browser, account: Account, lines: [number, number][]): Promise<void> {
  const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
  const api = new ShopApi(context.request);
  await api.signIn(account.email, account.password);
  for (const [bookId, quantity] of lines) await api.put(bookId, quantity);
  await context.close();
}

test.describe('E2E: guest cart merged at sign-in', () => {
  test('@regression sign-in keeps a guest-only book when the account cart is not empty', async ({ page, browser, newBook, newUser }) => {
    const guestOnly = await newBook(5, 15);
    const accountOnly = await newBook(6, 15);
    const user = await newUser();
    await fillAccountCart(browser, user, [[accountOnly.id, 1]]);
    const api = new ShopApi(page.request);
    await api.put(guestOnly.id, 2);

    await signInOnPage(page, user);

    expect(await api.quantityOf(guestOnly.id), 'the guest-only book is in the cart with quantity 2').toBe(2);
  });

  test('@regression sign-in keeps account books and takes the higher quantity', async ({ page, browser, newBook, newUser }) => {
    const c = await newBook(5, 15);
    const d = await newBook(5, 15);
    const e = await newBook(5, 15);
    const user = await newUser();
    await fillAccountCart(browser, user, [[c.id, 1], [d.id, 1], [e.id, 4]]);
    const api = new ShopApi(page.request);
    await api.put(d.id, 3);
    await api.put(e.id, 1);

    await signInOnPage(page, user);

    expect.soft(await api.quantityOf(c.id), 'the account-only book stays').toBe(1);
    expect.soft(await api.quantityOf(d.id), 'higher of guest 3 and account 1').toBe(3);
    expect.soft(await api.quantityOf(e.id), 'higher of guest 1 and account 4').toBe(4);
    const nav = new NavigationBar(page);
    await expect.soft(nav.cartBadge, 'icon right after sign-in').toHaveText('8');
    await page.reload();
    await expect(nav.cartBadge, 'icon after a reload').toHaveText('8');
  });

  test('@regression sign-in caps books held by both carts at the stock', async ({ page, browser, admin, newBook, newUser }) => {
    const h = await newBook(5, 9);
    const k = await newBook(5, 9);
    const n = await newBook(5, 9);
    const user = await newUser();
    await fillAccountCart(browser, user, [[h.id, 1], [k.id, 4], [n.id, 1]]);
    const api = new ShopApi(page.request);
    await api.put(h.id, 3);
    await api.put(k.id, 1);
    await api.put(n.id, 1);
    await admin.updateBook(h.id, { stockQuantity: 2 });
    await admin.updateBook(k.id, { stockQuantity: 2 });
    await admin.updateBook(n.id, { stockQuantity: 0 });

    await signInOnPage(page, user);

    expect.soft(await api.quantityOf(h.id), 'H is lowered to the stock').toBe(2);
    expect.soft(await api.quantityOf(k.id), 'K is lowered to the stock').toBe(2);
    expect(await api.quantityOf(n.id), 'N, out of stock, does not stay').toBe(0);
  });

  test('@regression sign-in tells the shopper the cart was changed', async ({ page, admin, newBook, newUser }) => {
    const lowered = await newBook(5, 9);
    const dropped = await newBook(5, 9);
    const user = await newUser();
    const api = new ShopApi(page.request);
    await api.put(lowered.id, 3);
    await api.put(dropped.id, 3);
    await admin.updateBook(lowered.id, { stockQuantity: 1 });
    await admin.updateBook(dropped.id, { stockQuantity: 0 });

    await signInOnPage(page, user);

    expect.soft(await api.quantityOf(lowered.id), 'quantity lowered to the stock').toBe(1);
    expect.soft(await api.quantityOf(dropped.id), 'the out-of-stock book is dropped').toBe(0);
    await expect(
      new NavigationBar(page).notifications.filter({ hasText: /cart|stock/i }),
      'the shopper is told that the cart was changed',
    ).toBeVisible();
  });

  test('@regression sign-in moves guest books into an empty account cart, capped at the stock', async ({ page, admin, newBook, newUser }) => {
    const kept = await newBook(5, 9);
    const capped = await newBook(5, 9);
    const user = await newUser();
    const api = new ShopApi(page.request);
    await api.put(kept.id, 2);
    await api.put(capped.id, 3);
    await admin.updateBook(capped.id, { stockQuantity: 1 });

    await signInOnPage(page, user);

    expect.soft(await api.quantityOf(kept.id), 'the guest book is in the account cart').toBe(2);
    expect.soft(await api.quantityOf(capped.id), 'the quantity is capped at the stock').toBe(1);
  });

  test('@regression a failed cart merge at sign-in does not lose the guest books', async ({ page, newBook, newUser }) => {
    const book = await newBook(5, 9);
    const user = await newUser();
    const api = new ShopApi(page.request);
    await api.put(book.id, 2);
    await page.route('**/api/cart/merge', (route) => route.abort('internetdisconnected'));

    await signInOnPage(page, user);
    await page.unroute('**/api/cart/merge');
    const cartPage = new CartPage(page);
    await cartPage.open();

    // then 3 also allows a warning instead of the books; no warning names them, so the books are what is asserted
    await expect(cartPage.quantity(book.title), 'the guest books are in the cart').toHaveValue('2');
  });
});
