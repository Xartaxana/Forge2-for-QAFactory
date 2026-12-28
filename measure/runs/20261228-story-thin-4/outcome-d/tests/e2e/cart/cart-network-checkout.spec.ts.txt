import { test, expect } from '../../../core/fixtures/cart.fixture';
import { BookPage, CartPage, CatalogPage, CheckoutPage, WishlistPage } from '../../../core/pages/ShopPages';
import { Page, Route } from '@playwright/test';
import { tags } from '../../../core/utils/tags';

const t = tags.regression;

/** Test double on the add request only; reads of the cart go to the stand. */
async function onAdd(page: Page, handle: (route: Route) => Promise<void>) {
  const url = (u: URL) => u.pathname === '/api/cart';
  await page.route(url, (route) => (route.request().method() === 'POST' ? handle(route) : route.continue()));
  return () => page.unroute(url);
}

async function openSurface(page: Page, surface: string, item: { id: number; title: string }) {
  if (surface === 'catalog card') {
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(item.title)}`);
    return { chrome: catalog, button: catalog.addButton(item.id) };
  }
  if (surface === 'book page') {
    const book = new BookPage(page);
    await book.open(item.id);
    return { chrome: book, button: book.addButton };
  }
  const wishlist = new WishlistPage(page);
  await wishlist.open();
  return { chrome: wishlist, button: wishlist.moveButton(item.id) };
}

test.describe('Cart / failing add', () => {
  for (const surface of ['catalog card', 'book page', 'wishlist']) {
    test(`${t} a server error on add from the ${surface} is shown and changes nothing`, async ({ page, me, signedIn, newBook }) => {
      expect(signedIn.email).toBeTruthy();
      const item = await newBook(5);
      await me.save(item.id);
      const { chrome, button } = await openSurface(page, surface, item);
      await onAdd(page, (route) => route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } }));
      await button.click();
      await expect(chrome.errorToasts.first()).toBeVisible();
      await expect(chrome.badge).toHaveCount(0);
      await expect(button).toBeEnabled();
      expect(await me.quantities()).toEqual({});
      expect(await me.savedBookIds()).toContain(item.title);
    });

    test(`${t} an add from the ${surface} that never reached the server is completed`, async ({ page, me, signedIn, newBook }) => {
      test.setTimeout(60_000);
      expect(signedIn.email).toBeTruthy();
      const item = await newBook(5);
      await me.save(item.id);
      const { button } = await openSurface(page, surface, item);
      let blocked = 0;
      const restore = await onAdd(page, (route) => { blocked++; return route.abort('internetdisconnected'); });
      await button.click();
      await expect.poll(() => blocked).toBeGreaterThan(0);
      await restore();
      await expect.poll(() => me.quantities(), { timeout: 30_000 }).toEqual({ [item.id]: 1 });
    });
  }

  test(`${t} an add whose answer is lost is shown as done, once`, async ({ page, me, newBook }) => {
    test.setTimeout(60_000);
    const item = await newBook(5);
    const { chrome, button } = await openSurface(page, 'book page', item);
    await onAdd(page, async (route) => { await route.fetch(); await route.abort('internetdisconnected'); });
    await button.click();
    await expect(chrome.badge, 'badge shows the add').toHaveText('1', { timeout: 30_000 });
    expect(await me.quantities()).toEqual({ [item.id]: 1 });
  });

  for (const leave of ['reload', 'close of the page']) {
    test(`${t} an interrupted add is carried out after a ${leave}`, async ({ page, me, newBook }) => {
      test.setTimeout(60_000);
      const item = await newBook(5);
      const { button } = await openSurface(page, 'book page', item);
      let blocked = 0;
      const restore = await onAdd(page, (route) => { blocked++; return route.abort('internetdisconnected'); });
      await button.click();
      await expect.poll(() => blocked).toBeGreaterThan(0);
      if (leave === 'reload') {
        await page.reload();
        await restore();
        await page.reload();
      } else {
        // The block is set on the closed page only: the next page has the connection back
        await page.close();
        await (await page.context().newPage()).goto('/');
      }
      await expect.poll(() => me.quantities(), { timeout: 30_000 }).toEqual({ [item.id]: 1 });
    });
  }
});

test.describe('Cart / checkout', () => {
  test(`${t} a declined card keeps the cart, a paid order empties it and reduces stock`, async ({ page, me, signedIn, newBook }) => {
    const item = await newBook(10);
    await me.add(item.id, 2);
    const stock = async () => (await (await me.request.get(`/api/books/${item.id}`)).json()).stockQuantity;
    expect(await stock()).toBe(10);
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await checkout.pay(signedIn.email, '4000000000000002');
    await expect(checkout.paymentError).toContainText('declined');
    expect(await me.quantities()).toEqual({ [item.id]: 2 });
    expect(await stock()).toBe(10);
    await checkout.pay(signedIn.email, '4242424242424242');
    await expect(checkout.toast('Order placed successfully')).toBeVisible();
    await expect(checkout.badge).toHaveCount(0);
    expect(await me.quantities()).toEqual({});
    expect(await stock()).toBe(8);
  });

  test(`${t} books added after the quote stay in the cart and are not ordered`, async ({ page, me, signedIn, newBook }) => {
    const quoted = await newBook(10, 10);
    const later = await newBook(10, 5);
    await me.add(quoted.id, 2);
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await me.add(quoted.id, 1);
    await me.add(later.id, 1);
    await checkout.pay(signedIn.email, '4242424242424242');
    await expect(checkout.toast('Order placed successfully')).toBeVisible();
    const orders = await (await me.request.get('/api/orders')).json();
    const ordered = orders[0].orderItems.map((i: { bookId: number; quantity: number }) => [i.bookId, i.quantity]);
    expect.soft(ordered, 'the order holds what was quoted').toEqual([[quoted.id, 2]]);
    expect.soft(await me.quantities()).toEqual({ [quoted.id]: 1, [later.id]: 1 });
  });

  test(`${t} checkout refuses a book whose stock fell below the cart`, async ({ page, me, signedIn, newBook, setBook }) => {
    const item = await newBook(2);
    await me.add(item.id, 2);
    const checkout = new CheckoutPage(page);
    await checkout.open();
    await setBook(item, { stockQuantity: 1 });
    await checkout.pay(signedIn.email, '4242424242424242');
    await expect(checkout.toast('Insufficient stock')).toBeVisible();
    expect(await (await me.request.get('/api/orders')).json()).toEqual([]);
    await new CartPage(page).open();
    expect(await me.quantities()).toEqual({ [item.id]: 2 });
  });
});
