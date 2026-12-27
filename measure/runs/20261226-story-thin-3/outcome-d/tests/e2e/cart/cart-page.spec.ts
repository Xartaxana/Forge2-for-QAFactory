import { test, expect } from '../../../core/fixtures/store.fixture';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { signInThroughPage } from '../../../core/pages/signIn';
import { cfg } from '../../../core/config';

test.describe('Cart / Cart page and header',  => {
  test('@regression cart lines, total, total endpoint and checkout agree to the cent', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const account = await store.newAccount;
    await signInThroughPage(page, account.email, account.password);
    const a = await store.newBook(20, 16.99);
    const b = await store.newBook(20, 0.1);
    const c = await store.newBook(20, 13.49);
    for (const [book, quantity] of [[a, 3], [b, 7], [c, 2]] as const) await expect(await api.add(book.id, quantity)).toBeOK;
    const cart = new CartPage(page);
    await cart.open;
    await expect(cart.lines).toHaveCount(3);
    await expect(page.getByText('3 titles, 12 copies')).toBeVisible;
    await expect(cart.line(a.title)).toContainText('Subtotal: $50.97');
    await expect(cart.line(b.title)).toContainText('Subtotal: $0.70');
    await expect(cart.line(c.title)).toContainText('Subtotal: $26.98');
    await expect(cart.total).toHaveText('$78.65');
    expect(JSON.stringify(await (await api.request.get('/api/cart/total')).json)).toContain('78.65');
    const checkout = new CheckoutPage(page);
    await checkout.open;
    await expect(checkout.summarySubtotal).toHaveText('$78.65');
    await expect(await api.request.delete('/api/cart')).toBeOK;
    await cart.open;
    await expect(cart.emptyMessage).toBeVisible;
  });

  for (const failure of ['answers 500', 'has no connection']) {
    test(`@regression a cart that ${failure} is not shown as an empty cart`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const book = await store.newBook;
      await expect(await api.add(book.id, 1)).toBeOK;
      await page.route('**/api/cart', (route) =>
        failure === 'answers 500'
          ? route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } })
          : route.abort('internetdisconnected'),
      );
      const cart = new CartPage(page);
      await page.goto(`${cfg.BASE_URL}/cart`);
      await expect.soft(new NavigationBar(page).toast(/failed|error/i).or(page.getByTestId('error-page')).first).toBeVisible;
      await expect(cart.emptyMessage).toHaveCount(0);
    });
  }

  test('@regression typing 12 over a quantity of 3 saves 12 and keeps the focus', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await store.newBook(20);
    await expect(await api.add(book.id, 3)).toBeOK;
    const cart = new CartPage(page);
    await cart.open;
    const input = cart.quantityInputs.first;
    await input.click;
    await input.press('Control+a');
    await page.keyboard.press('1');
    await page.waitForTimeout(700); // a person's pace between two keys
    await page.keyboard.press('2');
    await page.waitForTimeout(1500);
    await expect.soft(input).toBeFocused;
    await expect.soft(input).toHaveValue('12');
    expect(await api.quantities).toEqual({ [book.id]: 12 });
  });

  test('@regression a double click with a human pause on Remove removes only that line', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const a = await store.newBook;
    const b = await store.newBook;
    await expect(await api.add(a.id, 1)).toBeOK;
    await expect(await api.add(b.id, 2)).toBeOK;
    const cart = new CartPage(page);
    await cart.open;
    await expect(cart.lines).toHaveCount(2);
    // press on the upper line: the lower one moves under the pointer when the list is rebuilt
    const aIsFirst = (await cart.lines.first.innerText).includes(a.title);
    const [upper, lower] = aIsFirst ? [a, b] : [b, a];
    await cart.removeButton(upper.title).click({ clickCount: 2, delay: 75 });
    await expect(cart.line(upper.title)).toHaveCount(0);
    await page.waitForTimeout(1500); // a second removal, if one was sent, has landed
    const nav = new NavigationBar(page);
    // the removal message is still on screen, so an error for the second press would be too
    await expect(nav.toast('Item removed from cart').first).toBeVisible;
    const errors = await nav.errorToasts.count;
    expect.soft(await api.quantities).toEqual({ [lower.id]: aIsFirst ? 2 : 1 });
    await expect.soft(cart.line(lower.title)).toBeVisible;
    expect(errors, 'no error message').toBe(0);
  });

  test('@regression the header count follows add, change, remove, sign-in, sign-out and order', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const account = await store.newAccount;
    const a = await store.newBook;
    const b = await store.newBook;
    const nav = new NavigationBar(page);
    const countOn = async (paths: string[], count: number) => {
      for (const path of paths) {
        await page.goto(`${cfg.BASE_URL}${path}`);
        await expect(page.getByTestId('main-navigation')).toBeVisible;
        if (count) await expect(nav.cartCountBadge, path).toHaveText(String(count));
        else {
          await page.waitForLoadState('networkidle');
          await expect(nav.cartCountBadge, path).toHaveCount(0);
        }
      }
    };
    await signInThroughPage(page, account.email, account.password);
    await new BookDetailPage(page).open(a.id);
    await new BookDetailPage(page).clickAddToCart;
    await expect(nav.cartCountBadge).toHaveText('1');
    await expect(await api.add(b.id, 2)).toBeOK;
    await countOn(['/', '/cart', '/wishlist', '/profile', `/books/${a.id}`], 3);
    const cart = new CartPage(page);
    await cart.open;
    await cart.line(a.title).locator('input').press('ArrowUp');
    await expect(nav.cartCountBadge).toHaveText('4');
    await cart.line(a.title).getByRole('button', { name: 'Remove' }).click;
    await expect(nav.cartCountBadge).toHaveText('2');
    await nav.clickLogout;
    await expect(nav.loginButton).toBeVisible;
    await countOn(['/', '/cart'], 0);
    await signInThroughPage(page, account.email, account.password);
    await countOn(['/'], 2);
    await expect(await api.order(account.email)).toBeOK;
    await countOn(['/', '/cart', '/profile'], 0);
  });

  test('@regression a guest cart survives reload, navigation, a new tab and a return with the same cookies', async ({ store, shopper, browser }) => {
    const { page, api, context } = shopper;
    const book = await store.newBook;
    await new BookDetailPage(page).open(book.id);
    await new BookDetailPage(page).clickAddToCart;
    const cart = new CartPage(page);
    const check = async (where: CartPage, nav: NavigationBar) => {
      await expect(where.line(book.title)).toBeVisible;
      await expect(nav.cartCountBadge).toHaveText('1');
    };
    await expect(new NavigationBar(page).cartCountBadge).toHaveText('1');
    await cart.open;
    await check(cart, new NavigationBar(page));
    await page.reload;
    await check(cart, new NavigationBar(page));
    await page.goto(cfg.BASE_URL);
    await cart.open;
    await check(cart, new NavigationBar(page));
    const tab = await context.newPage;
    await new CartPage(tab).open;
    await check(new CartPage(tab), new NavigationBar(tab));
    const later = await browser.newContext({ storageState: await context.storageState });
    const laterPage = await later.newPage;
    await new CartPage(laterPage).open;
    await check(new CartPage(laterPage), new NavigationBar(laterPage));
    await later.close;
    expect(await api.quantities).toEqual({ [book.id]: 1 });
  });

  test('@regression carts stay with their owners on one browser', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const first = await store.newAccount;
    const second = await store.newAccount;
    const [a, b, c] = [await store.newBook, await store.newBook, await store.newBook];
    const nav = new NavigationBar(page);
    const signOut = async  => {
      await nav.clickLogout;
      await expect(nav.loginButton).toBeVisible;
    };
    await signInThroughPage(page, first.email, first.password);
    await expect(await api.add(a.id, 1)).toBeOK;
    await signOut;
    expect(await api.quantities, 'guest after sign-out').toEqual({});
    await expect(await api.add(b.id, 1)).toBeOK;
    await signInThroughPage(page, second.email, second.password);
    await expect.poll( => api.quantities, { message: 'second account' }).toEqual({ [b.id]: 1 });
    await signOut;
    expect(await api.quantities, 'guest after second sign-out').toEqual({});
    await expect(await api.add(c.id, 1)).toBeOK;
    await signInThroughPage(page, first.email, first.password);
    await expect.poll(async  => (await api.quantities)[a.id], { message: 'its own book is back' }).toBe(1);
    expect((await api.quantities)[b.id], "the second account's book").toBeUndefined;
    expect.soft((await api.quantities)[c.id], 'the guest item added before this sign-in').toBe(1);
  });
});
