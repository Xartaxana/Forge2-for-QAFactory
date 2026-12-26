import { test, expect, BrowserContext, Page } from '@playwright/test';
import { findBook, CartApi, CartLine, StandBook } from '../../../core/fixtures/guestCart.fixture';
import {
  registerShopper, signedInApi, adminApi, AdminApi, bookNow, meId, summarise, newGuestBrowser, loginOnPage, signInThroughPage, Shopper,
} from '../../../core/fixtures/accounts.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { NavBar } from '../../../core/pages/NavBar';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { cfg } from '../../../core/config';
import { readToasts } from '../../../core/utils/toasts';

/*
 * Cases (group g2, e2e): the cart of a signed-in account: adding as a regular user and as the admin, the wishlist's
 * Move to cart, the guest cart merged at sign-in, and checkout from the added items.
 * Start: stand after ../reset-stand.sh; every test registers its own shopper and signs in through the login page in its
 * own browser context (no stored session); the admin signs in with EMAIL_USER / EMAIL_PASS the same way. Where a stock
 * must change under a cart the test makes a book of its own through the admin API and removes it at the end.
 * Cleanup: the carts a test filled are cleared; the shopper accounts and the orders of CHK-49 stay until a reseed (the
 * product has no delete-account and no delete-order call). Seeded books are read, and only CHK-49 lowers their stock.
 * Sources: ticket XPANBFLFA-44 (R1/R3), README ("Guest cart that follows you into your account at sign-in",
 * "creates an order ... and reduces stock"), AUTH.md (merge: higher quantity wins, capped at stock), openapi (quote,
 * orders), the person's answers r-xxxxxxxx/3 (guest books of a non-empty account cart stay: both books), /5(d) (a failed
 * Move to cart leaves the book in the wishlist), /2 (price follows the book), /6 (quantity limits).
 * Outside sides: none. The app's own payment stand-in answers the card 4242424242424242; it is the product's part.
 */
const CARD = { number: '4242424242424242', expiry: '12/30', cvc: '123' };

async function addByCard(page: Page, bookId: number, title: string): Promise<void> {
  const catalog = new CatalogPage(page);
  await catalog.open(`?query=${encodeURIComponent(title)}`);
  const added = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
  await catalog.clickAdd(bookId);
  expect((await added).status()).toBe(201);
}

async function addByDetailPage(page: Page, bookId: number, quantity: string): Promise<void> {
  const detail = new BookDetailPage(page);
  await detail.open(bookId);
  await detail.setQuantity(quantity);
  const added = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
  await detail.clickAdd();
  expect((await added).status()).toBe(201);
}

const cents = (n: number) => Math.round(n * 100);
const dollars = (c: number) => `$${(c / 100).toFixed(2)}`;

