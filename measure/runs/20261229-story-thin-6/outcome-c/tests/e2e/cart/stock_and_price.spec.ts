import { test, expect, signInOnPage, verifiedUser } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';
import { CartPage } from '../../../core/pages/CartPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';

test.describe('E2E: stock limits on the add controls', () => {
  test('@regression an out-of-stock book cannot be added from card, page or wishlist', async ({ page, newBook, newUser }) => {
    const book = await newBook(5, 0);
    await signInOnPage(page, await newUser());
    await new ShopApi(page.request).saveToWishlist(book.id);

    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    await expect.soft(catalog.addButton(book.id)).toBeDisabled();
    await expect.soft(catalog.addButton(book.id)).toHaveText(/out of stock/i);
    const bookPage = new BookDetailPage(page);
    await bookPage.open(book.id);
    await expect.soft(bookPage.addToCartButton).toBeDisabled();
    await expect.soft(bookPage.addToCartButton).toHaveText(/out of stock/i);
    await expect.soft(bookPage.quantityInput).toBeDisabled();
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await expect.soft(wishlist.moveToCartButton(book.id)).toBeDisabled();
    await expect(wishlist.row(book.id)).toContainText(/out of stock/i);
  });

  for (const place of ['catalog card', 'book page', 'book page, qty 3 on an empty cart', 'wishlist'] as const) {
    test(`@regression an over-stock add shows a readable reason: ${place}`, async ({ page, newBook, newUser }) => {
      const book = await newBook(5, 2);
      await signInOnPage(page, await newUser());
      const api = new ShopApi(page.request);
      const held = place === 'book page, qty 3 on an empty cart' ? 0 : 2;
      if (held) await api.put(book.id, held);
      await api.saveToWishlist(book.id);
      const nav = new NavigationBar(page);
      const wishlist = new WishlistPage(page);

      if (place === 'catalog card') {
        const catalog = new CatalogPage(page);
        await catalog.open(`?query=${encodeURIComponent(book.title)}`);
        await catalog.addButton(book.id).click();
      } else if (place !== 'wishlist') {
        const bookPage = new BookDetailPage(page);
        await bookPage.open(book.id);
        if (held === 0) await bookPage.setQuantity(3);
        await bookPage.clickAddToCart();
      } else {
        await wishlist.open();
        await wishlist.moveToCartButton(book.id).click();
      }

      const reason = nav.notifications.filter({ hasText: /2 in stock/i });
      await expect(reason, 'a message naming the stock limit appears').toBeVisible();
      await page.waitForTimeout(2000);
      await expect.soft(reason, 'the message is still readable 2 seconds later').toBeVisible();
      expect.soft(await nav.notifications.filter({ hasText: /added|moved/i }).count(), 'no success message').toBe(0);
      expect.soft(await api.quantityOf(book.id), 'the cart is unchanged').toBe(held);
      if (held) await expect.soft(nav.cartBadge).toHaveText(String(held));
      else await expect.soft(nav.cartBadge).toHaveCount(0);
      if (place === 'wishlist') {
        await page.reload();
        await expect(wishlist.row(book.id), 'the refused book stays saved').toBeVisible();
      }
    });
  }
});

test.describe('E2E: price and stock changed while the book is in the cart', () => {
  // these tests share the one verified account: run with --workers=1
  test('@regression the cart page warns when stock falls below the quantity', async ({ page, admin, newBook }) => {
    const oneLeft = await newBook(5, 10);
    const noneLeft = await newBook(5, 10);
    const api = new ShopApi(page.request);
    await api.put(oneLeft.id, 3);
    await api.put(noneLeft.id, 3);
    await admin.updateBook(oneLeft.id, { stockQuantity: 1 });
    await admin.updateBook(noneLeft.id, { stockQuantity: 0 });
    const cartPage = new CartPage(page);
    await cartPage.open();

    await expect(cartPage.lines).toHaveCount(2);
    await expect.soft(cartPage.root, 'stock 1: the cart page warns the shopper').toContainText(/only 1/i);
    await expect.soft(cartPage.root, 'stock 0: the cart page warns the shopper').toContainText(/out of stock/i);
  });

  for (const way of ['arrows', 'typing'] as const) {
    test(`@regression a short-stock line can be lowered and ordered: ${way}`, async ({ page, admin, newBook }) => {
      const book = await newBook(5, 10);
      await signInOnPage(page, verifiedUser());
      const api = new ShopApi(page.request);
      await api.clearCart();
      await api.put(book.id, 3);
      await admin.updateBook(book.id, { stockQuantity: 1 });
      const cartPage = new CartPage(page);
      await cartPage.open();
      const input = cartPage.quantity(book.title);

      if (way === 'arrows') {
        await input.press('ArrowDown');
      } else {
        await input.selectText();
        await input.pressSequentially('1');
      }

      await expect.poll(() => api.quantityOf(book.id), { message: 'the line is lowered to 1' }).toBe(1);
      const checkout = new CheckoutPage(page);
      await checkout.open();
      await checkout.pay('4242424242424242');
      await expect.poll(async () => (await api.ordersWith(book.id)).length, { message: 'the order is placed' }).toBe(1);
    });
  }

  test('@regression a changed catalog price shows in the cart and at checkout', async ({ page, admin, newBook }) => {
    const book = await newBook(12.99, 10);
    const other = await newBook(2, 10);
    await signInOnPage(page, verifiedUser());
    const api = new ShopApi(page.request);
    await api.clearCart();
    await api.put(book.id, 3);
    await api.put(other.id, 1);
    await admin.updateBook(book.id, { price: 15.55 });
    const cartPage = new CartPage(page);
    await cartPage.open();

    await expect(cartPage.line(book.title)).toContainText('$15.55 each');
    await expect(cartPage.subtotal(book.title)).toContainText('$46.65');
    await expect(cartPage.total).toHaveText('$48.65');
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await expect(checkout.subtotal).toHaveText('$48.65');
    await api.clearCart();
  });

  for (const change of ['price changed', 'book added in another tab'] as const) {
    test(`@regression a sum not shown at checkout is not charged: ${change}`, async ({ page, admin, newBook }) => {
      const book = await newBook(10, 10);
      const second = await newBook(3, 10);
      await signInOnPage(page, verifiedUser());
      const api = new ShopApi(page.request);
      await api.clearCart();
      await api.put(book.id, 1);
      const checkout = new CheckoutPage(page);
      await checkout.open();
      await expect(checkout.total).toContainText('$');
      await expect(checkout.subtotal).toHaveText('$10.00');
      const shown = Number((await checkout.total.innerText()).replace(/[^\d.]/g, ''));
      if (change === 'price changed') {
        await admin.updateBook(book.id, { price: 30 });
      } else {
        const tab = await page.context().newPage();
        const catalog = new CatalogPage(tab);
        await catalog.open(`?query=${encodeURIComponent(second.title)}`);
        await catalog.addButton(second.id).click();
        await expect.poll(() => api.quantityOf(second.id), { message: 'setup: added in the second tab' }).toBe(1);
        await tab.close();
      }

      const answer = page.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/api/orders'));
      await checkout.pay('4242424242424242');
      await answer;

      // a refused order (the shopper is shown the new sum first) is allowed; a charge must be of the shown sum
      const charged = (await api.ordersWith(book.id)).map((o) => o.totalAmount);
      expect(charged.filter((sum) => sum !== shown), `charged sums other than the shown ${shown}`).toEqual([]);
      await api.clearCart();
    });
  }
});
