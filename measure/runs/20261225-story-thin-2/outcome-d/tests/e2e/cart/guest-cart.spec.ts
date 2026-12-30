import { test, expect, GUEST, cartLines, cartTotal } from '../../../core/fixtures/shopper.fixture';
import { findBook, StandBook } from '../../../core/fixtures/guestCart.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { NavBar } from '../../../core/pages/NavBar';

/*
 * Cases (group g1, e2e): what the guest's cart does after the add: it lasts (cookie bookstore_session_id), its badge and its page.
 * Start: stand after ../reset-stand.sh; guest browsers with empty carts; seeded books by title. Cleanup: carts are cleared.
 * Sources: ticket XPANBFLFA-44 QA notes (guest carts persist by cookie), docs/AUTH.md (cookie bookstore_session_id),
 * the person's answer r-xxxxxxxx/8 (the badge shows the total number of copies), README/openapi (PUT keeps stock).
 */
test.use({ storageState: GUEST });

const cents = (n: number) => Math.round(n * 100);
const money = (c: number) => `$${(c / 100).toFixed(2)}`;

test.describe('Cart / guest cart, badge and cart page', () => {
  // CHK-37 (REQ-5)
  test('@regression CHK-37 the guest cart survives reload and a new tab, and is gone without the cookie or in another browser', async ({ shopper: page, browser }) => {
    const book = await findBook('1984');
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    await detail.open(book.id);
    await detail.clickAdd();
    await expect.poll(async () => (await cartLines(page)).length).toBe(1);
    const [line] = await cartLines(page);

    await cart.open();
    await page.reload();
    await expect(cart.item(line.id)).toBeVisible();

    const tab = await page.context().newPage();
    await tab.goto('/cart');
    await expect(tab.getByTestId(`cart-item-${line.id}`)).toBeVisible();
    await tab.close();

    const other = await browser.newContext({ storageState: GUEST });
    const otherPage = await other.newPage();
    await otherPage.goto('/cart');
    await expect(otherPage.getByTestId('empty-cart-message')).toBeVisible();
    await other.close();

    await page.context().clearCookies();
    await page.reload();
    await expect(cart.emptyMessage).toBeVisible();
    await expect(new NavBar(page).cartBadge).toHaveCount(0);
  });

  // CHK-44 (REQ-11, the person's answer r-xxxxxxxx/8: total copies)
  test('@regression CHK-44 the badge shows the number of copies after an add of 3 and the same after a reload', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const detail = new BookDetailPage(page);
    const nav = new NavBar(page);
    await detail.open(book.id);
    await expect(nav.cartBadge).toHaveCount(0);
    await detail.setQuantity('3');
    await detail.clickAdd();
    await expect(nav.cartBadge).toHaveText('3');
    await page.reload();
    await expect(nav.cartBadge).toHaveText('3');
  });

  // CHK-46 (REQ-16)
  test('@regression CHK-46 on the cart page each subtotal is price x quantity and the total equals the API total after every change', async ({ shopper: page }) => {
    const a: StandBook = await findBook('1984'); // 13.99: x3 has cents
    const b: StandBook = await findBook('Brave New World'); // 14.50
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    await detail.open(a.id);
    await detail.setQuantity('3');
    await detail.clickAdd();
    await expect.poll(async () => (await cartLines(page)).length).toBe(1);
    await detail.open(b.id);
    await detail.clickAdd();
    await expect.poll(async () => (await cartLines(page)).length).toBe(2);

    const expectPageMatchesApi = async () => {
      const lines = await cartLines(page);
      const prices = new Map([[a.id, a.price], [b.id, b.price]]);
      let sum = 0;
      for (const l of lines) {
        const sub = cents(prices.get(l.bookId)!) * l.quantity;
        sum += sub;
        await expect(cart.subtotal(l.id)).toContainText(money(sub));
      }
      await expect(cart.total).toHaveText(money(sum));
      expect(cents(await cartTotal(page))).toBe(sum);
    };

    await cart.open();
    await expectPageMatchesApi();

    const [first] = await cartLines(page);
    await cart.quantity(first.id).fill('2');
    await expect.poll(async () => (await cartLines(page)).find((l) => l.id === first.id)!.quantity).toBe(2);
    await expect(cart.quantity(first.id)).toHaveValue('2');
    await expectPageMatchesApi();

    await cart.removeButton(first.id).click();
    await expect.poll(async () => (await cartLines(page)).length).toBe(1);
    await expect(cart.item(first.id)).toHaveCount(0);
    await expectPageMatchesApi();

    // The cart page has no clear control; the API call is the only way to clear.
    await page.request.delete('/api/cart');
    await page.reload();
    await expect(cart.emptyMessage).toBeVisible();
    expect(await cartTotal(page)).toBe(0);
  });
  // CHK-48 (REQ-16): a person types 12 key by key into the quantity of a cart line.
  test('@regression CHK-48 typing 12 key by key into a cart line quantity keeps the focus and ends with quantity 12', async ({ shopper: page }) => {
    const book = await findBook('1984'); // stock 15
    const detail = new BookDetailPage(page);
    const cart = new CartPage(page);
    await detail.open(book.id);
    await detail.setQuantity('3'); // start from 3: a first key "1" then really changes the value (and the page reloads the cart)
    await detail.clickAdd();
    await expect.poll(async () => (await cartLines(page)).length).toBe(1);
    const [line] = await cartLines(page);
    await cart.open();
    await cart.quantity(line.id).click();
    await page.keyboard.press('Control+A');
    await page.keyboard.type('12', { delay: 150 });
    await page.waitForTimeout(1500);
    expect((await cartLines(page))[0].quantity).toBe(12);
    await expect(cart.quantity(line.id)).toHaveValue('12');
  });
});