test.describe('Cart / signed-in account', () => {
  let session: { ctx: BrowserContext; page: Page } | undefined;
  let keepWholeCart = false; // the admin's cart is shared with other tests: that test removes only its own line
  test.afterEach(async () => {
    if (session) {
      if (!keepWholeCart) await session.page.request.delete(`${cfg.API_URL}/cart`).catch(() => undefined);
      await session.ctx.close();
      session = undefined;
      keepWholeCart = false;
    }
  });

  test('@regression CHK-7 a regular user adds from the book page: quantity 1 and quantity 3 lines belong to the account and the cart page shows price x quantity', async ({ browser }) => {
    const shopper = await registerShopper();
    session = await signInThroughPage(browser, shopper.email, shopper.password);
    const { page } = session;
    const [gatsby, hobbit] = await Promise.all([findBook('The Great Gatsby'), findBook('The Hobbit')]);
    await addByDetailPage(page, gatsby.id, '1');
    await addByDetailPage(page, hobbit.id, '3');

    const lines = (await (await page.request.get(`${cfg.API_URL}/cart`)).json()) as Array<{ id: number; bookId: number; quantity: number; userId: number | null; sessionId: string | null }>;
    const me = await meId(page.request);
    expect(lines.map((l) => [l.bookId, l.quantity, l.userId, l.sessionId])).toEqual([[gatsby.id, 1, me, null], [hobbit.id, 3, me, null]]);
    const cart = new CartPage(page);
    await cart.open();
    await expect(cart.subtotal(lines[0].id)).toContainText(dollars(cents(gatsby.price)));
    await expect(cart.subtotal(lines[1].id)).toContainText(dollars(cents(hobbit.price) * 3));
    await expect(cart.total).toHaveText(dollars(cents(gatsby.price) + cents(hobbit.price) * 3));
    await expect(new NavBar(page).cartBadge).toHaveText('4');
  });

  test('@regression CHK-12 a regular user adds from the catalogue card and the line is in the account cart with quantity 1', async ({ browser }) => {
    const shopper = await registerShopper();
    session = await signInThroughPage(browser, shopper.email, shopper.password);
    const { page } = session;
    const book = await findBook('1984');
    await addByCard(page, book.id, book.title);
    const me = await meId(page.request);
    const lines = (await (await page.request.get(`${cfg.API_URL}/cart`)).json()) as Array<{ bookId: number; quantity: number; userId: number | null; sessionId: string | null }>;
    expect(lines.map((l) => [l.bookId, l.quantity, l.userId, l.sessionId])).toEqual([[book.id, 1, me, null]]);
    await expect(new NavBar(page).cartBadge).toHaveText('1');
  });

  test('@regression CHK-13 the admin adds from the catalogue card and the line is in the admin account cart with quantity 1', async ({ browser }) => {
    session = await signInThroughPage(browser, cfg.EMAIL_USER, cfg.EMAIL_PASS);
    keepWholeCart = true;
    const { page } = session;
    // the admin's cart is shared with the CHK-40 API test: this test reads only its own book's line and removes it
    const book = await findBook('Sapiens');
    await addByCard(page, book.id, book.title);
    const me = await meId(page.request);
    const lines = (await (await page.request.get(`${cfg.API_URL}/cart`)).json()) as Array<{ id: number; bookId: number; quantity: number; userId: number | null }>;
    const mine = lines.filter((l) => l.bookId === book.id);
    try {
      expect(mine.map((l) => [l.quantity, l.userId])).toEqual([[1, me]]);
      await expect(new NavBar(page).cartBadge).toBeVisible();
    } finally {
      for (const l of mine) await page.request.delete(`${cfg.API_URL}/cart/${l.id}`);
    }
  });

  test('@regression CHK-32 Move to cart on an in-stock wishlist book puts one copy in the cart and takes the book off the wishlist', async ({ browser }) => {
    const shopper = await registerShopper();
    session = await signInThroughPage(browser, shopper.email, shopper.password);
    const { page } = session;
    const book = await findBook('The Hobbit');
    expect((await page.request.post(`${cfg.API_URL}/wishlist`, { data: { bookId: book.id } })).status()).toBe(201);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await expect(wishlist.moveButton(book.id)).toBeEnabled();
    await wishlist.clickMove(book.id);
    await expect.poll(async () => (await readToasts(page)).map((t) => t.text).join('|')).toContain('Moved to cart');
    const lines = (await (await page.request.get(`${cfg.API_URL}/cart`)).json()) as Array<{ bookId: number; quantity: number }>;
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[book.id, 1]]);
    const saved = (await (await page.request.get(`${cfg.API_URL}/wishlist`)).json()) as Array<{ book: { id: number } }>;
    expect(saved.map((s) => s.book.id)).not.toContain(book.id);
    await expect(wishlist.item(book.id)).toHaveCount(0);
    await expect(new NavBar(page).cartBadge).toHaveText('1');
  });

  // Answer r-xxxxxxxx/9: Move to cart is an ordinary add of one copy under the same rules (not above the stock), then the book leaves the wishlist.
  test('@regression CHK-33 Move to cart on a book already in the cart (2 copies) makes it 3 and takes the book off the wishlist', async ({ browser }) => {
    const shopper = await registerShopper();
    session = await signInThroughPage(browser, shopper.email, shopper.password);
    const { page } = session;
    const book = await findBook('The Hobbit');
    expect((await page.request.post(`${cfg.API_URL}/cart`, { data: { bookId: book.id, quantity: 2 } })).status()).toBe(201);
    expect((await page.request.post(`${cfg.API_URL}/wishlist`, { data: { bookId: book.id } })).status()).toBe(201);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await wishlist.clickMove(book.id);
    await expect.poll(async () => (await readToasts(page)).map((t) => t.text).join('|')).toContain('Moved to cart');
    const lines = (await (await page.request.get(`${cfg.API_URL}/cart`)).json()) as Array<{ bookId: number; quantity: number }>;
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[book.id, 3]]);
    const saved = (await (await page.request.get(`${cfg.API_URL}/wishlist`)).json()) as Array<{ book: { id: number } }>;
    expect(saved.map((s) => s.book.id)).not.toContain(book.id);
    await expect(new NavBar(page).cartBadge).toHaveText('3');
  });

  test('@regression CHK-33 Move to cart on a book whose whole stock is already in the cart is refused, the cart stays and the book stays on the wishlist', async ({ browser }) => {
    const admin = await adminApi();
    const shopper = await registerShopper();
    session = await signInThroughPage(browser, shopper.email, shopper.password);
    const { page } = session;
    try {
      const book = await admin.makeBook(9.99, 2);
      expect((await page.request.post(`${cfg.API_URL}/cart`, { data: { bookId: book.id, quantity: 2 } })).status()).toBe(201);
      expect((await page.request.post(`${cfg.API_URL}/wishlist`, { data: { bookId: book.id } })).status()).toBe(201);
      const wishlist = new WishlistPage(page);
      await wishlist.open();
      await wishlist.clickMove(book.id);
      await expect.poll(async () => (await readToasts(page)).map((t) => t.text).join('|')).not.toBe('');
      const lines = (await (await page.request.get(`${cfg.API_URL}/cart`)).json()) as Array<{ bookId: number; quantity: number }>;
      expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[book.id, 2]]);
      const saved = (await (await page.request.get(`${cfg.API_URL}/wishlist`)).json()) as Array<{ book: { id: number } }>;
      expect(saved.map((s) => s.book.id)).toContain(book.id);
    } finally {
      await admin.dispose();
    }
  });
});

