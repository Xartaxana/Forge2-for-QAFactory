import { test, expect } from '../../../core/fixtures/cart.fixture';
import { BookPage, CartPage, CatalogPage, WishlistPage, ShopChrome } from '../../../core/pages/ShopPages';
import { tags } from '../../../core/utils/tags';

const t = tags.regression;

test.describe('Cart / catalog card', () => {
  for (const view of ['plain', 'search', 'author and price filter', 'sort', 'category', 'page 2']) {
    test(`${t} card add on ${view} view adds one copy and keeps the view`, async ({ page, me }) => {
      const catalog = new CatalogPage(page);
      const query = { search: '?query=the', 'author and price filter': '?author=Orwell&maxPrice=20', sort: '?sort=price_desc' }[view] ?? '';
      await catalog.open(query);
      await catalog.grid.waitFor();
      if (view === 'category') {
        await catalog.categoryChips.first().click();
        await expect(page).toHaveURL(/category=/);
      }
      if (view === 'page 2') {
        await catalog.nextPage.click();
        await expect(catalog.pageInfo).toContainText('Page 2');
      }
      await expect(catalog.enabledAddButtons.first()).toBeVisible();
      const url = page.url();
      const button = catalog.enabledAddButtons.first();
      const bookId = Number((await button.getAttribute('data-testid'))!.split('-').pop());
      await button.click();
      await expect(catalog.toast('Book added to cart')).toBeVisible();
      await expect(catalog.badge).toHaveText('1');
      expect(await me.quantities()).toEqual({ [bookId]: 1 });
      expect(page.url(), 'the shopper stays on the same view').toBe(url);
    });
  }
});

test.describe('Cart / book page', () => {
  test(`${t} default and chosen quantity show correct lines and total`, async ({ page, me, newBook }) => {
    const cheap = await newBook(10, 0.1);
    const other = await newBook(10, 7.35);
    const book = new BookPage(page);
    await book.open(cheap.id);
    await book.addButton.click();
    await expect(book.badge).toHaveText('1');
    await book.open(other.id);
    await book.typeQuantity('3');
    await book.addButton.click();
    await expect(book.toast('3 copies added to cart')).toBeVisible();
    await expect(book.badge).toHaveText('4');
    const cart = new CartPage(page);
    await cart.open();
    const lines = await me.lines();
    const line = lines.find((l) => l.bookId === other.id)!;
    await expect(cart.line(line.id)).toContainText(other.title);
    await expect(cart.line(line.id)).toContainText('$7.35 each');
    await expect(cart.quantity(line.id)).toHaveValue('3');
    await expect(cart.subtotal(line.id)).toContainText('$22.05');
    await expect(cart.total).toHaveText('$22.15');
    await expect(cart.root).toContainText('2 titles, 4 copies');
  });

  test(`${t} quantity field rejects 0, -1, 1.5 and abc and keeps what is typed`, async ({ page, me, newBook }) => {
    const book = new BookPage(page);
    for (const value of ['0', '-1', '1.5', 'abc']) {
      // Stock above 15, so that a value turned into another number is not refused for stock
      const item = await newBook(20);
      await book.open(item.id);
      await book.typeQuantity(value);
      await book.addButton.click();
      await expect.soft(book.errorToasts.first(), `"${value}" is rejected with a message`).toBeVisible({ timeout: 2000 });
      expect.soft((await me.quantities())[item.id], `"${value}" adds nothing`).toBeUndefined();
    }
    const item = await newBook(20);
    await book.open(item.id);
    await book.quantity.press('End');
    await book.quantity.press('Backspace');
    await book.quantity.pressSequentially('3');
    await expect.soft(book.quantity, 'clear, then type 3').toHaveValue('3');
    await book.addButton.click();
    await expect(book.toasts.filter({ hasText: /added to cart/i }).last()).toBeVisible();
    expect.soft((await me.quantities())[item.id], 'clear, type 3, add: 3 copies').toBe(3);
  });

  test(`${t} an empty field adds only what it shows, a typed 12 adds 12`, async ({ page, me, newBook }) => {
    const first = await newBook(14);
    const second = await newBook(14);
    const book = new BookPage(page);
    await book.open(first.id);
    await book.quantity.fill('');
    const shown = await book.quantity.inputValue();
    await book.addButton.click();
    await expect(book.toasts.first()).toBeVisible();
    expect(String((await me.quantities())[first.id] ?? '')).toBe(shown);
    await book.open(second.id);
    await book.typeQuantity('12');
    await book.addButton.click();
    await expect(book.toast('12 copies added to cart')).toBeVisible();
    expect((await me.quantities())[second.id]).toBe(12);
  });

  for (const surface of ['book page', 'catalog card']) {
    test(`${t} the stock limit message on the ${surface} stays readable`, async ({ page, me, newBook }) => {
      const item = await newBook(1);
      await me.add(item.id, 1);
      const chrome = new ShopChrome(page);
      if (surface === 'book page') {
        const book = new BookPage(page);
        await book.open(item.id);
        await book.addButton.click();
      } else {
        const catalog = new CatalogPage(page);
        await catalog.open(`?query=${encodeURIComponent(item.title)}`);
        await catalog.addButton(item.id).click();
      }
      const message = chrome.toast('Only 1 in stock');
      await expect(message).toBeVisible();
      // The requirement is readability: the message must still be there after a reading pause
      await page.waitForTimeout(2000);
      await expect(message, 'still visible after 2 s').toBeVisible({ timeout: 100 });
      expect(await me.quantities()).toEqual({ [item.id]: 1 });
    });
  }

  test(`${t} a sold-out book cannot be added, also from a stale page`, async ({ page, me, newBook, setBook }) => {
    const sold = await newBook(0);
    const stale = await newBook(3);
    const book = new BookPage(page);
    const catalog = new CatalogPage(page);
    await book.open(sold.id);
    await expect(book.addButton).toHaveText('Out of Stock');
    await expect(book.addButton).toBeDisabled();
    await catalog.open(`?query=${encodeURIComponent(sold.title)}`);
    await expect(catalog.addButton(sold.id)).toBeDisabled();
    await catalog.open(`?query=${encodeURIComponent(stale.title)}`);
    await catalog.addButton(stale.id).waitFor();
    await setBook(stale, { stockQuantity: 0 });
    await catalog.addButton(stale.id).click();
    await expect(catalog.toast('is out of stock')).toBeVisible();
    await setBook(stale, { stockQuantity: 3 });
    await book.open(stale.id);
    await setBook(stale, { stockQuantity: 0 });
    await book.addButton.click();
    await expect(book.toast('is out of stock')).toBeVisible();
    const api = await me.tryAdd({ bookId: sold.id, quantity: 1 });
    expect((await api.json()).code).toBe('OUT_OF_STOCK');
    expect(await me.quantities()).toEqual({});
  });
});

