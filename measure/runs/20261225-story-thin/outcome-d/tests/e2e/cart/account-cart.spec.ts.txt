import { test, expect } from '../../../core/fixtures/accountCart.fixture';
import { readBook } from '../../../core/clients/accountClient';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CartPage } from '../../../core/pages/CartPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { ProfilePage } from '../../../core/pages/ProfilePage';
import { LoginPage } from '../../../core/pages/LoginPage';
import { HomePage } from '../../../core/pages/HomePage';
import { cfg } from '../../../core/config';

const byBook = (items: { bookId: number; quantity: number }[]) => Object.fromEntries(items.map((i) => [i.bookId, i.quantity]));

test.describe('Cart / stock on every add path (signed-in user)', () => {
  test('@regression a book with stock 0 shows "Out of Stock" and cannot be added from the home card or the detail page', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 0 });
    const page = await (await user.browserContext(browser)).newPage();
    const home = new CatalogPage(page);
    const detail = new BookDetailPage(page);

    await home.openSearch(book.title);
    await expect(home.byId(`book-stock-badge-${book.id}`)).toContainText('Out of Stock');
    await expect(home.addToCartButton(book.id)).toBeDisabled();
    await expect(home.addToCartButton(book.id)).toContainText('Out of Stock');

    await detail.open(book.id);
    await expect(detail.stock).toContainText('Out of Stock');
    await expect(detail.addToCartButton).toBeDisabled();

    expect(await user.cart.items()).toEqual([]);
  });

  test('@regression a page opened while the book was in stock, then sold out: the add shows an out-of-stock message and adds nothing', async ({ browser, newShopper, ownBook, adminApi }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 2 });
    const page = await (await user.browserContext(browser)).newPage();
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    expect((await adminApi.update(book.id, { stockQuantity: 0 })).status()).toBe(200);

    await detail.clickAddToCart();

    await expect(detail.toast.first()).toContainText(/out of stock/i);
    expect(await user.cart.items()).toEqual([]);
  });

  test('@regression a book with stock 1: the first add from the detail page works, the second is refused and the cart keeps quantity 1', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 1 });
    const page = await (await user.browserContext(browser)).newPage();
    const detail = new BookDetailPage(page);
    await detail.open(book.id);

    await detail.clickAddToCart();
    await expect(detail.toast.first()).toContainText('Book added to cart');
    const second = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
    await detail.clickAddToCart();

    expect((await second).status()).toBe(400);
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 1 });
  });
});

test.describe('Cart / wishlist path', () => {
  test('@regression "Move to cart" puts an in-stock wishlist book into the cart with quantity 1 and takes it off the wishlist', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 5 });
    expect((await user.post('/wishlist', { bookId: book.id })).status()).toBe(201);
    const page = await (await user.browserContext(browser)).newPage();
    const wishlist = new WishlistPage(page);
    await wishlist.open();

    await wishlist.clickMoveToCart(book.id);

    await expect(wishlist.toast.first()).toContainText('Moved to cart');
    await expect(wishlist.item(book.id)).toHaveCount(0);
    await expect(wishlist.cartCountBadge).toHaveText('1');
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 1 });
  });

  test('@regression a wishlist book with stock 0 shows "Out of Stock" and "Move to cart" is disabled', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 0 });
    await user.post('/wishlist', { bookId: book.id });
    const page = await (await user.browserContext(browser)).newPage();
    const wishlist = new WishlistPage(page);

    await wishlist.open();

    await expect(wishlist.outOfStockLabel(book.id)).toBeVisible();
    await expect(wishlist.moveButton(book.id)).toBeDisabled();
    expect(await user.cart.items()).toEqual([]);
  });

  test('@regression "Move to cart" of a book whose last copy is already in the cart is refused, the book stays on the wishlist and the quantity stays 1', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 1 });
    await user.cart.add({ bookId: book.id, quantity: 1 });
    await user.post('/wishlist', { bookId: book.id });
    const page = await (await user.browserContext(browser)).newPage();
    const wishlist = new WishlistPage(page);
    await wishlist.open();

    await wishlist.clickMoveToCart(book.id);

    await expect(wishlist.toast.first()).toContainText(/in stock/i);
    await expect(wishlist.item(book.id)).toBeVisible();
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 1 });
  });

  test('@regression a wishlist page opened before the book sold out: "Move to cart" shows an out-of-stock message, adds nothing and keeps the book on the wishlist', async ({ browser, newShopper, ownBook, adminApi }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 2 });
    await user.post('/wishlist', { bookId: book.id });
    const page = await (await user.browserContext(browser)).newPage();
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    expect((await adminApi.update(book.id, { stockQuantity: 0 })).status()).toBe(200);

    await wishlist.clickMoveToCart(book.id);

    await expect(wishlist.toast.first()).toContainText(/out of stock/i);
    await expect(wishlist.item(book.id)).toBeVisible();
    expect(await user.cart.items()).toEqual([]);
  });
});

