import { test, expect } from '../../../core/fixtures/store.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { signInThroughPage } from '../../../core/pages/signIn';
import { cfg } from '../../../core/config';

/** Any message that tells the shopper about their cart, other than the sign-in greeting. */
const CART_NOTICE = /cart|stock|item|removed|reduced|quantity/i;

test.describe('Cart / Sign-in',  => {
  for (const failure of ['answers 500', 'has no connection']) {
    test(`@regression when the cart merge ${failure} the shopper is told or keeps the items`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const account = await store.newAccount;
      const book = await store.newBook;
      await expect(await api.add(book.id, 2)).toBeOK;
      await page.route('**/api/cart/merge', (route) =>
        failure === 'answers 500'
          ? route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } })
          : route.abort('internetdisconnected'),
      );
      await signInThroughPage(page, account.email, account.password);
      await page.waitForTimeout(1500);
      const told = (await new NavigationBar(page).toast(CART_NOTICE).count) > 0;
      const kept = (await api.quantities)[book.id] === 2;
      expect(told || kept, `told=${told} kept=${kept}`).toBe(true);
    });
  }

  for (const way of ['Proceed to Checkout on the cart page', 'the checkout address']) {
    test(`@regression a guest sent to sign in by ${way} comes back to checkout with the items`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const account = await store.newAccount;
      const book = await store.newBook(5, 15);
      await expect(await api.add(book.id, 2)).toBeOK;
      if (way === 'the checkout address') {
        await page.goto(`${cfg.BASE_URL}/checkout`);
      } else {
        const cart = new CartPage(page);
        await cart.open;
        await cart.checkoutButton.click;
      }
      await expect(page).toHaveURL(/\/login\?callbackUrl/);
      await signInThroughPage(page, account.email, account.password);
      await expect(page).toHaveURL(/\/checkout$/);
      await expect(new CheckoutPage(page).summarySubtotal).toHaveText('$30.00');
    });
  }

  for (const accountCart of ['an empty account cart', 'an account cart holding the sold-out book']) {
    test(`@regression a book sold out before sign-in is dropped and the shopper is told: ${accountCart}`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const account = await store.newAccount;
      const soldOut = await store.newBook(5);
      const other = await store.newBook(5);
      if (accountCart !== 'an empty account cart') {
        await expect(await (await store.signedIn(account)).add(soldOut.id, 1)).toBeOK;
      }
      await new CatalogPage(page).open;
      await expect(await api.add(soldOut.id, 1)).toBeOK;
      await expect(await api.add(other.id, 1)).toBeOK;
      await store.changeBook(soldOut.id, { stockQuantity: 0 });
      await signInThroughPage(page, account.email, account.password);
      await expect.soft(new NavigationBar(page).toast(CART_NOTICE), 'the shopper is told the cart changed').not.toHaveCount(0);
      await page.waitForLoadState('networkidle');
      expect.soft((await api.quantities)[other.id], 'the other book arrives').toBe(1);
      expect((await api.quantities)[soldOut.id], 'the sold-out book is not in the cart').toBeUndefined;
    });
  }

  test('@regression a quantity cut to the stock at sign-in is told to the shopper', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const account = await store.newAccount;
    const book = await store.newBook(5);
    await expect(await api.add(book.id, 3)).toBeOK;
    await store.changeBook(book.id, { stockQuantity: 2 });
    await signInThroughPage(page, account.email, account.password);
    await expect.soft(new NavigationBar(page).toast(CART_NOTICE), 'the shopper is told the cart changed').not.toHaveCount(0);
    await expect.poll(async  => (await api.quantities)[book.id]).toBe(2);
  });
});
