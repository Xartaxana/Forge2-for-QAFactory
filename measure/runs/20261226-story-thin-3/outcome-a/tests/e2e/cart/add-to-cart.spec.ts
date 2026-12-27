import { test, expect, cartOf, quantities, addViaBrowser, GUEST_ON_WEBKIT } from '../../../core/fixtures/cart.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookPage } from '../../../core/pages/BookPage';
import { CartPage } from '../../../core/pages/CartPage';

for (const who of ['guest', 'signed-in user'] as const) {
  test.describe(`E2E: Add to Cart as ${who}`,  => {
    test.beforeEach(async ({ page, shop, browserName }) => {
      test.skip(who === 'guest' && browserName === 'webkit', GUEST_ON_WEBKIT);
      if (who === 'guest') await page.goto('/');
      else await shop.signedIn(page);
    });

    test(`@smoke @regression @e2e @cart a catalogue card adds one copy (${who})`, async ({ page }) => {
      const catalog = new CatalogPage(page);
      await catalog.open;
      await catalog.addButton(3).click;
      await expect(catalog.toast('Book added to cart')).toBeVisible;
      await expect(catalog.cartBadge).toHaveText('1');
      expect(quantities(await cartOf(page))).toEqual({ 3: 1 });
    });

    test(`@smoke @regression @e2e @cart the book page adds one copy at the current price (${who})`, async ({ page, shop }) => {
      const book = await shop.book({ price: 12.34 });
      const bookPage = new BookPage(page);
      const cart = new CartPage(page);
      await bookPage.open(book.id);
      await bookPage.addButton.click;
      await expect(bookPage.toast('Book added to cart')).toBeVisible;
      await cart.open;
      const [line] = await cartOf(page);
      await expect(cart.quantity(line.id)).toHaveValue('1');
      await expect(cart.root).toContainText('$12.34 each');
      await expect(cart.total).toHaveText('$12.34');
    });
  });
}

test.describe('E2E: Quantity on the book page',  => {
  test('@regression @e2e @cart a chosen quantity reaches the cart with the right subtotal, up to the whole stock', async ({ page, shop }) => {
    await shop.signedIn(page);
    const book = await shop.book({ price: 10.5, stockQuantity: 5 });
    const bookPage = new BookPage(page);
    const cart = new CartPage(page);

    await bookPage.open(book.id);
    await bookPage.typeQuantity('3');
    await bookPage.addButton.click;
    await expect(bookPage.cartBadge).toHaveText('3');
    await cart.open;
    const [line] = await cartOf(page);
    await expect(cart.quantity(line.id)).toHaveValue('3');
    await expect(cart.subtotal(line.id)).toContainText('$31.50');

    await bookPage.open(book.id);
    await bookPage.typeQuantity('2');
    await bookPage.addButton.click;
    await expect(bookPage.cartBadge).toHaveText('5');
    expect(quantities(await cartOf(page))).toEqual({ [book.id]: 5 });
  });

  test('@regression @e2e @cart more than the stock is refused and the cart is unchanged', async ({ page, shop }) => {
    await shop.signedIn(page);
    const book = await shop.book({ stockQuantity: 4 });
    const bookPage = new BookPage(page);
    await bookPage.open(book.id);

    await bookPage.typeQuantity('5');
    await bookPage.addButton.click;
    await expect(bookPage.toast('Only 4 in stock')).toBeAttached;
    expect(await cartOf(page)).toEqual([]);

    await addViaBrowser(page, book.id, 3);
    await bookPage.typeQuantity('2');
    await bookPage.addButton.click;
    await expect(bookPage.toast('3 already in your cart')).toBeAttached;
    expect(quantities(await cartOf(page))).toEqual({ [book.id]: 3 });
  });

  for (const value of ['0', '-1', '1.5', 'abc', '']) {
    for (const entry of ['typed', 'pasted'] as const) {
      // A number field takes no letters from the keyboard or a paste, and an empty value is not pasted.
      if (entry === 'pasted' && (value === 'abc' || value === '')) continue;
      test(`@regression @e2e @cart quantity "${value}" ${entry} on the book page is rejected and nothing is added`, async ({ page, browserName }) => {
        test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
        const bookPage = new BookPage(page);
        await bookPage.open(8);
        await bookPage.quantityInput.click;
        await bookPage.quantityInput.press('ControlOrMeta+a');
        if (value === '') await bookPage.quantityInput.press('Backspace');
        else if (entry === 'typed') await bookPage.quantityInput.pressSequentially(value, { delay: 120 });
        else await bookPage.quantityInput.fill(value);
        await bookPage.addButton.click;
        await expect(bookPage.toasts.first).toBeVisible;
        expect.soft(await bookPage.toasts.allInnerTexts, 'no success is claimed').not.toContainEqual(expect.stringMatching(/added to cart/));
        expect(await cartOf(page)).toEqual([]);
      });
    }
  }

  test('@regression @e2e @cart erasing the 1 and typing 5 adds five copies', async ({ page, browserName }) => {
    test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
    const bookPage = new BookPage(page);
    await bookPage.open(8);
    await bookPage.quantityInput.click;
    await bookPage.quantityInput.press('End');
    await bookPage.quantityInput.press('Backspace');
    await bookPage.quantityInput.pressSequentially('5', { delay: 120 });
    await expect.soft(bookPage.quantityInput, 'the field shows what was typed').toHaveValue('5');
    await bookPage.addButton.click;
    await expect(bookPage.cartBadge).toHaveText('5');
    expect(quantities(await cartOf(page))).toEqual({ 8: 5 });
  });

  test('@regression @e2e @cart the quantity of one book is not carried to the next', async ({ page, browserName }) => {
    test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
    const bookPage = new BookPage(page);
    await bookPage.open(8);
    await bookPage.typeQuantity('3');
    const related = page.locator('[data-testid^="related-book-"]').first;
    const nextId = Number((await related.getAttribute('data-testid'))!.replace('related-book-', ''));
    await related.click;
    await expect(page).toHaveURL(new RegExp(`/books/${nextId}$`));
    await expect(bookPage.quantityInput).toHaveValue('1');
    await bookPage.addButton.click;
    await expect(bookPage.cartBadge).toHaveText('1');
    await bookPage.backLink.click;
    await expect(new CatalogPage(page).heading).toBeVisible;
    await expect(bookPage.cartBadge).toHaveText('1');
    expect(quantities(await cartOf(page))).toEqual({ [nextId]: 1 });
  });
});