/*
 * CHK-34: the guest cart is built by calls in a browser that has no sign-in, then that browser signs in through the
 * login page (which calls the merge). The account's own cart is made first through its API.
 */
test.describe('Cart / guest cart merged at sign-in', () => {
  let admin: AdminApi;
  let shopper: Shopper;
  let account: CartApi;
  let guestSession: { ctx: BrowserContext; page: Page };
  test.beforeEach(async ({ browser }) => {
    admin = await adminApi();
    shopper = await registerShopper();
    account = await signedInApi(shopper.email, shopper.password);
    guestSession = await newGuestBrowser(browser);
  });
  test.afterEach(async () => {
    await guestSession.page.request.delete(`${cfg.API_URL}/cart`).catch(() => undefined);
    await guestSession.ctx.close();
    await account.clear();
    await account.ctx.dispose();
    await admin.dispose();
  });

  const guestAdd = async (bookId: number, quantity: number) => {
    const r = await guestSession.page.request.post(`${cfg.API_URL}/cart`, { data: { bookId, quantity } });
    expect(r.status()).toBe(201);
  };
  const signInAndRead = async () => {
    await loginOnPage(guestSession.page, shopper.email, shopper.password);
    const lines = (await (await guestSession.page.request.get(`${cfg.API_URL}/cart`)).json()) as CartLine[];
    return sorted(summarise(lines));
  };
  const sorted = (rows: Array<[number, number]>) => [...rows].sort((a, b) => a[0] - b[0]);

  test('@regression CHK-34 (a) an empty account cart receives every guest line with its quantity', async () => {
    const [gatsby, hobbit] = await Promise.all([findBook('The Great Gatsby'), findBook('The Hobbit')]);
    await guestAdd(gatsby.id, 2);
    await guestAdd(hobbit.id, 1);
    expect(await signInAndRead()).toEqual(sorted([[gatsby.id, 2], [hobbit.id, 1]]));
    await expect(new NavBar(guestSession.page).cartBadge).toHaveText('3');
  });

  test('@regression CHK-34 (b) the same book in both carts, guest 3 and account 1: one line, quantity 3', async () => {
    const book = await findBook('The Hobbit');
    await account.add(book.id, 1);
    await guestAdd(book.id, 3);
    expect(await signInAndRead()).toEqual([[book.id, 3]]);
  });

  test('@regression CHK-34 (b) the same book in both carts, guest 1 and account 3: one line, quantity 3', async () => {
    const book = await findBook('The Hobbit');
    await account.add(book.id, 3);
    await guestAdd(book.id, 1);
    expect(await signInAndRead()).toEqual([[book.id, 3]]);
  });

  // The person's answer r-xxxxxxxx/3: both books stay; "if a guest book vanishes at sign-in, that is a bug".
  test('@regression CHK-34 (c) an account cart that holds other books keeps them and also receives the guest books', async () => {
    const [sapiens, gatsby, hobbit] = await Promise.all([findBook('Sapiens'), findBook('The Great Gatsby'), findBook('The Hobbit')]);
    await account.add(sapiens.id, 2);
    await guestAdd(gatsby.id, 3);
    await guestAdd(hobbit.id, 1);
    expect(await signInAndRead()).toEqual(sorted([[sapiens.id, 2], [gatsby.id, 3], [hobbit.id, 1]]));
  });

  test('@regression CHK-34 (d) a guest quantity above the stock is capped at the stock at sign-in', async () => {
    const book: StandBook = await admin.makeBook(9.5, 5);
    await guestAdd(book.id, 5);
    await admin.setBook(book.id, { stockQuantity: 3 });
    expect(await signInAndRead()).toEqual([[book.id, 3]]);
  });

  test('@regression CHK-34 (e) a guest book whose stock fell to 0 is dropped at sign-in and the other guest line stays', async () => {
    const gone: StandBook = await admin.makeBook(9.5, 2);
    const gatsby = await findBook('The Great Gatsby');
    await guestAdd(gone.id, 1);
    await guestAdd(gatsby.id, 1);
    await admin.setBook(gone.id, { stockQuantity: 0 });
    expect(await signInAndRead()).toEqual([[gatsby.id, 1]]);
  });

  // CHK-36: the merge call fails (a stubbed 500): a shopper must not lose the chosen books with only a success message.
  test('@regression CHK-36 when the merge fails at sign-in the guest books are not lost without a word', async () => {
    const gatsby = await findBook('The Great Gatsby');
    await guestAdd(gatsby.id, 2);
    await guestSession.page.route('**/api/cart/merge', (route) => route.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: 'Internal server error' }) }));
    await loginOnPage(guestSession.page, shopper.email, shopper.password);
    const lines = (await (await guestSession.page.request.get(`${cfg.API_URL}/cart`)).json()) as CartLine[];
    const toasts = await readToasts(guestSession.page);
    const told = toasts.some((t) => t.type === 'error' || t.type === 'warning');
    expect(told || summarise(lines).length > 0, `cart after sign-in ${JSON.stringify(summarise(lines))}, toasts ${JSON.stringify(toasts.map((t) => t.text))}`).toBe(true);
  });
});

