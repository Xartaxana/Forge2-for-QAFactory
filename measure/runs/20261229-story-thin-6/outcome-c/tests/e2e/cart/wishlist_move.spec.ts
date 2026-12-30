import { test, expect, signInOnPage } from '../../../core/fixtures/shop.fixture';
import { ShopApi } from '../../../core/clients/shopApi';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';

test.describe('E2E: Move to cart from the wishlist', () => {
  test('@regression Move to cart puts one copy and removes the saved book', async ({ page, newBook, newUser }) => {
    const fresh = await newBook(7, 10);
    const inCart = await newBook(7, 10);
    await signInOnPage(page, await newUser());
    const api = new ShopApi(page.request);
    await api.saveToWishlist(fresh.id);
    await api.saveToWishlist(inCart.id);
    await api.put(inCart.id, 1);
    const wishlist = new WishlistPage(page);
    const nav = new NavigationBar(page);
    await wishlist.open();

    await wishlist.moveToCartButton(fresh.id).click();
    await expect.soft(nav.cartBadge, 'book not in the cart: icon rises by 1 without a reload').toHaveText('2');
    await wishlist.moveToCartButton(inCart.id).click();
    await expect.soft(nav.cartBadge, 'book already in the cart: icon rises by 1 without a reload').toHaveText('3');

    expect.soft(await api.quantityOf(fresh.id), 'book not in the cart: 1 copy').toBe(1);
    expect.soft(await api.quantityOf(inCart.id), 'book already in the cart: 2 copies').toBe(2);
    expect.soft(await api.cart(), 'one line per book').toHaveLength(2);
    await page.reload();
    await expect(page.getByTestId('wishlist-empty'), 'both books left the wishlist').toBeVisible();
  });

  for (const row of ['slow connection', 'double click'] as const) {
    test(`@regression two presses of Move to cart put one copy: ${row}`, async ({ page, newBook, newUser }) => {
      const book = await newBook(7, 10);
      await signInOnPage(page, await newUser());
      const api = new ShopApi(page.request);
      await api.saveToWishlist(book.id);
      const wishlist = new WishlistPage(page);
      await wishlist.open();
      const button = wishlist.moveToCartButton(book.id);
      let answered = 0;
      let sent = 0;
      page.on('request', (r) => { if (r.method() === 'POST' && r.url().endsWith('/api/cart')) sent++; });
      page.on('response', (r) => { if (r.request().method() === 'POST' && r.url().endsWith('/api/cart')) answered++; });

      if (row === 'slow connection') {
        await page.route('**/api/cart', async (route) => {
          if (route.request().method() === 'POST') await new Promise((done) => setTimeout(done, 3000));
          await route.continue();
        });
        await button.click();
        // the second press of a person who sees nothing happen; a disabled button takes no press
        await page.waitForTimeout(500);
        if (await button.isEnabled()) await button.click();
      } else {
        await button.click({ clickCount: 2, delay: 75 });
      }

      await expect(wishlist.row(book.id)).toHaveCount(0);
      await expect.poll(() => answered === sent && sent > 0, { message: 'every add has answered', timeout: 10_000 }).toBe(true);
      expect(await api.quantityOf(book.id), 'exactly 1 copy in the cart').toBe(1);
    });
  }

  test('@regression a failed wishlist removal is not reported as moved', async ({ page, newBook, newUser }) => {
    const book = await newBook(7, 10);
    await signInOnPage(page, await newUser());
    const api = new ShopApi(page.request);
    await api.saveToWishlist(book.id);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await page.route(`**/api/wishlist/${book.id}`, (route) => route.fulfill({ status: 500, json: { error: 'QA forced failure' } }));
    const removal = page.waitForResponse((r) => r.url().endsWith(`/api/wishlist/${book.id}`));

    await wishlist.moveToCartButton(book.id).click();
    await removal;
    const successShown = new NavigationBar(page).notifications.filter({ hasText: /moved to cart/i });
    await page.waitForTimeout(1000);
    const reportedMoved = (await successShown.count()) > 0;
    const notRemoved = /(not|n't|fail|could ?n[o']t)[^.]*(remov|wishlist)|(remov|wishlist)[^.]*(not|fail)|not completely moved/i;
    const toldNotRemoved = (await new NavigationBar(page).notifications.filter({ hasText: notRemoved }).count()) > 0;
    await page.reload();
    await expect(wishlist.row(book.id).or(page.getByTestId('wishlist-empty'))).toBeVisible();
    const stillSaved = (await wishlist.row(book.id).count()) > 0;

    expect.soft(reportedMoved && stillSaved, '"Moved to cart" shown while the book stays saved').toBe(false);
    expect(!stillSaved || toldNotRemoved, 'the book left the wishlist, or the shopper is told it was not removed').toBe(true);
  });
});
