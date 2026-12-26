import { test, expect, GUEST, cartLines } from '../../../core/fixtures/shopper.fixture';
import { findBook } from '../../../core/fixtures/guestCart.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { NavBar } from '../../../core/pages/NavBar';
import { readToasts } from '../../../core/utils/toasts';

/*
 * Cases (group g1, e2e): Add to Cart on the catalogue card (home page) as a guest.
 * Start: stand after ../reset-stand.sh; a guest browser with an empty cart; seeded books by title. Cleanup: the cart is cleared.
 * Sources: ticket XPANBFLFA-44 (R1), docs/openapi.json, README ("catalog state in the URL"), the person's answers
 * r-xxxxxxxx/1 (disabled Out of Stock is right) and /4 (adding must not change the shopper's category or page).
 */
test.use({ storageState: GUEST });

test.describe('Cart / add from a catalogue card', () => {
  test('@regression CHK-11 the card button adds one copy at the current price and the badge shows 1', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const catalog = new CatalogPage(page);
    const nav = new NavBar(page);
    await catalog.open();
    await expect(nav.cartBadge).toHaveCount(0);
    const added = page.waitForResponse((r) => r.url().endsWith('/api/cart') && r.request().method() === 'POST');
    await catalog.clickAdd(book.id);
    expect((await added).status()).toBe(201);
    const lines = await cartLines(page);
    expect(lines.map((l) => [l.bookId, l.quantity])).toEqual([[book.id, 1]]);
    await expect(nav.cartBadge).toHaveText('1');
    await expect(catalog.card(book.id)).toContainText(`$${book.price.toFixed(2)}`);
  });

  test('@regression CHK-14 a second card click on the last copy is refused in words and the badge stays 1', async ({ shopper: page }) => {
    const book = await findBook('Last Copy');
    const catalog = new CatalogPage(page);
    const nav = new NavBar(page);
    await catalog.open();
    await catalog.clickAdd(book.id);
    await expect(nav.cartBadge).toHaveText('1');
    await catalog.clickAdd(book.id);
    await expect.poll(async () => (await readToasts(page)).map((t) => t.text).join('|')).toContain('Only 1 in stock and 1 already in your cart');
    expect((await cartLines(page)).map((l) => l.quantity)).toEqual([1]);
    await expect(nav.cartBadge).toHaveText('1');
  });

  test('@regression CHK-15 the card of a book with no stock offers a disabled Out of Stock button and adds nothing', async ({ shopper: page }) => {
    const book = await findBook('Out of Print Classic');
    const catalog = new CatalogPage(page);
    await catalog.open('?query=Out%20of%20Print');
    await expect(catalog.addButton(book.id)).toBeDisabled();
    await expect(catalog.addButton(book.id)).toContainText('Out of Stock');
    expect(await cartLines(page)).toEqual([]);
  });

  test('@regression CHK-20 an add on the default home page leaves the same cards in the same order', async ({ shopper: page }) => {
    const book = await findBook('1984');
    const catalog = new CatalogPage(page);
    await catalog.open();
    const before = await catalog.cardIds();
    await catalog.clickAdd(book.id);
    await expect.poll(async () => (await cartLines(page)).length).toBe(1);
    await page.waitForTimeout(500);
    expect(await catalog.cardIds()).toEqual(before);
    await expect(page).toHaveURL(/\/$/);
  });

  // CHK-42 (REQ-17, the person's answer r-xxxxxxxx/4): the shopper keeps their place. One cell per list state.
  const states: Array<[string, string]> = [
    ['a category', '?category=classics'],
    ['a search', '?query=the'],
    ['a sort by price', '?sort=price_asc'],
    ['page 2', '?page=2'],
    ['page 2 of a sorted list', '?page=2&sort=price_asc'],
  ];
  for (const [label, query] of states) {
    test(`@regression CHK-42 adding from ${label} keeps the URL and the listed books`, async ({ shopper: page }) => {
      const catalog = new CatalogPage(page);
      await catalog.open(query);
      const urlBefore = new URL(page.url());
      const idsBefore = await catalog.cardIds();
      // pick the first card whose button is enabled
      let target = -1;
      for (const id of idsBefore) {
        const n = Number(id.replace('book-card-', ''));
        if (await catalog.addButton(n).isEnabled()) {
          target = n;
          break;
        }
      }
      await catalog.clickAdd(target);
      await expect.poll(async () => (await cartLines(page)).length).toBe(1);
      await page.waitForTimeout(1000);
      const urlAfter = new URL(page.url());
      expect(`${urlAfter.pathname}${urlAfter.search}`).toBe(`${urlBefore.pathname}${urlBefore.search}`);
      expect(await catalog.cardIds()).toEqual(idsBefore);
    });
  }
});