/*
 * CHK-50: stock cut under a cart line before checkout; the shopper must see which book is short and how many remain
 * (answer r-xxxxxxxx/7). The book is the test's own, made through the admin API and removed at the end.
 */
test.describe('Cart / stock cut under a cart line', () => {
  test('@regression CHK-50 checkout after the stock fell below the cart quantity names the short book and how many copies remain', async ({ browser }) => {
    const admin = await adminApi();
    const shopper = await registerShopper({ verified: true });
    const { ctx, page } = await signInThroughPage(browser, shopper.email, shopper.password);
    try {
      const book = await admin.makeBook(12.5, 9);
      expect((await page.request.post(`${cfg.API_URL}/cart`, { data: { bookId: book.id, quantity: 6 } })).status()).toBe(201);
      await admin.setBook(book.id, { stockQuantity: 4 });
      const cart = new CartPage(page);
      await cart.open();
      await cart.checkoutButton.click();
      await new CheckoutPage(page).root.waitFor();
      await expect.poll(async () => (await readToasts(page)).length, { timeout: 10_000 }).toBeGreaterThan(0);
      const words = (await readToasts(page)).map((t) => t.text).join(' | ');
      expect(words).toContain(book.title);
      expect(words.split(book.title).join(''), 'the refusal says how many copies remain (4)').toMatch(/\b4\b/);
    } finally {
      await page.request.delete(`${cfg.API_URL}/cart`).catch(() => undefined);
      await ctx.close();
      await admin.dispose();
    }
  });
});

