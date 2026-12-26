import { test, expect } from '@playwright/test';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { Toast } from '../../../core/pages/Toast';
import { CartApi, MadeBook, USER_PASSWORD_FOR_NEW_ACCOUNTS } from '../../../core/clients/cartApi';
import {
  EMPTY_STATE, openCatalogFor, copiesOnCartPage, badgeCopies, signInThroughThePage, signOutThroughThePage, breakCartWrites,
} from '../../../core/utils/cartUi';

// Add to cart by a signed-in account (regular user, admin), the wishlist "Move to cart" way in,
// the badge against the cart page, and failed writes. Each test works on an account and books made for it.

test.describe('E2E: add to cart signed in', () => {
  test.use({ storageState: EMPTY_STATE });

  let admin: CartApi;
  const made: number[] = [];

  async function makeBook(tag: string, stock: number, price = 7.25): Promise<MadeBook> {
    const book = await admin.createBook(tag, stock, price);
    made.push(book.id);
    return book;
  }

  test.beforeAll(async ({ playwright }) => {
    admin = await CartApi.newShopper(playwright);
    await admin.signInAsAdmin();
  });

  test.afterAll(async () => {
    for (const id of made) await admin.deleteBook(id);
    await admin.dispose();
  });

  test('@e2e @cart regular user: card add, then a second click, gives one line of 2 copies; the badge follows the account cart', async ({ page, playwright }) => {
    const book = await makeBook('user-card', 10);
    const { email } = await CartApi.registerAccount(playwright, 'user-card');
    await signInThroughThePage(page, email, USER_PASSWORD_FOR_NEW_ACCOUNTS);
    const catalog = await openCatalogFor(page, book.title);

    await catalog.clickAdd(book.id);
    await expect(catalog.cartBadge).toHaveText('1');
    await catalog.clickAdd(book.id);
    await expect(catalog.cartBadge).toHaveText('2');

    await catalog.openCart();
    const cart = new CartPage(page);
    await expect(cart.lines).toHaveCount(1);
    expect(await cart.quantities()).toEqual([2]);
    const held = (await (await page.request.get('/api/cart')).json()) as Array<{ quantity: number; userId: number | null }>;
    expect(held.map((l) => l.quantity)).toEqual([2]);
    expect(held[0].userId, 'the line belongs to the account').not.toBeNull();
  });

  test('@e2e @cart admin adds from a card and from the book page: line, badge and checkout quote work as for a regular user', async ({ page }) => {
    const book = await makeBook('admin-cart', 10, 10.0);
    await signInThroughThePage(page, process.env.EMAIL_USER!, process.env.EMAIL_PASS!);
    await page.request.delete('/api/cart');
    await page.reload();
    const catalog = await openCatalogFor(page, book.title);

    await catalog.clickAdd(book.id);
    await expect(catalog.cartBadge).toHaveText('1');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.fillQuantity('2');
    await detail.clickAdd();
    await expect(detail.cartBadge).toHaveText('3');

    await page.getByTestId('nav-cart-button').click();
    const cart = new CartPage(page);
    await expect(cart.lines).toHaveCount(1);
    expect(await cart.quantities()).toEqual([3]);
    await expect(cart.total).toContainText('30.00');
    const quote = await page.request.post('/api/checkout/quote', { data: { shippingMethod: 'STANDARD' } });
    expect(quote.status()).toBe(200);
    expect((await quote.json()).subtotal).toBeCloseTo(30, 2);
    await page.request.delete('/api/cart');
  });

  test('@e2e @cart the badge equals the cart page after card add, book page add, wishlist move, removal, sign-out and sign-in with a guest cart', async ({ page, playwright }) => {
    const b1 = await makeBook('badge-1', 10);
    const b2 = await makeBook('badge-2', 10);
    const b3 = await makeBook('badge-3', 10);
    const { api, email } = await CartApi.registerAccount(playwright, 'badge');
    await api.wishlistAdd(b3.id);
    await signInThroughThePage(page, email, USER_PASSWORD_FOR_NEW_ACCOUNTS);

    // 1 card add
    const catalog = await openCatalogFor(page, b1.title);
    await catalog.clickAdd(b1.id);
    await expect(catalog.cartBadge).toHaveText('1');
    expect(await copiesOnCartPage(page)).toBe(1);
    expect(await badgeCopies(page)).toBe(1);

    // 2 book page add, quantity 2
    const detail = new BookDetailPage(page);
    await detail.open(b2.id);
    await detail.fillQuantity('2');
    await detail.clickAdd();
    await expect(detail.cartBadge).toHaveText('3');
    expect(await copiesOnCartPage(page)).toBe(3);
    expect(await badgeCopies(page)).toBe(3);

    // 3 wishlist move
    await page.getByTestId('nav-wishlist-button').click();
    const wishlist = new WishlistPage(page);
    await expect(wishlist.pageElement).toBeVisible();
    await wishlist.clickMove(b3.id);
    await expect(new Toast(page).toastWithText('Moved to cart')).toBeVisible();
    expect(await copiesOnCartPage(page)).toBe(4);
    expect(await badgeCopies(page)).toBe(4);

    // 4 removal of the line with 2 copies
    const lineOfB2 = (await api.lines()).find((l) => l.bookId === b2.id)!;
    await new CartPage(page).removeButton(lineOfB2.id).click();
    await expect(page.getByTestId(`cart-item-${lineOfB2.id}`)).toHaveCount(0);
    expect(await copiesOnCartPage(page)).toBe(2);
    expect(await badgeCopies(page)).toBe(2);

    // 5 sign-out: no badge, empty cart page
    await signOutThroughThePage(page);
    expect(await badgeCopies(page)).toBe(0);
    expect(await copiesOnCartPage(page)).toBe(0);

    // 6 a guest cart merged at sign-in
    const guestCatalog = await openCatalogFor(page, b2.title);
    await guestCatalog.clickAdd(b2.id);
    await expect(guestCatalog.cartBadge).toHaveText('1');
    await signInThroughThePage(page, email, USER_PASSWORD_FOR_NEW_ACCOUNTS);
    await expect.poll(() => badgeCopies(page)).toBeGreaterThan(0);
    const onPage = await copiesOnCartPage(page);
    expect(await badgeCopies(page)).toBe(onPage);
  });

  test('@e2e @cart wishlist Move to cart: a fitting move fills the cart, a move beyond stock is refused, an out-of-stock entry cannot be moved', async ({ page, playwright }) => {
    const free = await makeBook('wish-free', 5);
    const inCart = await makeBook('wish-incart', 5);
    const full = await makeBook('wish-full', 2);
    const out = await makeBook('wish-out', 3);
    const { api, email } = await CartApi.registerAccount(playwright, 'wish');
    expect((await api.add(inCart.id, 1)).status()).toBe(201);
    expect((await api.add(full.id, 2)).status()).toBe(201);
    for (const b of [free, inCart, full, out]) await api.wishlistAdd(b.id);
    await admin.setBook(out.id, { stockQuantity: 0 });
    await signInThroughThePage(page, email, USER_PASSWORD_FOR_NEW_ACCOUNTS);
    await page.getByTestId('nav-wishlist-button').click();
    const wishlist = new WishlistPage(page);
    await expect(wishlist.pageElement).toBeVisible();
    const toast = new Toast(page);

    await wishlist.clickMove(free.id);
    await expect(toast.toastWithText('Moved to cart')).toBeVisible();
    expect(await api.quantityOf(free.id)).toBe(1);

    await wishlist.clickMove(inCart.id);
    await expect.poll(() => api.quantityOf(inCart.id)).toBe(2);

    await wishlist.clickMove(full.id);
    await expect(toast.errorToast).toContainText(/in stock/i);
    expect(await api.quantityOf(full.id), 'refused move leaves the cart unchanged').toBe(2);
    await expect(wishlist.item(full.id), 'refused move keeps the wishlist entry').toBeVisible();

    await expect(wishlist.moveButton(out.id)).toBeDisabled();
    expect(await api.quantityOf(out.id)).toBe(0);
  });

  // Failed writes on the signed-in surfaces: the wishlist move and the cart-page quantity change.
  for (const failure of ['500', 'abort'] as const) {
    test(`@e2e @cart wishlist Move to cart when the server ${failure === '500' ? 'answers 500' : 'cannot be reached'}: an error is shown, never success, cart unchanged`, async ({ page, playwright }) => {
      const book = await makeBook(`fail-wish-${failure}`, 5);
      const { api, email } = await CartApi.registerAccount(playwright, 'failwish');
      await api.wishlistAdd(book.id);
      await signInThroughThePage(page, email, USER_PASSWORD_FOR_NEW_ACCOUNTS);
      await page.getByTestId('nav-wishlist-button').click();
      const wishlist = new WishlistPage(page);
      await expect(wishlist.pageElement).toBeVisible();
      await breakCartWrites(page, failure);
      const toast = new Toast(page);

      await wishlist.clickMove(book.id);

      await expect.soft(toast.errorToast, 'an error is shown').toBeVisible();
      await expect(toast.successToast).toHaveCount(0);
      expect(await api.quantityOf(book.id)).toBe(0);
      await expect(wishlist.item(book.id), 'the entry stays').toBeVisible();
    });

    test(`@e2e @cart cart page quantity change when the server ${failure === '500' ? 'answers 500' : 'cannot be reached'}: an error is shown, cart unchanged`, async ({ page, playwright }) => {
      const book = await makeBook(`fail-qty-${failure}`, 5);
      const { api, email } = await CartApi.registerAccount(playwright, 'failqty');
      expect((await api.add(book.id, 1)).status()).toBe(201);
      await signInThroughThePage(page, email, USER_PASSWORD_FOR_NEW_ACCOUNTS);
      await page.getByTestId('nav-cart-button').click();
      const cart = new CartPage(page);
      await expect(cart.pageElement).toBeVisible();
      const line = (await api.lines())[0];
      await breakCartWrites(page, failure, ['PUT']);
      const toast = new Toast(page);

      await cart.quantityInput(line.id).fill('2');

      await expect.soft(toast.errorToast).toBeVisible();
      await expect(toast.successToast).toHaveCount(0);
      expect(await api.quantityOf(book.id)).toBe(1);
      expect(await badgeCopies(page)).toBe(1);
    });
  }
});
