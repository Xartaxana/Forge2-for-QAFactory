import { test, expect, Shopper } from '../../../core/fixtures/shop.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookPage } from '../../../core/pages/BookPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { ShopPage, PLAIN_FAILURE, TECHNICAL_TEXT } from '../../../core/pages/ShopPage';
import { Book } from '../../../core/clients/shopClient';

// Each way in: open the screen where the add button is, then press it.
const places: Record<string, (shopper: Shopper, book: Book) => Promise<() => Promise<void>>> = {
  card: async ({ page }, book) => {
    const catalog = new CatalogPage(page);
    await catalog.openSearch(book.title);
    return () => catalog.add(book.id);
  },
  'book page': async ({ page }, book) => {
    const detail = new BookPage(page);
    await detail.openBook(book.id);
    return () => detail.add();
  },
  wishlist: async ({ page, api }, book) => {
    await api.save(book.id);
    const wishlist = new WishlistPage(page);
    await wishlist.openWishlist();
    return () => wishlist.move(book.id);
  },
};

test.describe('Cart / Refused and failed adds', () => {
  for (const [place, prepare] of Object.entries(places)) {
    test(`@regression a stock refusal stays readable: ${place}`, async ({ user, makeBook }) => {
      const book = await makeBook(1);
      await user.api.add(book.id, 1);
      const press = await prepare(user, book);
      await press();
      const message = new ShopPage(user.page).toast('Only 1 in stock');
      await expect(message).toBeVisible();
      const shownAt = Date.now();
      await message.waitFor({ state: 'hidden', timeout: 10_000 }).catch(() => undefined);
      expect(Date.now() - shownAt, 'milliseconds the reason stayed on screen').toBeGreaterThanOrEqual(3000);
    });

    test(`@regression a server error is shown as a failure: ${place}`, async ({ user, makeBook }) => {
      const book = await makeBook(5);
      const press = await prepare(user, book);
      await user.page.route('**/api/cart', (route) =>
        route.request().method() === 'POST'
          ? route.fulfill({ status: 500, json: { error: 'Internal server error' } })
          : route.continue(),
      );
      await press();
      const shop = new ShopPage(user.page);
      await expect(shop.toasts.first()).toBeVisible();
      await expect(shop.toast(/added to cart|Moved to cart/)).toHaveCount(0);
      await expect(shop.badge).toHaveCount(0);
      expect(await user.api.cart()).toEqual([]);
      if (place === 'wishlist') expect(await user.api.wishlistIds(), 'the book stays saved').toEqual([book.id]);
    });

    test(`@regression a server error is told in plain words: ${place}`, async ({ user, makeBook }) => {
      const book = await makeBook(5);
      const press = await prepare(user, book);
      await user.page.route('**/api/cart', (route) =>
        route.request().method() === 'POST'
          ? route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } })
          : route.continue(),
      );
      await press();
      const message = new ShopPage(user.page).toasts.first();
      await expect(message).toBeVisible();
      const said = await message.innerText(); // read once: the message closes by itself
      expect(said, 'plain words that the add did not succeed').toMatch(PLAIN_FAILURE);
      expect(said, 'no technical text').not.toMatch(TECHNICAL_TEXT);
    });
  }

  // A book changed under the open screen: deleted (every way in) or sold out (the card).
  const changes = [
    ...Object.keys(places).map((place) => ({ place, change: 'deleted', reason: 'Book not found' })),
    { place: 'card', change: 'zeroed', reason: 'is out of stock' },
  ];
  for (const { place, change, reason } of changes) {
    test(`@regression a book ${change} under an open screen is refused with a message: ${place}`, async ({ user, admin, makeBook }) => {
      const book = await makeBook(5);
      const press = await places[place](user, book);
      if (change === 'deleted') await admin.deleteBook(book.id);
      else await admin.updateBook(book.id, { stockQuantity: 0 });
      await press();
      await expect(new ShopPage(user.page).toast(reason)).toBeVisible();
      expect(await user.api.cart()).toEqual([]);
    });
  }

  test('@regression an add on a full line of 999 is refused with a message', async ({ user, makeBook }) => {
    const book = await makeBook(2000);
    await user.api.add(book.id, 999);
    const press = await places.card(user, book);
    await press();
    const shop = new ShopPage(user.page);
    await expect(shop.toasts.first()).toBeVisible();
    await expect.soft(shop.toast(/added to cart/), 'refused, not reported as added').toHaveCount(0);
    expect(await user.api.quantitiesOf(book.id)).toEqual([999]);
  });

  // A double click and five fast clicks, one at each place.
  for (const { clicks, place } of [{ clicks: 5, place: 'card' }, { clicks: 2, place: 'book page' }]) {
    test(`@regression ${clicks} quick clicks add as many copies as confirmed: ${place}`, async ({ guest, makeBook }) => {
      const book = await makeBook(100);
      await guest.page.route('**/api/cart', async (route) => {
        if (route.request().method() === 'POST') await new Promise((r) => setTimeout(r, 500)); // a slow network
        await route.continue();
      });
      const press = await places[place](guest, book);
      const shop = new ShopPage(guest.page);
      const messages = await shop.recordToasts();
      let sent = 0;
      let answered = 0;
      guest.page.on('request', (r) => { if (r.method() === 'POST' && r.url().endsWith('/api/cart')) sent++; });
      guest.page.on('requestfinished', (r) => { if (r.method() === 'POST' && r.url().endsWith('/api/cart')) answered++; });
      for (let i = 0; i < clicks; i++) await press();
      await expect.poll(() => sent > 0 && sent === answered).toBe(true);
      await expect.poll(async () => (await messages()).filter((m) => m.includes('added to cart')).length, { message: 'confirmations shown' }).toBe(answered);
      expect(await guest.api.quantitiesOf(book.id)).toEqual([answered]);
    });
  }
});