test.describe('Cart / checkout from the added items', () => {
  test('@regression CHK-49 the quote equals the cart lines, the order lowers the stock by the cart quantities and empties the cart', async ({ browser }) => {
    const shopper = await registerShopper();
    const { ctx, page } = await signInThroughPage(browser, shopper.email, shopper.password);
    try {
      const [gatsby, hobbit] = await Promise.all([findBook('The Great Gatsby'), findBook('The Hobbit')]);
      const user = await signedInApi(shopper.email, shopper.password);
      await user.add(gatsby.id, 2);
      await user.add(hobbit.id, 1);
      const before = { gatsby: (await bookNow(page.request, gatsby.id)).stockQuantity, hobbit: (await bookNow(page.request, hobbit.id)).stockQuantity };
      const lines = await user.lines();
      expect(summarise(lines)).toEqual([[gatsby.id, 2], [hobbit.id, 1]]);
      const expectedSubtotal = cents(gatsby.price) * 2 + cents(hobbit.price);

      const cart = new CartPage(page);
      await cart.open();
      await cart.checkoutButton.click();
      const checkout = new CheckoutPage(page);
      await checkout.root.waitFor();
      await expect(checkout.summarySubtotal).toHaveText(dollars(expectedSubtotal));
      const quoted = (await (await user.ctx.post('checkout/quote', { data: { shippingMethod: 'STANDARD' } })).json()) as { subtotal: number; total: number };
      expect(cents(quoted.subtotal)).toBe(expectedSubtotal);
      await expect(checkout.summaryTotal).toHaveText(dollars(cents(quoted.total)));

      await checkout.fillOrderForm('E2E Shopper', '1 Test Street, Testville', CARD);
      await checkout.clickPlaceOrder();
      await expect.poll(async () => (await readToasts(page)).map((t) => t.text).join('|'), { timeout: 15_000 }).toContain('Order placed successfully');

      expect(await user.lines()).toEqual([]);
      await expect(new NavBar(page).cartBadge).toHaveCount(0);
      expect((await bookNow(page.request, gatsby.id)).stockQuantity).toBe(before.gatsby - 2);
      expect((await bookNow(page.request, hobbit.id)).stockQuantity).toBe(before.hobbit - 1);
      const orders = (await (await user.ctx.get('orders')).json()) as Array<{ totalAmount?: number; total?: number; orderItems: Array<{ bookId: number; quantity: number; price: number }> }>;
      expect(orders).toHaveLength(1);
      expect(orders[0].orderItems.map((i) => [i.bookId, i.quantity]).sort()).toEqual([[gatsby.id, 2], [hobbit.id, 1]].sort());
      await user.ctx.dispose();
    } finally {
      await ctx.close();
    }
  });
});
