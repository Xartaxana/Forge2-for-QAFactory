import { test, expect } from '@playwright/test';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { Toast } from '../../../core/pages/Toast';
import { CartApi, MadeBook } from '../../../core/clients/cartApi';
import { EMPTY_STATE, openCatalogFor, copiesOnCartPage, badgeCopies, breakAddRequests } from '../../../core/utils/cartUi';

// Add to cart as a guest: the catalogue card and the book page.
// Sources: ticket XPANBFLFA-44 criteria 1-3, README (stock check), openapi (quantity is added),
// person's answers 2 (invalid quantity refused with a message), 5 (the shopper keeps the place in the catalogue).

test.describe('E2E: add to cart as a guest', () => {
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

  test('@e2e @cart a click on a catalogue card puts one copy in the cart: toast, badge, cart page with the price', async ({ page }) => {
    const book = await makeBook('card', 10, 7.25);
    const catalog = await openCatalogFor(page, book.title);
    const toast = new Toast(page);

    await catalog.clickAdd(book.id);

    await expect(toast.toastWithText('Book added to cart')).toBeVisible();
    await expect(catalog.cartBadge).toHaveText('1');
    await catalog.openCart();
    const cart = new CartPage(page);
    await expect(cart.pageElement).toBeVisible();
    await expect(cart.lines).toHaveCount(1);
    expect(await cart.quantities()).toEqual([1]);
    await expect(cart.total).toContainText('7.25');
  });

  test('@e2e @cart the same book from the card, the book page (quantity 2) and the card again stays one line of 4 copies', async ({ page }) => {
    const book = await makeBook('same-book', 10);
    const catalog = await openCatalogFor(page, book.title);
    await catalog.clickAdd(book.id);
    await expect(catalog.cartBadge).toHaveText('1');

    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.fillQuantity('2');
    await detail.clickAdd();
    await expect(detail.cartBadge).toHaveText('3');

    const again = await openCatalogFor(page, book.title);
    await again.clickAdd(book.id);
    await expect(again.cartBadge).toHaveText('4');

    await again.openCart();
    const cart = new CartPage(page);
    await expect(cart.lines).toHaveCount(1);
    expect(await cart.quantities()).toEqual([4]);
  });

  test('@e2e @cart book page quantity 3: the cart holds 3 copies, the subtotal and the total are price x 3', async ({ page }) => {
    const book = await makeBook('qty3', 5, 7.25);
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.fillQuantity('3');
    await detail.clickAdd();
    await expect(new Toast(page).toastWithText('3 copies added to cart')).toBeVisible();

    await page.getByTestId('nav-cart-button').click();
    const cart = new CartPage(page);
    await expect(cart.lines).toHaveCount(1);
    expect(await cart.quantities()).toEqual([3]);
    await expect(cart.total).toContainText('21.75');
    await expect(page.locator('[data-testid^="cart-item-subtotal-"]')).toContainText('21.75');
  });

  // Person's answer 2: 0, -1, 1.5 and "abc" on the book page are rejected with a clear message and
  // nothing is added. One value per attempt; the control is the same add with quantity 1.
  const badQuantities: Array<{ label: string; type: (d: BookDetailPage) => Promise<void> }> = [
    { label: '0', type: (d) => d.fillQuantity('0') },
    { label: '-1', type: (d) => d.fillQuantity('-1') },
    { label: '1.5', type: (d) => d.fillQuantity('1.5') },
    { label: 'abc', type: (d) => d.typeQuantity('abc') },
    { label: 'empty', type: (d) => d.fillQuantity('') },
  ];

  for (const bad of badQuantities) {
    test(`@e2e @cart book page quantity ${bad.label}: a message says it is not acceptable and nothing is added`, async ({ page }) => {
      const book = await makeBook('badqty', 10);
      const detail = new BookDetailPage(page);
      await detail.open(book.id);
      const toast = new Toast(page);

      // control: quantity 1 is accepted
      await detail.clickAdd();
      await expect(toast.toastWithText('Book added to cart')).toBeVisible();
      const before = await page.request.get('/api/cart');
      const heldBefore = ((await before.json()) as Array<{ quantity: number }>).reduce((s, l) => s + l.quantity, 0);
      expect(heldBefore).toBe(1);
      await expect(toast.anyToast).toHaveCount(0, { timeout: 8000 });

      await bad.type(detail);
      await detail.clickAdd();

      await expect.soft(toast.errorToast, 'an error message about the quantity is shown').toBeVisible();
      await expect.soft(toast.errorToast).toContainText(/quantity/i);
      await expect.soft(toast.successToast, 'no success message').toHaveCount(0);
      const after = await page.request.get('/api/cart');
      const heldAfter = ((await after.json()) as Array<{ quantity: number }>).reduce((s, l) => s + l.quantity, 0);
      expect(heldAfter, 'nothing is added').toBe(heldBefore);
    });
  }

  test('@e2e @cart stale book page: stock goes to 0 after the page loaded, Add to Cart shows an error and adds nothing', async ({ page }) => {
    const book = await makeBook('stale', 2);
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await expect(detail.addButton).toBeEnabled();
    await admin.setBook(book.id, { stockQuantity: 0 });
    const toast = new Toast(page);

    await detail.clickAdd();

    await expect(toast.errorToast).toContainText(/out of stock/i);
    await expect(toast.successToast).toHaveCount(0);
    expect(await badgeCopies(page)).toBe(0);
    const held = (await (await page.request.get('/api/cart')).json()) as unknown[];
    expect(held).toEqual([]);
  });

  // Person's answer 5: adding from a card must not change the shopper's place in the catalogue.
  // One list state per attempt; control = the same add from the unchanged All Books page 1.
  test('@e2e @cart add from a card on All Books page 1 keeps the list (control)', async ({ page }) => {
    const catalog = new CatalogPage(page);
    await catalog.open();
    const idsBefore = await catalog.visibleBookIds();
    const inStock = await firstEnabledAdd(catalog);
    await catalog.clickAdd(inStock);
    await expect(catalog.cartBadge).toHaveText('1');
    expect(new URL(page.url()).search).toBe('');
    expect(await catalog.visibleBookIds()).toEqual(idsBefore);
  });

  test('@e2e @cart add from a card in category Poetry keeps the category and the list', async ({ page }) => {
    const catalog = new CatalogPage(page);
    await catalog.open();
    await catalog.clickCategory('poetry');
    await expect(catalog.categoryChip('poetry')).toHaveAttribute('aria-pressed', 'true');
    const idsBefore = await catalog.visibleBookIds();
    const inStock = await firstEnabledAdd(catalog);

    await catalog.clickAdd(inStock);

    await expect(catalog.cartBadge).toHaveText('1');
    await expect.soft(catalog.categoryChip('poetry')).toHaveAttribute('aria-pressed', 'true');
    expect.soft(new URL(page.url()).searchParams.get('category')).toBe('poetry');
    expect.soft(await catalog.visibleBookIds()).toEqual(idsBefore);
  });

  test('@e2e @cart add from a card on page 2 keeps page 2 and the list', async ({ page }) => {
    const catalog = new CatalogPage(page);
    await catalog.open('?page=2');
    await expect(catalog.booksGrid).toBeVisible();
    const idsBefore = await catalog.visibleBookIds();
    expect(idsBefore.length).toBeGreaterThan(0);
    const inStock = await firstEnabledAdd(catalog);

    await catalog.clickAdd(inStock);

    await expect(catalog.cartBadge).toHaveText('1');
    expect.soft(new URL(page.url()).searchParams.get('page')).toBe('2');
    expect.soft(await catalog.visibleBookIds()).toEqual(idsBefore);
  });

  test('@e2e @cart add from a card in a search result keeps the search text and the list', async ({ page }) => {
    const catalog = new CatalogPage(page);
    await catalog.open();
    await catalog.searchInput.fill('the');
    await catalog.searchSubmitButton.click();
    await expect(page).toHaveURL(/query=the/);
    await expect(catalog.booksGrid).toBeVisible();
    const idsBefore = await catalog.visibleBookIds();
    const inStock = await firstEnabledAdd(catalog);

    await catalog.clickAdd(inStock);

    await expect(catalog.cartBadge).toHaveText('1');
    expect.soft(new URL(page.url()).searchParams.get('query')).toBe('the');
    expect.soft(await catalog.visibleBookIds()).toEqual(idsBefore);
  });

  test('@e2e @cart add from a card in a sorted list keeps the sort order and the list', async ({ page }) => {
    const catalog = new CatalogPage(page);
    await catalog.open();
    await catalog.sortSelect.selectOption('price_desc');
    await expect(page).toHaveURL(/sort=price_desc/);
    await expect(catalog.booksGrid).toBeVisible();
    const idsBefore = await catalog.visibleBookIds();
    const inStock = await firstEnabledAdd(catalog);

    await catalog.clickAdd(inStock);

    await expect(catalog.cartBadge).toHaveText('1');
    expect.soft(new URL(page.url()).searchParams.get('sort')).toBe('price_desc');
    expect.soft(await catalog.visibleBookIds()).toEqual(idsBefore);
  });

  // A failed add is never shown as success (person-independent norm: no success text for a failure).
  for (const failure of ['500', 'abort'] as const) {
    test(`@e2e @cart card add when the server ${failure === '500' ? 'answers 500' : 'cannot be reached'}: an error is shown, never success, badge and cart unchanged`, async ({ page }) => {
      const book = await makeBook(`fail-card-${failure}`, 10);
      const catalog = await openCatalogFor(page, book.title);
      await breakAddRequests(page, failure);
      const toast = new Toast(page);

      await catalog.clickAdd(book.id);

      await expect(toast.errorToast).toBeVisible();
      await expect(toast.successToast).toHaveCount(0);
      expect(await badgeCopies(page)).toBe(0);
      await page.unroute('**/api/cart');
      expect(await copiesOnCartPage(page)).toBe(0);
    });

    test(`@e2e @cart book page add when the server ${failure === '500' ? 'answers 500' : 'cannot be reached'}: an error is shown, never success, badge and cart unchanged`, async ({ page }) => {
      const book = await makeBook(`fail-detail-${failure}`, 10);
      const detail = new BookDetailPage(page);
      await detail.open(book.id);
      await breakAddRequests(page, failure);
      const toast = new Toast(page);

      await detail.clickAdd();

      await expect(toast.errorToast).toBeVisible();
      await expect(toast.successToast).toHaveCount(0);
      expect(await badgeCopies(page)).toBe(0);
      await page.unroute('**/api/cart');
      expect(await copiesOnCartPage(page)).toBe(0);
    });
  }
});

async function firstEnabledAdd(catalog: CatalogPage): Promise<number> {
  for (const id of await catalog.visibleBookIds()) {
    if (await catalog.addButton(id).isEnabled()) return id;
  }
  throw new Error('no in-stock card on the page');
}
