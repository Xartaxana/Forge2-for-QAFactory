import { test, expect } from '../../../core/fixtures/books.fixture';
import { HomePage } from '../../../core/pages/HomePage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CartClient } from '../../../core/clients/cartClient';
import { signIn, signOut } from '../../../core/clients/authClient';
import { StoreClient } from '../../../core/clients/storeClient';

test.use({ storageState: { cookies: [], origins: [] } });

const fail500 = { status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } };

test.describe('E2E: ways into the cart', () => {
  test('@regression a shopper deactivated while signed in is signed out or told on adding', async ({ page, shop }) => {
    const book = await shop.book();
    const account = await shop.account();
    await signIn(page.request, account.email, account.password);
    const home = new HomePage(page);
    await home.openCatalog(book.title);
    await expect(home.navLogoutButton, 'setup: signed in on screen').toBeVisible();
    await shop.setActive(account.email, false);
    await home.clickAddToCart(book.id);
    await expect(
      home.navLoginButton.or(home.noticeAbout('blocked')).or(home.noticeAbout('deactivated')).first(),
      'signed out, or told that the account is blocked',
    ).toBeVisible();
  });

  for (const button of ['catalog card', 'book page', 'wishlist move'] as const) {
    test(`@regression server error on the ${button} is never shown as success`, async ({ page, shop }) => {
      const book = await shop.book(5);
      const account = await shop.account();
      await signIn(page.request, account.email, account.password);
      const home = new HomePage(page);
      const bookPage = new BookDetailPage(page);
      const wishlist = new WishlistPage(page);
      const cart = new CartClient(page.request);
      if (button === 'wishlist move') {
        await new StoreClient(page.request).saveForLater(book.id);
        await wishlist.open();
      } else if (button === 'book page') await bookPage.open(book.id);
      else await home.openCatalog(book.title);
      const target = button === 'wishlist move' ? wishlist.moveButton(book.id)
        : button === 'book page' ? bookPage.addToCartButton : home.addToCartButton(book.id);

      await page.route('**/api/cart', (route) => (route.request().method() === 'POST' ? route.fulfill(fail500) : route.continue()));
      await target.click();
      await expect(home.message('Internal server error'), 'an error is shown').toBeVisible();
      await expect(home.message(button === 'wishlist move' ? 'Moved to cart' : 'Book added to cart')).toHaveCount(0);
      await expect(home.cartCountBadge).toHaveCount(0);
      expect(await cart.content(), 'cart unchanged').toEqual([]);
      if (button === 'wishlist move') await expect(wishlist.item(book.id), 'still saved').toBeVisible();
      await expect(target).toBeEnabled();

      await page.unroute('**/api/cart');
      await target.click();
      await expect(home.cartCountBadge).toHaveText('1');
      expect(await cart.content()).toEqual([{ bookId: book.id, quantity: 1 }]);
    });
  }

  test('@regression wishlist move: adds one, adds to an existing line, refuses when the cart holds all stock or none is left', async ({ page, shop }) => {
    const [fresh, inCart, full, gone] = [await shop.book(5), await shop.book(5), await shop.book(1), await shop.book(3)];
    const account = await shop.account();
    await signIn(page.request, account.email, account.password);
    for (const book of [fresh, inCart, full, gone]) {
      await new StoreClient(page.request).saveForLater(book.id);
    }
    const cart = new CartClient(page.request);
    await cart.put(inCart.id, 2);
    await cart.put(full.id, 1);
    await shop.update(gone.id, { stockQuantity: 0 });
    const home = new HomePage(page);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await expect(wishlist.moveButton(gone.id), 'out of stock cannot be moved').toBeDisabled();

    await wishlist.moveButton(fresh.id).click();
    await expect(home.message('Moved to cart')).toBeVisible();
    await expect(home.cartCountBadge).toHaveText('4');
    await wishlist.moveButton(inCart.id).click();
    await expect(home.cartCountBadge).toHaveText('5');
    await wishlist.moveButton(full.id).click();
    await expect(home.message('Only 1 in stock and 1 already in your cart')).toBeVisible();

    expect(await cart.content()).toEqual([
      { bookId: fresh.id, quantity: 1 },
      { bookId: inCart.id, quantity: 3 },
      { bookId: full.id, quantity: 1 },
    ]);
    await page.reload();
    await expect(wishlist.item(full.id)).toBeVisible();
    await expect(wishlist.item(gone.id)).toBeVisible();
    await expect(wishlist.item(fresh.id)).toHaveCount(0);
    await expect(wishlist.item(inCart.id)).toHaveCount(0);
  });

  for (const place of ['catalog card', 'book page'] as const) {
    test(`@regression out-of-stock book cannot be added from the ${place}`, async ({ page, shop }) => {
      const book = await shop.book(0);
      const home = new HomePage(page);
      const bookPage = new BookDetailPage(page);
      if (place === 'catalog card') await home.openCatalog(book.title);
      else await bookPage.open(book.id);
      const button = place === 'catalog card' ? home.addToCartButton(book.id) : bookPage.addToCartButton;
      await expect(button).toHaveText(/Out of Stock/);
      await expect(button).toBeDisabled();
      await button.click({ force: true });
      expect(await new CartClient(page.request).content()).toEqual([]);
    });
  }

  for (const row of [
    { name: 'search, price filter and sort', url: (t: string) => `/?query=${encodeURIComponent(t)}&minPrice=5&sort=price_desc` },
    { name: 'a chosen category', url: () => '/?category=classics' },
    { name: 'page 2', url: () => '/?page=2' },
  ]) {
    test(`@regression adding from the catalog keeps the view: ${row.name}`, async ({ page, shop }) => {
      const book = await shop.book(5, 10);
      const home = new HomePage(page);
      const url = row.url(book.title);
      await page.goto(url);
      await home.firstAddToCartButton.click();
      await expect(home.message('Book added to cart')).toBeVisible();
      await expect(home.cartCountBadge).toHaveText('1');
      // the view is rewritten after the add, so wait for the network to settle before reading the address
      await page.waitForLoadState('networkidle');
      expect(new URL(page.url()).search, 'the same view after the add').toBe(url.slice(1));
    });
  }

  test('@regression the header counter equals the copies in the cart after every way of adding', async ({ page, shop }) => {
    const [a, b, c] = [await shop.book(5), await shop.book(5), await shop.book(5)];
    const account = await shop.account();
    await signIn(page.request, account.email, account.password);
    await new StoreClient(page.request).saveForLater(c.id);
    const home = new HomePage(page);
    await home.openCatalog(a.title);
    await home.clickAddToCart(a.id);
    await expect(home.cartCountBadge).toHaveText('1');
    const bookPage = new BookDetailPage(page);
    await bookPage.open(b.id);
    await bookPage.clickAddToCart();
    await expect(home.cartCountBadge).toHaveText('2');
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await wishlist.moveButton(c.id).click();
    await expect(home.cartCountBadge).toHaveText('3');
    for (const path of ['/', '/cart', '/orders']) {
      await page.goto(path);
      await expect(home.cartCountBadge, `after loading ${path}`).toHaveText('3');
    }
    await home.clickLogoutButton();
    await expect(home.navLoginButton).toBeVisible();
    await expect(home.cartCountBadge).toHaveCount(0);
    await signOut(page.request);
    await signIn(page.request, account.email, account.password);
    await page.goto('/');
    await expect(home.cartCountBadge).toHaveText('3');
  });
});

test.describe('E2E: wishlist move that half fails', () => {
  test('@regression a move whose wishlist removal fails is not reported as done', async ({ page, shop }) => {
    const book = await shop.book();
    const account = await shop.account();
    await signIn(page.request, account.email, account.password);
    await new StoreClient(page.request).saveForLater(book.id);
    await page.route(`**/api/wishlist/${book.id}`, (route) =>
      route.request().method() === 'DELETE' ? route.fulfill({ status: 500, json: { error: 'Internal server error' } }) : route.continue(),
    );
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    const failed = page.waitForResponse((r) => r.request().method() === 'DELETE' && r.status() === 500);
    await wishlist.moveButton(book.id).click();
    await failed;
    const home = new HomePage(page);
    await expect(home.messageLike(/moved|added|fail|error|could not/i).first()).toBeVisible();
    // counted once, now: a toast that later goes away must not pass
    expect.soft(await home.message('Moved to cart').count(), 'not reported as moved').toBe(0);
    await expect(wishlist.item(book.id), 'the book is still saved, and shown so').toBeVisible();
    expect(await new StoreClient(page.request).wishlist()).toHaveLength(1);
  });
});
