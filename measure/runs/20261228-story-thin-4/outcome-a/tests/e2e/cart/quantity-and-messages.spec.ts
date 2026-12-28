import { test, expect } from '../../../core/fixtures/books.fixture';
import { HomePage } from '../../../core/pages/HomePage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartClient } from '../../../core/clients/cartClient';

test.use({ storageState: { cookies: [], origins: [] } });

test.describe('E2E: book page quantity', () => {
  // expected: copies the cart may hold afterwards
  for (const row of [
    { value: '0', expected: 0 },
    { value: '-1', expected: 0 },
    { value: '1.5', expected: 0 },
    { value: 'abc', expected: 0 },
    { value: '12', expected: 12 },
    { value: '0', expected: 0, cleared: true },
    { value: '5', expected: 5, cleared: true },
    { value: '12', expected: 12, cleared: true },
  ]) {
    const how = row.cleared ? ' after deleting the content' : '';
    test(`@regression typed quantity "${row.value}"${how} adds ${row.expected} copies`, async ({ page, shop }) => {
      // Notes a validation bubble the browser really shows; a silent checkValidity() does not count
      await page.addInitScript(() => {
        let quiet = false;
        const check = HTMLInputElement.prototype.checkValidity;
        HTMLInputElement.prototype.checkValidity = function () {
          quiet = true;
          try { return check.call(this); } finally { quiet = false; }
        };
        addEventListener('invalid', () => { if (!quiet) document.documentElement.dataset.bubble = 'shown'; }, true);
      });
      const book = await shop.book(15);
      const bookPage = new BookDetailPage(page);
      await bookPage.open(book.id);
      if (row.cleared) await bookPage.clearAndTypeQuantity(row.value);
      else await bookPage.typeQuantity(row.value);
      if (row.expected) {
        await expect.soft(bookPage.quantityInput, 'the field shows what was typed').toHaveValue(row.value);
        await expect.soft(bookPage.quantityInput, 'focus is kept').toBeFocused();
      }
      const answered = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST', { timeout: 3000 }).catch(() => null);
      await bookPage.clickAddToCart();
      await answered;
      const copies = (await new CartClient(page.request).content()).reduce((sum, l) => sum + l.quantity, 0);
      expect(copies, `copies added for typed "${row.value}"`).toBe(row.expected);
      if (row.expected === 0) {
        const message = new HomePage(page).messageLike(/quantity must|at least|whole number|valid quantity|invalid/i);
        await expect
          .poll(async () => (await message.count()) > 0 || (await page.locator('html[data-bubble="shown"]').count()) > 0, {
            message: 'the rejection is told where the shopper sees it',
            timeout: 3000,
          })
          .toBeTruthy();
      }
    });
  }

  for (const row of [{ name: 'empty', value: '' }, { name: 'above stock', value: '16' }]) {
    test(`@regression ${row.name} quantity is refused or visibly corrected`, async ({ page, shop }) => {
      const book = await shop.book(15);
      const bookPage = new BookDetailPage(page);
      await bookPage.open(book.id);
      await bookPage.quantityInput.press('Control+A');
      await bookPage.quantityInput.press('Backspace');
      await bookPage.quantityInput.pressSequentially(row.value);
      const shown = Number(await bookPage.quantityInput.inputValue());
      await bookPage.clickAddToCart();
      await page.waitForLoadState('networkidle');
      const copies = (await new CartClient(page.request).content()).reduce((sum, l) => sum + l.quantity, 0);
      expect([0, shown], 'nothing, or the number seen in the field').toContain(copies);
    });
  }
});

test.describe('E2E: refusal messages', () => {
  test('@regression book page over-stock refusal names the count and stays readable', async ({ page, shop }) => {
    const book = await shop.book(3);
    const cart = new CartClient(page.request);
    await cart.put(book.id, 2);
    const bookPage = new BookDetailPage(page);
    await bookPage.open(book.id);
    await bookPage.typeQuantity('2');
    await bookPage.clickAddToCart();
    const message = new HomePage(page).message('Only 3 in stock and 2 already in your cart');
    await expect(message).toBeVisible();
    // the requirement is about time on screen: look again after a reading pause
    await page.waitForTimeout(2000);
    await expect(message, 'still readable after 2 s').toBeVisible();
    expect(await cart.content()).toEqual([{ bookId: book.id, quantity: 2 }]);
  });

  test('@regression catalog card says why the second add of the last copy is refused', async ({ page, shop }) => {
    const book = await shop.book(1);
    const home = new HomePage(page);
    await home.openCatalog(book.title);
    await home.clickAddToCart(book.id);
    await expect(home.message('Book added to cart')).toBeVisible();
    await home.clickAddToCart(book.id);
    const message = home.message('Only 1 in stock and 1 already in your cart');
    await expect(message).toBeVisible();
    await page.waitForTimeout(2000);
    await expect(message, 'still readable after 2 s').toBeVisible();
    expect(await new CartClient(page.request).content()).toEqual([{ bookId: book.id, quantity: 1 }]);
  });

  test('@regression a page opened before the last copy went says out of stock', async ({ page, shop }) => {
    const book = await shop.book(1);
    const bookPage = new BookDetailPage(page);
    await bookPage.open(book.id);
    await expect(bookPage.addToCartButton).toBeEnabled();
    await shop.update(book.id, { stockQuantity: 0 });
    await bookPage.clickAddToCart();
    await expect(new HomePage(page).message(`"${book.title}" is out of stock`)).toBeVisible();
    expect(await new CartClient(page.request).content()).toEqual([]);
  });
});

test.describe('E2E: stale catalog', () => {
  test('@regression a catalog card opened before the last copy went says out of stock', async ({ page, shop }) => {
    const book = await shop.book(1);
    const home = new HomePage(page);
    await home.openCatalog(book.title);
    await expect(home.addToCartButton(book.id)).toBeEnabled();
    await shop.update(book.id, { stockQuantity: 0 });
    await home.clickAddToCart(book.id);
    await expect(home.message(`"${book.title}" is out of stock`)).toBeVisible();
    expect(await new CartClient(page.request).content()).toEqual([]);
  });
});
