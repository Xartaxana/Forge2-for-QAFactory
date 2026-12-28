import { test, expect } from '../../../core/fixtures/cart.fixture';
import { LoginPage } from '../../../core/pages/LoginPage';
import { HomePage } from '../../../core/pages/HomePage';
import { RegisterPage } from '../../../core/pages/RegisterPage';
import { BookPage, CartPage, CatalogPage, ShopChrome, WishlistPage } from '../../../core/pages/ShopPages';
import { tags } from '../../../core/utils/tags';

const t = tags.regression;

test.describe('Cart / sign-in', () => {
  for (const route of ['proceed to checkout', 'save for later', 'registration']) {
    test(`${t} the guest cart follows sign-in via ${route}`, async ({ page, me, newAccount, newBook }) => {
      const first = await newBook(5);
      const second = await newBook(5);
      await me.add(first.id, 1);
      await me.add(second.id, 2);
      const login = new LoginPage(page);
      let account = { email: `qa-cart-reg-${first.id}-${Date.now()}@example.com`, password: 'Qa-pass-12345' };
      if (route === 'registration') {
        await page.goto('/register');
        await new RegisterPage(page).register(account.email, account.password);
        await expect(login.emailInput).toBeVisible();
      } else {
        account = await newAccount();
        if (route === 'proceed to checkout') {
          const cart = new CartPage(page);
          await cart.open();
          await cart.checkoutButton.click();
        } else {
          const book = new BookPage(page);
          await book.open(first.id);
          await book.saveForLater.click();
        }
        await expect(login.emailInput).toBeVisible();
      }
      await login.fillEmail(account.email);
      await login.fillPassword(account.password);
      await login.clickSubmitButton();
      await expect(new ShopChrome(page).badge).toHaveText('3');
      expect(await me.quantities()).toEqual({ [first.id]: 1, [second.id]: 2 });
      if (route === 'proceed to checkout') await expect(page).toHaveURL(/\/checkout/);
    });
  }

  test(`${t} a guest who registers on the way to checkout comes back to checkout`, async ({ page, me, newBook }) => {
    const item = await newBook(5);
    await me.add(item.id, 1);
    const account = { email: `qa-cart-reg-${item.id}-${Date.now()}@example.com`, password: 'Qa-pass-12345' };
    const login = new LoginPage(page);
    const cart = new CartPage(page);
    await cart.open();
    await cart.checkoutButton.click();
    await login.switchToRegisterButton.click();
    await new RegisterPage(page).register(account.email, account.password);
    await expect(login.emailInput).toBeVisible();
    await login.fillEmail(account.email);
    await login.fillPassword(account.password);
    await login.clickSubmitButton();
    await expect(new ShopChrome(page).badge).toHaveText('1');
    await expect(page, 'the shopper is back at checkout').toHaveURL(/\/checkout$/);
  });

  for (const surface of ['book page', 'catalog card', 'wishlist']) {
    test(`${t} an add after sign-out in another tab asks to sign in: ${surface}`, async ({ page, me, signedIn, newBook }) => {
      const item = await newBook(5);
      let button;
      if (surface === 'book page') {
        const book = new BookPage(page);
        await book.open(item.id);
        button = book.addButton;
      } else if (surface === 'catalog card') {
        const catalog = new CatalogPage(page);
        await catalog.open(`?query=${encodeURIComponent(item.title)}`);
        button = catalog.addButton(item.id);
      } else {
        await me.save(item.id);
        const wishlist = new WishlistPage(page);
        await wishlist.open();
        button = wishlist.moveButton(item.id);
      }
      await expect(button, `${signedIn.email} can press the button`).toBeEnabled();
      const otherTab = await page.context().newPage();
      await otherTab.goto('/');
      const other = new HomePage(otherTab);
      await other.clickLogoutButton();
      await expect(other.navLoginButton).toBeVisible();
      await page.bringToFront();
      await button.click();
      const asked = new LoginPage(page).emailInput.or(new ShopChrome(page).toast(/sign in|log in|session/i));
      await expect(asked.first(), 'the shopper is asked to sign in').toBeVisible();
    });
  }

  test(`${t} an add after the session expired asks to sign in`, async ({ page, signedIn, newBook }) => {
    const item = await newBook(5);
    const book = new BookPage(page);
    await book.open(item.id);
    await expect(new HomePage(page).navLogoutButton, `signed in as ${signedIn.email}`).toBeVisible();
    // The browser no longer sends a session, as after its expiry
    await page.context().clearCookies({ name: /session-token/ });
    await book.addButton.click();
    const asked = new LoginPage(page).emailInput.or(book.toast(/sign in|log in|session/i));
    await expect(asked.first(), 'the shopper is asked to sign in').toBeVisible();
  });

  test(`${t} an add on a deactivated account signs the shopper out or says it is blocked`, async ({ page, me, signedIn, newBook, deactivate }) => {
    const item = await newBook(5);
    const book = new BookPage(page);
    await book.open(item.id);
    await expect(new HomePage(page).navLogoutButton, `signed in as ${signedIn.email}`).toBeVisible();
    await deactivate(me);
    await book.addButton.click();
    const told = new HomePage(page).navLoginButton
      .or(new LoginPage(page).emailInput)
      .or(book.toast(/blocked|deactivated|disabled/i));
    await expect(told.first(), 'the app no longer goes on as signed in').toBeVisible();
  });

  test(`${t} a cart stays with its account across sign-out`, async ({ page, me, newAccount, newBook }) => {
    const item = await newBook(5);
    const owner = await newAccount();
    const other = await newAccount();
    await me.add(item.id, 2);
    const login = new LoginPage(page);
    const home = new HomePage(page);
    const chrome = new ShopChrome(page);
    await page.goto('/');
    await login.login(owner.email, owner.password);
    await expect(chrome.badge).toHaveText('2');
    await home.clickLogoutButton();
    await expect(home.navLoginButton).toBeVisible();
    await expect(chrome.badge).toHaveCount(0);
    await login.login(other.email, other.password);
    await expect(home.navLogoutButton).toBeVisible();
    expect(await me.quantities()).toEqual({});
    await home.clickLogoutButton();
    await login.login(owner.email, owner.password);
    await expect(chrome.badge).toHaveText('2');
    await me.merge();
    await me.merge();
    expect(await me.quantities()).toEqual({ [item.id]: 2 });
  });

  for (const failure of ['answers 500', 'is unreachable']) {
    test(`${t} a failed move of the guest cart is told to the shopper: the merge ${failure}`, async ({ page, me, newAccount, newBook }) => {
      const account = await newAccount();
      const item = await newBook(5);
      await me.add(item.id, 2);
      // Test double on the merge request only
      await page.route(
        (url) => url.pathname === '/api/cart/merge',
        (route) =>
          failure === 'answers 500'
            ? route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } })
            : route.abort('internetdisconnected'),
      );
      await page.goto('/login');
      const login = new LoginPage(page);
      await login.fillEmail(account.email);
      await login.fillPassword(account.password);
      await login.clickSubmitButton();
      await expect(new ShopChrome(page).errorToasts.first(), 'the shopper is told the books were not moved').toBeVisible();
    });
  }

  test(`${t} sign-in tells the shopper what was lowered and what was left out`, async ({ page, me, newAccount, newBook, setBook }) => {
    const account = await newAccount();
    const lowered = await newBook(10);
    const sold = await newBook(5);
    await me.add(lowered.id, 4);
    await me.add(sold.id, 2);
    await setBook(lowered, { stockQuantity: 2 });
    await setBook(sold, { stockQuantity: 0 });
    await page.goto('/login');
    const login = new LoginPage(page);
    await login.fillEmail(account.email);
    await login.fillPassword(account.password);
    await login.clickSubmitButton();
    const chrome = new ShopChrome(page);
    await expect(chrome.badge).toHaveText('2');
    await expect.soft(page.getByText(new RegExp(`${lowered.title}.*\\b2\\b`)), 'the lowered book and new quantity are named').toBeVisible();
    await expect.soft(page.getByText(new RegExp(`${sold.title}.*out of stock`, 'i')), 'the book left out is named').toBeVisible();
    expect(await me.quantities()).toEqual({ [lowered.id]: 2 });
  });
});
