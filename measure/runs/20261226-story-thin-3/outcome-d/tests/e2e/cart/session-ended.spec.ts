import type { Page, BrowserContext } from '@playwright/test';
import { test, expect, Store, Account } from '../../../core/fixtures/store.fixture';
import { StoreClient, Book } from '../../../core/clients/storeClient';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { signInThroughPage } from '../../../core/pages/signIn';
import { cfg } from '../../../core/config';

const ways: Array<[string, (page: Page, book: Book) => Promise<void>, (page: Page, book: Book) => Promise<void>]> = [
  [
    'a catalog card',
    async (page, book) => new CatalogPage(page).open(`?query=${encodeURIComponent(book.title)}`),
    async (page, book) => new CatalogPage(page).clickAddToCart(book.id),
  ],
  [
    'the book page with quantity 3',
    async (page, book) => {
      await new BookDetailPage(page).open(book.id);
      await new BookDetailPage(page).fillQuantity(3);
    },
    async (page) => new BookDetailPage(page).clickAddToCart,
  ],
  [
    'Move to cart on the wishlist',
    async (page) => new WishlistPage(page).open,
    async (page, book) => new WishlistPage(page).clickMoveToCart(book.id),
  ],
];

const endings: Array<[string, (store: Store, account: Account, context: BrowserContext) => Promise<void>]> = [
  [
    'signing out in another tab',
    async (_store, _account, context) => {
      const other = await context.newPage;
      await other.goto(cfg.BASE_URL);
      const nav = new NavigationBar(other);
      await nav.clickLogout;
      await expect(nav.loginButton).toBeVisible;
      await other.close;
    },
  ],
  ['the account being deactivated', async (store, account) => store.deactivate(account)],
];

test.describe('Cart / Add after the session ended',  => {
  for (const [ending, end] of endings) {
    for (const [way, openPage, press] of ways) {
      test(`@regression after ${ending}, an add from ${way} is not reported as done`, async ({ store, shopper }) => {
        const { page, api, context } = shopper;
        const account = await store.newAccount;
        const book = await store.newBook(10);
        await signInThroughPage(page, account.email, account.password);
        await api.addToWishlist(book.id);
        await openPage(page, book);
        await end(store, account, context);
        const nav = new NavigationBar(page);
        await press(page, book);
        // counted while a message would still be on screen: a retrying "count 0" would wait the success out
        await page.waitForTimeout(1500);
        expect.soft(await nav.toast(/added to cart|moved to cart/i).count, 'no success').toBe(0);
        const signedOut = (await nav.logoutButton.count) === 0;
        const told = (await nav.toast(/session|sign(ed)? ?(in|out)|log(ged)? ?(in|out)|deactivated/i).count) > 0;
        expect.soft(signedOut || told, 'the page shows that the session ended').toBe(true);
        const browserCart: Record<number, number> = await api.quantities.catch( => ({}));
        expect.soft(browserCart[book.id], 'no book in a guest cart').toBeUndefined;
        // the account itself, read by a new session (a deactivated one is re-activated first)
        const admin: StoreClient = await store.admin;
        await expect(await admin.request.patch(`/api/admin/users/${account.id}`, { data: { active: true } })).toBeOK;
        const again = await store.signedIn(account);
        expect.soft(await again.quantities, 'account cart unchanged').toEqual({});
        expect(await again.wishlistIds, 'still on the wishlist').toContain(book.id);
      });
    }
  }
});
