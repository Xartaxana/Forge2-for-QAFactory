import { test, expect } from '../../../core/fixtures/shop.fixture';
import { WishlistPage } from '../../../core/pages/WishlistPage';

test.describe('Cart / Wishlist move to cart', () => {
  test('@regression move puts one copy in the cart and takes the book off the wishlist', async ({ user, makeBook }) => {
    const book = await makeBook(5);
    await user.api.save(book.id);
    const wishlist = new WishlistPage(user.page);
    await wishlist.openWishlist();
    await wishlist.move(book.id);
    await expect(wishlist.toast('Moved to cart')).toBeVisible();
    await expect(wishlist.badge).toHaveText('1');
    expect(await user.api.quantitiesOf(book.id)).toEqual([1]);
    await wishlist.reload();
    await expect(wishlist.emptyMessage).toBeVisible();
    expect(await user.api.wishlistIds()).toEqual([]);
  });

  test('@regression a refused move keeps the book saved and says why', async ({ user, makeBook }) => {
    const book = await makeBook(1);
    await user.api.add(book.id, 1);
    await user.api.save(book.id);
    const wishlist = new WishlistPage(user.page);
    await wishlist.openWishlist();
    await wishlist.move(book.id);
    await expect(wishlist.toast('Only 1 in stock')).toBeVisible();
    expect(await user.api.wishlistIds()).toEqual([book.id]);
    expect(await user.api.quantitiesOf(book.id)).toEqual([1]);
  });

  test('@regression a sold-out saved book is marked and cannot be moved', async ({ user, makeBook }) => {
    const book = await makeBook(0);
    await user.api.save(book.id);
    const wishlist = new WishlistPage(user.page);
    await wishlist.openWishlist();
    await expect(wishlist.outOfStock(book.id)).toHaveText('Out of Stock');
    await expect(wishlist.moveButton(book.id)).toBeDisabled();
    expect(await user.api.cart()).toEqual([]);
  });

  for (const failure of ['answers 500', 'is cut']) {
    test(`@regression a failed removal is not reported as a finished move: the removal ${failure}`, async ({ user, makeBook }) => {
      const book = await makeBook(5);
      await user.api.save(book.id);
      const wishlist = new WishlistPage(user.page);
      await wishlist.openWishlist();
      await user.page.route('**/api/wishlist/*', (route) =>
        failure === 'is cut'
          ? route.abort('connectionreset')
          : route.fulfill({ status: 500, json: { error: 'Internal server error' } }),
      );
      const isRemoval = (r: { method(): string }) => r.method() === 'DELETE';
      const removal =
        failure === 'is cut'
          ? user.page.waitForEvent('requestfailed', isRemoval)
          : user.page.waitForEvent('requestfinished', isRemoval);
      await wishlist.move(book.id);
      await removal;
      if (failure === 'answers 500') await expect.soft(wishlist.toasts.first(), 'the shopper gets an answer').toBeVisible();
      await expect.soft(wishlist.badge).toHaveText('1');
      await expect.soft(wishlist.toast('Moved to cart'), 'no success while the book is still saved').toHaveCount(0);
      expect(await user.api.quantitiesOf(book.id)).toEqual([1]);
      expect(await user.api.wishlistIds()).toEqual([book.id]);
    });
  }

  test('@regression a double press on a slow network moves one copy', async ({ user, makeBook }) => {
    const book = await makeBook(5);
    await user.api.save(book.id);
    await user.page.route('**/api/cart', async (route) => {
      if (route.request().method() === 'POST') await new Promise((resolve) => setTimeout(resolve, 500)); // a slow network
      await route.continue();
    });
    const wishlist = new WishlistPage(user.page);
    await wishlist.openWishlist();
    let open = 0;
    let sent = 0;
    const isAdd = (r: { method(): string; url(): string }) => r.method() === 'POST' && r.url().endsWith('/api/cart');
    user.page.on('request', (r) => { if (isAdd(r)) { open++; sent++; } });
    user.page.on('requestfinished', (r) => { if (isAdd(r)) open--; });
    // Two clicks of the mouse at the same spot, as a person double clicks: a disabled button simply ignores the second.
    const box = (await wishlist.moveButton(book.id).boundingBox())!;
    await user.page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
    await user.page.waitForTimeout(150);
    await user.page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
    await expect.poll(() => sent > 0 && open === 0).toBe(true);
    await expect(wishlist.emptyMessage).toBeVisible();
    expect(await user.api.quantitiesOf(book.id), 'one saved book, one copy').toEqual([1]);
  });

  test('@regression the focus stays in the wishlist after a keyboard move', async ({ user, makeBook }) => {
    const books = [await makeBook(), await makeBook(), await makeBook()];
    for (const book of books) await user.api.save(book.id);
    const wishlist = new WishlistPage(user.page);
    await wishlist.openWishlist();
    const middle = books[1].id;
    await wishlist.moveButton(middle).press('Enter');
    await expect(wishlist.item(middle)).toHaveCount(0);
    // The pressed button goes away with its book: the focus belongs on a control of a neighbouring saved book.
    await expect.poll(() => wishlist.focused()).toMatch(/^wishlist-(move|remove|link|item)-/);
  });
});