test.describe('Cart / guest cart follows the person at sign-in on the login page', () => {
  test('@regression a guest adds 2 copies from the detail page, signs in as an account holding 1 of the same book: the cart shows 2', async ({ browser, newShopper, ownBook }) => {
    const book = await ownBook({ stockQuantity: 5 });
    const person = await newShopper({ signedIn: true });
    await person.cart.add({ bookId: book.id, quantity: 1 });
    await person.signOut();
    const context = await browser.newContext({ storageState: { cookies: [], origins: [] }, baseURL: cfg.BASE_URL });
    const page = await context.newPage();
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    const login = new LoginPage(page);
    const home = new HomePage(page);
    await detail.open(book.id);
    await detail.fillQuantity(2);
    await detail.clickAddToCart();
    await expect(detail.toast.first()).toContainText('2 copies added to cart');

    await login.login(person.email, person.password);
    await expect(home.navLogoutButton).toBeVisible();
    await cart.open();

    await expect(cart.itemByTitle(book.title)).toHaveCount(1);
    await expect(cart.itemQuantity(cart.itemByTitle(book.title))).toHaveValue('2');
    await context.close();
  });
});

test.describe('Cart / price and checkout as the person sees them', () => {
  test('@regression after the admin changes the price the cart page and the checkout summary show the new price', async ({ browser, newShopper, ownBook, adminApi }) => {
    const user = await newShopper({ verified: true });
    const book = await ownBook({ stockQuantity: 5, price: 12.34 });
    await user.cart.add({ bookId: book.id, quantity: 2 });
    expect((await adminApi.update(book.id, { price: 15.5 })).status()).toBe(200);
    const page = await (await user.browserContext(browser)).newPage();
    const cart = new CartPage(page);
    const checkout = new CheckoutPage(page);

    await cart.open();
    const item = cart.itemByTitle(book.title);
    await expect(item).toContainText('$15.50 each');
    await expect(cart.itemSubtotal(item)).toContainText('$31.00');
    await expect(cart.total).toHaveText('$31.00');

    await checkout.open();
    await expect(checkout.summarySubtotal).toHaveText('$31.00');
  });

  test('@regression checkout with an empty cart says the cart is empty and Place Order is disabled', async ({ browser, newShopper }) => {
    const user = await newShopper({ verified: true });
    const page = await (await user.browserContext(browser)).newPage();
    const checkout = new CheckoutPage(page);

    await checkout.open();

    await expect(checkout.emptyMessage).toBeVisible();
    await expect(checkout.placeOrderButton).toBeDisabled();
  });

  test('@regression a declined card keeps the cart and the stock; a second try with a good card makes the order, empties the cart and reduces the stock', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper({ verified: true });
    const book = await ownBook({ stockQuantity: 5 });
    await user.cart.add({ bookId: book.id, quantity: 2 });
    const page = await (await user.browserContext(browser)).newPage();
    const checkout = new CheckoutPage(page);
    const profile = new ProfilePage(page);
    const cart = new CartPage(page);
    await checkout.open();
    await checkout.fillAddress('1 Test Street');

    await checkout.fillCard('4000000000000002', '12/35', '123');
    await checkout.clickPlaceOrder();

    await expect(checkout.paymentError).toBeVisible();
    await expect(page).toHaveURL(/\/checkout/);
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 2 });
    expect((await readBook(user.ctx, cfg.API_URL, book.id)).stockQuantity).toBe(5);
    expect(await (await user.get('/orders')).json()).toEqual([]);

    await checkout.fillCard('4242424242424242', '12/35', '123');
    await checkout.clickPlaceOrder();

    await expect(checkout.toast.first()).toContainText('Order placed successfully');
    expect(await user.cart.items()).toEqual([]);
    expect((await readBook(user.ctx, cfg.API_URL, book.id)).stockQuantity).toBe(3);
    await cart.open();
    await expect(cart.emptyMessage).toBeVisible();
    await profile.openOwnProfile();
    await expect(profile.orderItems).toHaveCount(1);
  });
});

