import { test, expect, findBook, CartApi } from '../../../core/fixtures/guestCart.fixture';
import { registerShopper, signedInApi, signInByApi, adminApi, AdminApi, meId, summarise, bookNow } from '../../../core/fixtures/accounts.fixture';
import { cfg } from '../../../core/config';
import { request as pwRequest } from '@playwright/test';

/*
 * Cases (group g2, API with signed-in sides): the cart of a signed-in account, its separation from the guest cart,
 * the merge call, and the price an admin changes under a cart.
 * Start: stand after ../reset-stand.sh. Each test registers its own shopper (REGISTER, no delete call exists, the
 * account stays until a reseed) and, where a price or stock must change, an admin-made book of its own, removed at the
 * end together with the carts. Seeded books are only read.
 * Sources: docs/openapi.json (cart, merge, quote), AUTH.md ("a bookstore_session_id cookie identifies a guest cart"),
 * the person's answers r-xxxxxxxx/2 (the cart price follows the book) and /5(b) (each sees only its own cart).
 * Outside sides: none (the app's own payment stand-in is not used here).
 */
let admin: AdminApi;
test.beforeEach(async () => {
  admin = await adminApi();
});
test.afterEach(async () => {
  await admin.dispose();
});

test.describe('Cart API / account cart', () => {
  test('@api @regression CHK-24 a signed-in add lands in the account cart and not in the guest cart of the same browser', async ({ guest }) => {
    const shopper = await registerShopper();
    const gatsby = await findBook('The Great Gatsby');
    const hobbit = await findBook('The Hobbit');

    // One browser: first a guest cookie with a line of its own, then the same jar signs in.
    await guest.add(gatsby.id, 1);
    const guestOnly = await pwRequest.newContext({ baseURL: cfg.API_URL.replace(/\/?$/, '/'), storageState: await guest.ctx.storageState() });
    await signInByApi(guest.ctx, shopper.email, shopper.password);
    const userId = await meId(guest.ctx);

    const add = await guest.add(hobbit.id, 2);
    expect(add.status()).toBe(201);
    const line = (await add.json()) as { userId: number | null; sessionId: string | null };
    expect(line.userId).toBe(userId);
    expect(line.sessionId).toBeNull();

    expect(summarise(await guest.lines())).toEqual([[hobbit.id, 2]]);
    // The guest cookie alone still has only the guest's own line.
    expect(summarise(await new CartApi(guestOnly).lines())).toEqual([[gatsby.id, 1]]);
    await new CartApi(guestOnly).clear();
    await guestOnly.dispose();
    await guest.clear();
  });

  test('@api @regression CHK-40 admin, user and guest each add one book and each cart holds only its own line', async ({ guest }) => {
    const shopper = await registerShopper();
    const user = await signedInApi(shopper.email, shopper.password);
    const [gatsby, hobbit, sapiens] = await Promise.all([findBook('The Great Gatsby'), findBook('The Hobbit'), findBook('Sapiens')]);
    try {
      expect((await admin.add(gatsby.id, 1)).status()).toBe(201);
      expect((await user.add(hobbit.id, 2)).status()).toBe(201);
      expect((await guest.add(sapiens.id, 3)).status()).toBe(201);

      // the admin's cart is shared with the admin-role e2e test: look at the three books of this test only
      const adminBooks = (await admin.lines()).map((l) => l.bookId);
      expect(adminBooks).toContain(gatsby.id);
      expect(adminBooks).not.toContain(hobbit.id);
      expect(adminBooks).not.toContain(sapiens.id);
      expect(summarise(await user.lines())).toEqual([[hobbit.id, 2]]);
      expect(summarise(await guest.lines())).toEqual([[sapiens.id, 3]]);
      // the totals are per owner as well
      expect(await user.total()).toBeCloseTo(hobbit.price * 2, 2);
      expect(await guest.total()).toBeCloseTo(sapiens.price * 3, 2);
    } finally {
      for (const l of (await admin.lines()).filter((x) => x.bookId === gatsby.id)) await admin.remove(l.id);
      await user.clear();
      await user.ctx.dispose();
    }
  });

  test('@api @regression CHK-35 the merge call moves every guest line once and a second call leaves the cart as it was', async ({ guest }) => {
    const shopper = await registerShopper();
    const gatsby = await findBook('The Great Gatsby');
    const hobbit = await findBook('The Hobbit');
    await guest.add(gatsby.id, 2);
    await guest.add(hobbit.id, 1);

    await signInByApi(guest.ctx, shopper.email, shopper.password);
    const first = await guest.ctx.post('cart/merge');
    expect(first.status()).toBe(200);
    expect((await first.json()) as { merged: number }).toEqual({ merged: 2 });
    const afterFirst = summarise(await guest.lines());
    expect(afterFirst.sort()).toEqual([[gatsby.id, 2], [hobbit.id, 1]].sort());

    const second = await guest.ctx.post('cart/merge');
    expect(second.status()).toBe(200);
    expect(summarise(await guest.lines()).sort()).toEqual(afterFirst);
    expect(await guest.total()).toBeCloseTo(gatsby.price * 2 + hobbit.price, 2);
    await guest.clear();
  });

  test('@api @regression CHK-35 the merge call without a session is refused 401 UNAUTHORIZED and the guest line stays', async ({ guest }) => {
    const gatsby = await findBook('The Great Gatsby');
    await guest.add(gatsby.id, 1);
    const r = await guest.ctx.post('cart/merge');
    expect(r.status()).toBe(401);
    expect((await r.json()).code).toBe('UNAUTHORIZED');
    expect(summarise(await guest.lines())).toEqual([[gatsby.id, 1]]);
  });

  test('@api @regression CHK-54 after an admin changes the price of a book in a cart the cart total and the quote use the new price', async () => {
    const shopper = await registerShopper();
    const user = await signedInApi(shopper.email, shopper.password);
    const book = await admin.makeBook(10, 5);
    try {
      expect((await user.add(book.id, 2)).status()).toBe(201);
      const quote = async () => {
        const r = await user.ctx.post('checkout/quote', { data: { shippingMethod: 'STANDARD' } });
        expect(r.status()).toBe(200);
        return ((await r.json()) as { subtotal: number }).subtotal;
      };
      // control: before the change both readers agree on 2 x 10.00
      expect(await user.total()).toBeCloseTo(20, 2);
      expect(await quote()).toBeCloseTo(20, 2);

      await admin.setBook(book.id, { price: 12.5 });

      expect(summarise(await user.lines())).toEqual([[book.id, 2]]);
      expect(await user.total()).toBeCloseTo(25, 2);
      expect(await quote()).toBeCloseTo(25, 2);
    } finally {
      await user.clear();
      await user.ctx.dispose();
    }
  });

  test('@api @regression CHK-41 an account whose email is not confirmed fills a cart and is refused an order with 403 EMAIL_NOT_VERIFIED', async () => {
    const shopper = await registerShopper({ verified: false });
    const user = await signedInApi(shopper.email, shopper.password);
    const gatsby = await findBook('The Great Gatsby');
    try {
      const me = (await (await user.ctx.get('account/me')).json()) as { emailVerified: boolean };
      expect(me.emailVerified).toBe(false);
      expect((await user.add(gatsby.id, 2)).status()).toBe(201);
      expect(summarise(await user.lines())).toEqual([[gatsby.id, 2]]);

      const order = await user.ctx.post('orders', {
        data: {
          card: { number: '4242424242424242', expMonth: 12, expYear: 2030, cvc: '123' },
          customerName: 'E2E Shopper', customerEmail: shopper.email, customerAddress: '1 Test Street, Testville',
        },
      });
      expect(order.status()).toBe(403);
      expect((await order.json()).code).toBe('EMAIL_NOT_VERIFIED');
      expect(summarise(await user.lines())).toEqual([[gatsby.id, 2]]);
      expect((await bookNow(user.ctx, gatsby.id)).stockQuantity).toBe(gatsby.stockQuantity);
    } finally {
      await user.clear();
      await user.ctx.dispose();
    }
  });
});
