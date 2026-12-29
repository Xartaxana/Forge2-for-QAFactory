import { randomUUID } from 'crypto';
import { test, expect, env, Shopper } from '../../../core/fixtures/shop.fixture';
import { LoginPage } from '../../../core/pages/LoginPage';
import { RegisterPage } from '../../../core/pages/RegisterPage';
import { ShopPage } from '../../../core/pages/ShopPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookPage } from '../../../core/pages/BookPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';

async function signInByForm({ page }: Shopper, email = env('USER_EMAIL'), password = env('USER_PASSWORD'), fromNavigation = true) {
  const login = new LoginPage(page);
  if (fromNavigation) {
    await new ShopPage(page).open('/');
    await login.login(email, password);
  } else {
    await login.fillEmail(email);
    await login.fillPassword(password);
    await login.clickSubmitButton();
  }
  await new ShopPage(page).navLogout.waitFor();
}

test.describe('Cart / Sign-in and sign-out', () => {
  test('@regression guest books follow a sign-in from the navigation', async ({ newShopper, user, makeBook }) => {
    const book = await makeBook();
    const guest = await newShopper();
    await guest.api.add(book.id, 2);
    await signInByForm(guest);
    await expect(new ShopPage(guest.page).badge).toHaveText('2');
    expect(await user.api.quantitiesOf(book.id)).toEqual([2]);
  });

  test('@regression guest books follow a sign-in asked for by checkout', async ({ newShopper, user, makeBook }) => {
    const book = await makeBook();
    const guest = await newShopper();
    await guest.api.add(book.id, 2);
    const shop = new ShopPage(guest.page);
    await shop.open('/checkout');
    await shop.expectUrl('/login');
    await signInByForm(guest, env('USER_EMAIL'), env('USER_PASSWORD'), false);
    await shop.expectUrl('/checkout$');
    await expect(shop.badge).toHaveText('2');
    expect(await user.api.quantitiesOf(book.id)).toEqual([2]);
  });

  test('@regression a guest who registers on the way from checkout comes back to checkout', async ({ guest, makeBook }) => {
    const book = await makeBook();
    await guest.api.add(book.id, 2);
    const shop = new ShopPage(guest.page);
    await shop.open('/checkout');
    await shop.expectUrl('/login');
    await guest.page.getByTestId('switch-to-register-button').click();
    const email = `e2e-${randomUUID().slice(0, 12)}@example.com`;
    const password = `E2e-${randomUUID().slice(0, 12)}1`;
    await new RegisterPage(guest.page).fillAndSubmit('E2E New', email, password);
    await signInByForm(guest, email, password, false);
    await expect.soft(guest.page, 'back on checkout').toHaveURL(/\/checkout$/);
    expect(await guest.api.quantitiesOf(book.id)).toEqual([2]);
    await guest.api.clearCart();
  });

  test('@regression a new account keeps the guest books and may add while unverified', async ({ guest, makeBook }) => {
    const book = await makeBook();
    await guest.api.add(book.id, 2);
    const email = `e2e-${randomUUID().slice(0, 12)}@example.com`;
    const password = `E2e-${randomUUID().slice(0, 12)}1`;
    await new RegisterPage(guest.page).register('E2E New', email, password);
    await signInByForm(guest, email, password, false);
    expect(await guest.api.quantitiesOf(book.id)).toEqual([2]);
    expect((await guest.api.add(book.id, 1)).status).toBe(201);
    await guest.api.clearCart();
  });

  for (const { label, stock } of [{ label: 'a lowered quantity', stock: 2 }, { label: 'a sold-out book', stock: 0 }]) {
    test(`@regression sign-in tells the shopper about ${label}`, async ({ newShopper, user, admin, makeBook }) => {
      const book = await makeBook(10);
      const guest = await newShopper();
      await guest.api.add(book.id, 3);
      await admin.updateBook(book.id, { stockQuantity: stock });
      await signInByForm(guest);
      expect(await user.api.quantitiesOf(book.id)).toEqual(stock ? [stock] : []);
      const shop = new ShopPage(guest.page);
      const atSignIn = (await shop.toasts.allInnerTexts()).join(' ');
      await shop.open('/cart');
      await guest.page.waitForLoadState('networkidle');
      const said = `${atSignIn} ${await shop.main.innerText()}`;
      expect(said, 'the shopper is told the cart was changed').toMatch(/changed|reduced|lowered|updated|adjusted|removed|no longer|out of stock|only \d+ (in stock|left|available)/i);
    });
  }

  test('@regression a failed merge is told to the shopper', async ({ newShopper, user, makeBook }) => {
    const book = await makeBook();
    const guest = await newShopper();
    await guest.api.add(book.id, 2);
    await guest.page.route('**/api/cart/merge', (route) => route.fulfill({ status: 500, json: { error: 'Internal server error' } }));
    await signInByForm(guest);
    expect(await user.api.cart(), 'control: nothing was moved').toEqual([]);
    // The message has to say the books were not moved: a success text that mentions the cart is not enough.
    await expect(
      new ShopPage(guest.page).toast(/(could not|couldn't|cannot|failed to|unable to)[^.]*\b(move|add|merge|transfer|sync)|\b(not|n't)( been)? (moved|added|merged|transferred)|(merge|transfer)[^.]*failed/i),
      'told that the books were not moved',
    ).toBeVisible();
  });

  test('@regression the account cart is hidden at sign-out and back at the next sign-in', async ({ user, newShopper, makeBook }) => {
    const book = await makeBook();
    await user.api.add(book.id, 2);
    const shop = new ShopPage(user.page);
    await shop.open('/cart');
    await shop.reload();
    await expect(shop.badge, 'kept after reload').toHaveText('2');
    await shop.logout();
    await expect(shop.badge).toHaveCount(0);
    expect(await user.api.cart()).toEqual([]);
    const elsewhere = await newShopper();
    await signInByForm(elsewhere);
    await expect(new ShopPage(elsewhere.page).badge).toHaveText('2');
    await elsewhere.api.clearCart();
  });

  for (const place of ['card', 'book page', 'wishlist']) {
    test(`@regression an add after sign-out in another tab asks to sign in: ${place}`, async ({ user, makeBook }) => {
      const book = await makeBook();
      let press: () => Promise<void>;
      if (place === 'card') {
        const catalog = new CatalogPage(user.page);
        await catalog.openSearch(book.title);
        press = () => catalog.add(book.id);
      } else if (place === 'book page') {
        const detail = new BookPage(user.page);
        await detail.openBook(book.id);
        press = () => detail.add();
      } else {
        await user.api.save(book.id);
        const wishlist = new WishlistPage(user.page);
        await wishlist.openWishlist();
        press = () => wishlist.move(book.id);
      }
      const otherTab = new ShopPage(await user.context.newPage());
      await otherTab.open('/');
      await otherTab.logout();
      const answered = user.page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST', { timeout: 5000 }).catch(() => null);
      await press();
      await answered;
      const shop = new ShopPage(user.page);
      await expect.soft(shop.toast(/sign in|log in/i).or(user.page.getByTestId('login-page')), 'asked to sign in').toBeVisible();
      await expect.soft(shop.toast(/added to cart|Moved to cart/), 'no success').toHaveCount(0);
      expect.soft(await user.api.cart(), 'no book in a guest cart').toEqual([]);
      await user.api.signIn(env('USER_EMAIL'), env('USER_PASSWORD'));
      if (place === 'wishlist') expect(await user.api.wishlistIds(), 'the wishlist keeps its book').toEqual([book.id]);
    });
  }
});
