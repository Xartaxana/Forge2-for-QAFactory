import { test, expect } from '../../../core/fixtures/shop.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { BookPage } from '../../../core/pages/BookPage';
import { cfg } from '../../../core/config';

test.describe('Cart / Add from the catalog card', () => {
  for (const role of ['guest', 'user', 'admin'] as const) {
    test(`@regression card add puts the book in the cart (${role})`, async ({ guest, user, newShopper, makeBook }) => {
      const shopper = role === 'guest' ? guest : role === 'user' ? user : await newShopper();
      if (role === 'admin') {
        await shopper.api.signIn(cfg.EMAIL_USER, cfg.EMAIL_PASS);
        await shopper.api.clearCart();
      }
      const [first, second] = [await makeBook(), await makeBook()];
      const catalog = new CatalogPage(shopper.page);
      await catalog.openSearch(first.title);
      await catalog.add(first.id);
      await expect(catalog.toast('Book added to cart')).toBeVisible();
      await expect(catalog.badge).toHaveText('1');
      expect(await shopper.api.quantitiesOf(first.id)).toEqual([1]);
      expect(shopper.page.url(), 'the search stays').toContain(`query=${first.title}`);

      await catalog.openSearch(second.title);
      await catalog.add(second.id);
      await expect(catalog.badge).toHaveText('2');
      expect(await shopper.api.quantitiesOf(second.id), 'a second book makes its own line').toEqual([1]);
      if (role === 'admin') await shopper.api.clearCart();
    });
  }

  for (const { label, address } of [
    { label: 'category, sort and filters', address: '/?category=classics&sort=price_desc&author=a' },
    { label: 'page of the catalog', address: '/?page=2' },
  ]) {
    test(`@regression card add keeps the ${label}`, async ({ guest }) => {
      const catalog = new CatalogPage(guest.page);
      await catalog.open(address);
      if (address.includes('classics')) await expect(catalog.booksCount).toContainText('Classics');
      await guest.page.waitForLoadState('networkidle');
      const url = guest.page.url();
      await catalog.addFirstAvailable();
      await expect(catalog.toast('Book added to cart')).toBeVisible();
      await expect(catalog.badge).toHaveText('1');
      await guest.page.waitForLoadState('networkidle');
      expect.soft(guest.page.url(), 'address after the add').toBe(url);
      if (address.includes('classics')) await expect(catalog.booksCount).toContainText('Classics');
    });
  }

  test('@regression the notice of an add does not hide the Cart link and counter on a phone', async ({ guest, makeBook }) => {
    await guest.page.setViewportSize({ width: 375, height: 740 });
    const book = await makeBook();
    const catalog = new CatalogPage(guest.page);
    await catalog.openSearch(book.title);
    await catalog.add(book.id);
    await expect(catalog.toast('Book added to cart')).toBeVisible();
    await expect(catalog.badge).toHaveText('1');
    // Sampled while the notice slides in and stands: a single late look would pass after it has gone.
    let covered = false;
    for (let i = 0; i < 10; i++) {
      covered ||= await catalog.noticeCoversCart();
      await guest.page.waitForTimeout(150);
    }
    expect(covered, 'a notice lies over the Cart link or its counter').toBe(false);
  });

  test('@regression a sold-out book cannot be added from the card or its page', async ({ guest, makeBook }) => {
    const book = await makeBook(0);
    const catalog = new CatalogPage(guest.page);
    await catalog.openSearch(book.title);
    await expect(catalog.addButton(book.id)).toBeDisabled();
    await expect(catalog.addButton(book.id)).toHaveText('Out of Stock');
    const detail = new BookPage(guest.page);
    await detail.openBook(book.id);
    await expect(detail.addButton).toBeDisabled();
    await expect(detail.addButton).toHaveText('Out of Stock');
    expect(await guest.api.cart()).toEqual([]);
  });

  test('@regression the focus stays on the button after a keyboard add: card', async ({ guest, makeBook }) => {
    const book = await makeBook();
    const catalog = new CatalogPage(guest.page);
    await catalog.openSearch(book.title);
    await catalog.addButton(book.id).press('Enter');
    await expect(catalog.toast('Book added to cart')).toBeVisible();
    await expect(catalog.addButton(book.id)).toBeFocused();
  });
});