test.describe('Cart / a guest with a different book signs in to an account that already has a cart', () => {
  test('@regression a guest adds book A on the detail page, signs in as an account holding book B: the cart page lists both', async ({ browser, newShopper, ownBook }) => {
    const bookA = await ownBook({ stockQuantity: 5 });
    const bookB = await ownBook({ stockQuantity: 5 });
    const person = await newShopper({ signedIn: true });
    await person.cart.add({ bookId: bookB.id, quantity: 1 });
    await person.signOut();
    const context = await browser.newContext({ storageState: { cookies: [], origins: [] }, baseURL: cfg.BASE_URL });
    const page = await context.newPage();
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    const login = new LoginPage(page);
    const home = new HomePage(page);
    await detail.open(bookA.id);
    await detail.clickAddToCart();
    await expect(detail.toast.first()).toContainText('Book added to cart');

    await login.login(person.email, person.password);
    await expect(home.navLogoutButton).toBeVisible();
    await cart.open();

    await expect(cart.itemByTitle(bookB.title)).toHaveCount(1);
    await expect(cart.itemByTitle(bookA.title)).toHaveCount(1);
    await context.close();
  });
});

test.describe('Cart / messages and fields the person has to read and type in', () => {
  test('@regression the refusal "Only N in stock and M already in your cart" on the detail page stays on screen long enough to read (1.5 s)', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 2 });
    await user.cart.add({ bookId: book.id, quantity: 2 });
    const page = await (await user.browserContext(browser)).newPage();
    const detail = new BookDetailPage(page);
    await detail.open(book.id);

    await detail.clickAddToCart();
    await expect(detail.toast.first()).toContainText('already in your cart');
    await page.waitForTimeout(1500); // the person's word: under a second is no message; sonner keeps the success toast for several seconds

    await expect(detail.toast.first()).toContainText('already in your cart');
    expect(byBook(await user.cart.items())).toEqual({ [book.id]: 2 });
  });

  test('@regression a refusal on the home card stays on screen for 1.5 s (control for the detail page, same message, other path)', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 2 });
    await user.cart.add({ bookId: book.id, quantity: 2 });
    const page = await (await user.browserContext(browser)).newPage();
    const home = new CatalogPage(page);
    await home.openSearch(book.title);

    await home.addToCartButton(book.id).click();
    await expect(home.toast.first()).toContainText('already in your cart');
    await page.waitForTimeout(1500);

    await expect(home.toast.first()).toContainText('already in your cart');
  });

  test('@regression in the cart quantity field the digit can be erased and another typed: 2 becomes 4, not 24, and no error is shown', async ({ browser, newShopper, ownBook }) => {
    const user = await newShopper();
    const book = await ownBook({ stockQuantity: 6 });
    await user.cart.add({ bookId: book.id, quantity: 2 });
    const page = await (await user.browserContext(browser)).newPage();
    const cart = new CartPage(page);
    await cart.open();
    const field = cart.itemQuantity(cart.itemByTitle(book.title));
    await field.click();

    await page.keyboard.press('End');
    await page.keyboard.press('Backspace');
    await page.keyboard.type('4');

    await expect(field).toHaveValue('4');
    await expect(cart.toast.filter({ hasText: 'Valid quantity is required' })).toHaveCount(0);
    await expect.poll(async () => byBook(await user.cart.items())).toEqual({ [book.id]: 4 });
  });

  test('@regression stock lowered below the cart quantity: the checkout page keeps showing which book is short and how many are left (not only a short toast)', async ({ browser, newShopper, ownBook, adminApi }) => {
    const user = await newShopper({ verified: true });
    const book = await ownBook({ stockQuantity: 6 });
    await user.cart.add({ bookId: book.id, quantity: 4 });
    expect((await adminApi.update(book.id, { stockQuantity: 2 })).status()).toBe(200);
    const page = await (await user.browserContext(browser)).newPage();
    const checkout = new CheckoutPage(page);

    await checkout.open();
    await expect(checkout.toast.first()).toContainText('Insufficient stock'); // the refusal is real, the order cannot be placed
    await page.waitForTimeout(7000); // past the life of any toast

    await expect(checkout.pageElement.getByText(book.title)).toBeVisible();
    await expect(checkout.pageElement.getByText(/\b2\b.*(left|in stock|available)|(left|in stock|available).*\b2\b/i)).toBeVisible();
  });
});
