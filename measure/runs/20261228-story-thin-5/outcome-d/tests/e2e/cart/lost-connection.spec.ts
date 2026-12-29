import { test, expect, Shopper } from '../../../core/fixtures/shop.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookPage } from '../../../core/pages/BookPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { Book } from '../../../core/clients/shopClient';

// Each way in: open the screen, choose the quantity, return the press and the quantity it asks for.
const places: Record<string, { quantity: number; prepare: (s: Shopper, b: Book) => Promise<() => Promise<void>> }> = {
  card: {
    quantity: 1,
    prepare: async ({ page }, book) => {
      const catalog = new CatalogPage(page);
      await catalog.openSearch(book.title);
      return () => catalog.add(book.id);
    },
  },
  'book page': {
    quantity: 2,
    prepare: async ({ page }, book) => {
      const detail = new BookPage(page);
      await detail.openBook(book.id);
      await detail.typeQuantity('2');
      return () => detail.add();
    },
  },
  wishlist: {
    quantity: 1,
    prepare: async ({ page, api }, book) => {
      await api.save(book.id);
      const wishlist = new WishlistPage(page);
      await wishlist.openWishlist();
      return () => wishlist.move(book.id);
    },
  },
};

test.describe('Cart / Connection lost during an add', () => {
  test.setTimeout(90_000);

  for (const [place, { quantity, prepare }] of Object.entries(places)) {
    for (const after of ['stays', 'reload', 'new tab'] as const) {
      const name = {
        stays: 'completed when the connection returns',
        reload: 'completed after a reload',
        'new tab': 'completed after the tab is closed and a new one opened',
      }[after];
      test(`@regression an interrupted add is ${name}: ${place}`, async ({ user, makeBook }) => {
        const book = await makeBook(5);
        const press = await prepare(user, book);
        await user.context.setOffline(true);
        await press();
        if (after === 'new tab') await user.page.close();
        await user.context.setOffline(false);
        if (after === 'reload') await user.page.reload();
        if (after === 'new tab') await (await user.context.newPage()).goto('/');
        await expect
          .poll(() => user.api.quantitiesOf(book.id), { timeout: 30_000, message: 'cart without a second click' })
          .toEqual([quantity]);
        if (place === 'wishlist') await expect.poll(() => user.api.wishlistIds()).toEqual([]);
      });
    }
  }

  for (const [place, { quantity, prepare }] of Object.entries(places)) {
    test(`@regression a lost answer does not double the copies: ${place}`, async ({ user, makeBook }) => {
      const book = await makeBook(5);
      const press = await prepare(user, book);
      let received = 0;
      await user.page.route('**/api/cart', async (route) => {
        if (route.request().method() !== 'POST' || received) return route.continue();
        received = (await route.fetch()).status();
        await route.abort('connectionreset');
      });
      await press();
      await expect.poll(() => received, { message: 'control: the server took the request' }).toBe(201);
      // A retry may come at any time within the 30 s the check allows: the cart is watched for all of it.
      const until = Date.now() + 30_000;
      while (Date.now() < until) {
        expect(await user.api.quantitiesOf(book.id), 'the chosen copies, once').toEqual([quantity]);
        await new Promise((resolve) => setTimeout(resolve, 1000));
      }
    });
  }
});
