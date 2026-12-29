import { test, expect } from '../../../core/fixtures/shop.fixture';
import { CartPage } from '../../../core/pages/CartPage';
import { PLAIN_FAILURE, TECHNICAL_TEXT } from '../../../core/pages/ShopPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';

test.describe('Cart / Cart page', () => {
  test('@regression a new quantity is saved and the amounts follow', async ({ guest, makeBook }) => {
    const book = await makeBook(20, 19.99);
    await guest.api.add(book.id, 1);
    const [line] = await guest.api.cart();
    const cart = new CartPage(guest.page);
    await cart.openCart();
    await cart.typeQuantity(line.id, ['5']);
    await expect(cart.subtotal(line.id)).toContainText('$99.95');
    await expect(cart.total).toHaveText('$99.95');
    await expect(cart.badge).toHaveText('5');
    expect(await guest.api.quantitiesOf(book.id)).toEqual([5]);
  });

  test('@regression a quantity of two digits can be typed', async ({ guest, makeBook }) => {
    const book = await makeBook(20);
    await guest.api.add(book.id, 1);
    const [line] = await guest.api.cart();
    const cart = new CartPage(guest.page);
    await cart.openCart();
    await cart.typeQuantity(line.id, ['1', '2']);
    await expect.soft(cart.quantity(line.id), 'the field keeps focus').toBeFocused();
    await cart.typeQuantity(line.id, ['1', '5']);
    await expect.soft(cart.quantity(line.id)).toHaveValue('15');
    expect(await guest.api.quantitiesOf(book.id)).toEqual([15]);
  });

  // The owner: "Valid quantity is required" is clear enough; naming the allowed values is not required.
  const refused = [
    { label: 'above stock', keys: ['9'], stock: 5, reason: /only 5|5 (copies )?(in stock|available|left)|(exceeds|more than)[^.]*stock/i },
    { label: 'zero', keys: ['0'], stock: 20, reason: /valid quantity|at least 1|minimum|greater than (0|zero)|positive|between 1|1 (to|and|-) ?999/i },
    { label: 'negative', keys: ['-', '1'], stock: 20, reason: /valid quantity|at least 1|minimum|greater than (0|zero)|positive|between 1|1 (to|and|-) ?999/i },
    { label: 'fraction', keys: ['1', '.', '5'], stock: 20, reason: /valid quantity|whole number|integer|decimal|fraction|between 1|1 (to|and|-) ?999/i },
    { label: 'above 999', keys: ['1', '0', '0', '0'], stock: 2000, reason: /valid quantity|999/ },
  ];
  for (const { label, keys, stock, reason } of refused) {
    test(`@regression the quantity field refuses: ${label}`, async ({ guest, makeBook }) => {
      const book = await makeBook(stock);
      await guest.api.add(book.id, 2);
      const [line] = await guest.api.cart();
      const cart = new CartPage(guest.page);
      await cart.openCart();
      const messages = await cart.recordToasts();
      await cart.typeQuantity(line.id, keys);
      await expect.configure({ soft: true }).poll(async () => (await messages()).join(' '), { message: 'the refusal gives its reason' }).toMatch(reason);
      expect(await guest.api.quantitiesOf(book.id), 'the line keeps its quantity').toEqual([2]);
    });
  }

  test('@regression removal, badge and adding again', async ({ user, makeBook }) => {
    const [first, second] = [await makeBook(), await makeBook()];
    await user.api.add(first.id, 2);
    await user.api.add(second.id, 3);
    const [line, other] = await user.api.cart();
    const cart = new CartPage(user.page);
    await cart.openCart();
    await cart.remove(line.id);
    await expect(cart.line(line.id)).toHaveCount(0);
    await expect(cart.badge).toHaveText('3');
    expect(await user.api.quantitiesOf(first.id)).toEqual([]);
    await user.api.add(first.id, 4);
    expect(await user.api.quantitiesOf(first.id), 'added again with the new quantity').toEqual([4]);
    await cart.openCart();
    for (const { id } of await user.api.cart()) await cart.remove(id);
    await expect(cart.emptyMessage).toBeVisible();
    await expect(cart.line(other.id)).toHaveCount(0);
    await expect(cart.badge).toHaveCount(0);

    await user.api.add(first.id, 1);
    expect((await user.api.order()).status).toBe(201);
    await cart.openCart();
    await expect(cart.badge, 'after an order').toHaveCount(0);
    await user.api.add(first.id, 1);
    await cart.openCart();
    await expect(cart.badge).toHaveText('1');
    await cart.logout();
    await expect(cart.badge, 'after sign-out').toHaveCount(0);
  });

  test('@regression the cart shows the price of now and exact sums', async ({ guest, admin, makeBook }) => {
    const [cent, dime, dear] = [await makeBook(5, 0.01), await makeBook(5, 0.1), await makeBook(999, 9999.99)];
    await guest.api.add(cent.id, 1);
    await guest.api.add(dime.id, 3);
    await guest.api.add(dear.id, 999);
    const cart = new CartPage(guest.page);
    await cart.openCart();
    await expect(cart.total).toHaveText('$9989990.32');
    expect(await guest.api.total()).toBe(9989990.32);
    await admin.updateBook(dear.id, { price: 5 });
    await cart.openCart();
    await expect(cart.total).toHaveText('$4995.31');
    expect(await guest.api.total()).toBe(4995.31);
  });

  test('@regression a deleted book leaves the cart and another can be added', async ({ user, admin, makeBook }) => {
    const [gone, kept] = [await makeBook(), await makeBook()];
    await user.api.add(gone.id, 1);
    await admin.deleteBook(gone.id);
    const cart = new CartPage(user.page);
    await cart.openCart();
    await expect(cart.emptyMessage).toBeVisible();
    await expect(cart.badge).toHaveCount(0);
    expect((await user.api.add(kept.id, 1)).status).toBe(201);
  });

  test('@regression a server error on a quantity change is told in plain words', async ({ guest, makeBook }) => {
    const book = await makeBook(20);
    await guest.api.add(book.id, 2);
    const [line] = await guest.api.cart();
    const cart = new CartPage(guest.page);
    await cart.openCart();
    await guest.page.route('**/api/cart/*', (route) =>
      route.request().method() === 'PUT'
        ? route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } })
        : route.continue(),
    );
    await cart.quantity(line.id).press('ArrowUp');
    await expect(cart.toasts.first()).toBeVisible();
    const said = await cart.toasts.first().innerText(); // read once: the message closes by itself
    expect(said, 'plain words that the change did not succeed').toMatch(PLAIN_FAILURE);
    expect(said, 'no technical text').not.toMatch(TECHNICAL_TEXT);
  });

  for (const act of ['Remove', 'a new quantity'] as const) {
    test(`@regression a line removed elsewhere: after ${act} is refused the page shows the cart as it is`, async ({ guest, makeBook }) => {
      const [gone, kept] = [await makeBook(20, 10), await makeBook(20, 5)];
      await guest.api.add(gone.id, 2);
      await guest.api.add(kept.id, 1);
      const line = (await guest.api.cart()).find((l) => l.bookId === gone.id)!;
      const cart = new CartPage(guest.page);
      await cart.openCart();
      expect((await guest.api.remove(line.id)).status).toBe(200);
      if (act === 'Remove') await cart.remove(line.id);
      else await cart.quantity(line.id).press('ArrowUp');
      await expect.soft(cart.line(line.id), 'the removed line').toHaveCount(0);
      await expect.soft(cart.total).toHaveText('$5.00');
      await expect.soft(cart.badge).toHaveText('1');
    });
  }

  for (const failure of ['server error', 'cut connection']) {
    for (const screen of ['cart', 'wishlist'] as const) {
      test(`@regression a ${screen} that did not load is not called empty (${failure})`, async ({ user, makeBook }) => {
        const book = await makeBook();
        await user.api.add(book.id, 1);
        await user.api.save(book.id);
        await user.page.route(`**/api/${screen}`, (route) =>
          failure === 'server error'
            ? route.fulfill({ status: 500, json: { error: 'Internal server error' } })
            : route.abort('connectionreset'),
        );
        const shown = screen === 'cart' ? new CartPage(user.page) : new WishlistPage(user.page);
        await (shown instanceof CartPage ? shown.openCart() : shown.openWishlist());
        await expect.soft(shown.main, 'says it did not load').toContainText(/(could not|couldn't|did not|failed to) load/i);
        await expect(shown.emptyMessage, 'is not called empty').toHaveCount(0);
      });
    }
  }
});