test.describe('E2E: A card add keeps the shopper in place',  => {
  const views = [
    '?category=fantasy', '?category=classics&sort=price_asc', '?author=Austen', '?minPrice=10&maxPrice=12',
    '?query=the', '?sort=price_desc',
    '?page=2', '?query=the&sort=price_desc&page=2', '?category=classics&page=2',
  ];
  for (const view of views) {
    test(`@regression @e2e @cart adding from ${view} stays on that view`, async ({ page, browserName }) => {
      test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
      const catalog = new CatalogPage(page);
      await catalog.open(view);
      const heading = await catalog.heading.innerText;
      const button = page.locator('[data-testid^="add-to-cart-button-"]:enabled').first;
      const testId = (await button.getAttribute('data-testid'))!;
      await button.click;
      await expect(catalog.toast('Book added to cart')).toBeVisible;
      await expect(catalog.cartBadge).toHaveText('1');
      // A later router change would follow the toast, so give it time before judging the address
      await page.waitForTimeout(1500);
      expect(new URL(page.url).search).toBe(view);
      await expect(catalog.heading).toHaveText(heading);
      await expect(page.getByTestId(testId)).toBeVisible;
    });
  }
});

test.describe('E2E: Out of stock',  => {
  test('@regression @e2e @cart an out-of-stock book offers no add on its card or page', async ({ page, shop }) => {
    await shop.signedIn(page);
    const book = await shop.book({ stockQuantity: 0 });
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(book.title)}`);
    await expect(catalog.addButton(book.id)).toBeDisabled;
    await expect(catalog.addButton(book.id)).toHaveText('Out of Stock');
    const bookPage = new BookPage(page);
    await bookPage.open(book.id);
    await expect(bookPage.addButton).toBeDisabled;
    await expect(bookPage.addButton).toHaveText('Out of Stock');
    expect(await cartOf(page)).toEqual([]);
  });

  for (const from of ['card', 'book page'] as const) {
    test(`@regression @e2e @cart a book sold out while its ${from} is open is refused in words`, async ({ page, shop }) => {
      await shop.signedIn(page);
      const book = await shop.book({ stockQuantity: 3 });
      const catalog = new CatalogPage(page);
      const bookPage = new BookPage(page);
      if (from === 'card') await catalog.open(`?query=${encodeURIComponent(book.title)}`);
      else await bookPage.open(book.id);
      await shop.update(book.id, { stockQuantity: 0 });
      await (from === 'card' ? catalog.addButton(book.id) : bookPage.addButton).click;
      await expect(catalog.toast('is out of stock')).toBeVisible;
      expect(await cartOf(page)).toEqual([]);
    });
  }
});

test.describe('E2E: Refusals and limits',  => {
  test('@regression @e2e @cart the stock refusal on the book page can be read for at least a second', async ({ page, browserName }) => {
    test.skip(browserName === 'webkit', GUEST_ON_WEBKIT);
    const bookPage = new BookPage(page);
    await bookPage.open(7);
    await bookPage.typeQuantity('5');
    await bookPage.addButton.click;
    const toast = bookPage.toast('Only 4 in stock');
    await expect(toast).toBeVisible;
    await page.waitForTimeout(1000);
    await expect(toast).toBeVisible({ timeout: 100 });
  });

  for (const from of ['card', 'book page'] as const) {
    test(`@regression @e2e @cart a line at 999 takes no more copies from the ${from}`, async ({ page, shop }) => {
      await shop.signedIn(page);
      const book = await shop.book({ stockQuantity: 1500 });
      await addViaBrowser(page, book.id, 999);
      const catalog = new CatalogPage(page);
      const bookPage = new BookPage(page);
      if (from === 'card') await catalog.open(`?query=${encodeURIComponent(book.title)}`);
      else await bookPage.open(book.id);
      await (from === 'card' ? catalog.addButton(book.id) : bookPage.addButton).click;
      await expect(catalog.toasts.first).toBeVisible;
      expect.soft(await catalog.toasts.allInnerTexts).not.toContainEqual(expect.stringMatching(/added to cart/));
      expect(quantities(await cartOf(page))).toEqual({ [book.id]: 999 });
      await expect(catalog.cartBadge).toHaveText('999');
    });
  }
});