test.describe('Cart / wishlist', () => {
  test(`${t} move to cart moves one copy and keeps other saved books`, async ({ page, me, signedIn, newBook }) => {
    expect(signedIn.email).toBeTruthy();
    const moved = await newBook(5);
    const kept = await newBook(5);
    await me.save(moved.id);
    await me.save(kept.id);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await wishlist.moveButton(moved.id).click();
    await expect(wishlist.toast('Moved to cart')).toBeVisible();
    await expect(wishlist.badge).toHaveText('1');
    expect(await me.quantities()).toEqual({ [moved.id]: 1 });
    await page.reload();
    await expect(wishlist.item(kept.id)).toBeVisible();
    await expect(wishlist.item(moved.id)).toHaveCount(0);
  });

  test(`${t} a move whose wishlist removal fails is not shown as done`, async ({ page, me, signedIn, newBook }) => {
    expect(signedIn.email).toBeTruthy();
    const item = await newBook(5);
    await me.save(item.id);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    const path = `/api/wishlist/${item.id}`;
    // Test double on the removal only; the add goes to the stand
    await page.route(
      (url) => url.pathname === path,
      (route) => route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } }),
    );
    const removal = page.waitForResponse((r) => new URL(r.url()).pathname === path);
    await wishlist.moveButton(item.id).click();
    await removal;
    await expect(wishlist.toasts.first()).toBeVisible();
    expect(await me.savedBookIds(), 'the server keeps the book saved').toContain(item.title);
    const told = (await wishlist.errorToasts.count()) > 0;
    const listed = (await wishlist.item(item.id).count()) === 1;
    expect(told || listed, 'an error is shown, or the book stays listed').toBe(true);
  });

  test(`${t} a refused move says why and keeps the book`, async ({ page, me, signedIn, newBook, setBook }) => {
    expect(signedIn.email).toBeTruthy();
    const full = await newBook(1);
    const sold = await newBook(0);
    const stale = await newBook(2);
    for (const item of [full, sold, stale]) await me.save(item.id);
    await me.add(full.id, 1);
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await expect(wishlist.moveButton(sold.id)).toBeDisabled();
    await expect(wishlist.item(sold.id)).toContainText('Out of Stock');
    await wishlist.moveButton(full.id).click();
    await expect(wishlist.toast('Only 1 in stock')).toBeVisible();
    await setBook(stale, { stockQuantity: 0 });
    await wishlist.moveButton(stale.id).click();
    await expect(wishlist.toast('is out of stock')).toBeVisible();
    expect(await me.quantities()).toEqual({ [full.id]: 1 });
    const saved = await me.savedBookIds();
    for (const item of [full, stale]) expect(saved).toContain(item.title);
  });

  test(`${t} the same book added three ways makes one line`, async ({ page, me, signedIn, newBook }) => {
    expect(signedIn.email).toBeTruthy();
    const item = await newBook(9);
    await me.save(item.id);
    const catalog = new CatalogPage(page);
    await catalog.open(`?query=${encodeURIComponent(item.title)}`);
    await catalog.addButton(item.id).click();
    await expect(catalog.badge).toHaveText('1');
    const book = new BookPage(page);
    await book.open(item.id);
    await book.typeQuantity('2');
    await book.addButton.click();
    await expect(book.badge).toHaveText('3');
    const wishlist = new WishlistPage(page);
    await wishlist.open();
    await wishlist.moveButton(item.id).click();
    await expect(wishlist.badge).toHaveText('4');
    expect((await me.lines()).map((l) => [l.bookId, l.quantity])).toEqual([[item.id, 4]]);
  });
});
