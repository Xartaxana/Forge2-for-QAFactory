import type { Page } from '@playwright/test';
import { test, expect } from '../../../core/fixtures/store.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CartPage } from '../../../core/pages/CartPage';
import { WishlistPage } from '../../../core/pages/WishlistPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { signInThroughPage } from '../../../core/pages/signIn';
import { cfg } from '../../../core/config';

async function addAndSettle(page: Page): Promise<void> {
  const detail = new BookDetailPage(page);
  await detail.clickAddToCart;
  // an add that is refused by the page sends nothing: a fixed pause covers both outcomes
  await page.waitForTimeout(1500);
}

test.describe('Cart / Add from the book page',  => {
  test('@regression the book page adds its own book, however it was opened', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const account = await store.newAccount;
    await signInThroughPage(page, account.email, account.password);
    const detail = new BookDetailPage(page);
    const nav = new NavigationBar(page);
    const fromCard = await api.findBook('Dune');
    const direct = await api.findBook('Sapiens');
    const fromWishlist = await api.findBook('Persuasion');
    await api.addToWishlist(fromWishlist.id);
    const expected: Record<number, number> = {};

    const addHere = async (bookId: number, way: string) => {
      await expect(detail.detailPage).toBeVisible;
      await detail.clickAddToCart;
      expected[bookId] = (expected[bookId] ?? 0) + 1;
      await expect.poll( => api.quantities, { message: way }).toEqual(expected);
      await expect(nav.toast('Book added to cart').first).toBeVisible;
      await expect(nav.cartCountBadge).toHaveText(String(Object.values(expected).reduce((sum, n) => sum + n, 0)));
    };

    await new CatalogPage(page).open('?query=dune');
    await page.getByTestId(`book-link-${fromCard.id}`).click;
    await addHere(fromCard.id, 'from a card');

    await detail.open(direct.id);
    await addHere(direct.id, 'from a direct URL');

    const related = page.locator('[data-testid^="related-book-"]').first;
    const relatedId = Number((await related.getAttribute('data-testid'))!.split('-').pop);
    await related.locator('a').first.or(related).first.click;
    await expect(page).toHaveURL(new RegExp(`/books/${relatedId}$`));
    await expect(page.getByTestId('book-detail-title')).toHaveText((await api.book(relatedId)).title);
    await addHere(relatedId, 'from a related book');

    await new WishlistPage(page).open;
    await page.getByTestId(`wishlist-link-${fromWishlist.id}`).click;
    await expect(page).toHaveURL(new RegExp(`/books/${fromWishlist.id}$`));
    await addHere(fromWishlist.id, 'from the wishlist link');

    const cart = new CartPage(page);
    await cart.open;
    await expect(cart.line(fromWishlist.title)).toContainText(`Subtotal: $${fromWishlist.price.toFixed(2)}`);
  });

  test('@regression quantity 3 on the book page puts 3 copies in the cart', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await store.newBook(20, 12.35);
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.fillQuantity(3);
    await detail.clickAddToCart;
    await expect(new NavigationBar(page).toast('3 copies added to cart')).toBeVisible;
    const cart = new CartPage(page);
    await cart.open;
    await expect(cart.quantityInputs).toHaveValue('3');
    await expect(cart.line(book.title)).toContainText('Subtotal: $37.05');
    expect(await api.quantities).toEqual({ [book.id]: 3 });
  });

  const typed: Array<[string, string[], number]> = [
    ['Backspace then 3', ['Backspace', '3'], 3],
    ['select all then 12', ['Control+a', '1', '2'], 12],
  ];
  for (const [name, keys, wanted] of typed) {
    test(`@regression a quantity keyed one key at a time is the one added: ${name}`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const book = await store.newBook(50);
      const detail = new BookDetailPage(page);
      await detail.open(book.id);
      await detail.typeQuantity(keys);
      await expect.soft(detail.quantityInput).toHaveValue(String(wanted));
      await addAndSettle(page);
      expect(await api.quantities).toEqual({ [book.id]: wanted });
    });
  }

  const invalid: Array<[string, string[]]> = [
    ['0', ['Control+a', '0']],
    ['-2', ['Control+a', '-', '2']],
    ['2.5', ['Control+a', '2', '.', '5']],
    ['an emptied field', ['Control+a', 'Delete']],
  ];
  for (const [name, keys] of invalid) {
    test(`@regression keying ${name} adds nothing the shopper did not enter and is refused in words`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      const book = await store.newBook(50);
      const detail = new BookDetailPage(page);
      await detail.open(book.id);
      await detail.typeQuantity(keys);
      await addAndSettle(page);
      expect.soft(await api.quantities, 'the cart is unchanged').toEqual({});
      const refusal = new NavigationBar(page)
        .toast(/quantity|whole number|at least|valid/i)
        .or(page.locator('[role="alert"]').filter({ hasText: /quantity|whole|valid|least/i }));
      const nativeMessage = await detail.quantityInput.evaluate((input: HTMLInputElement) => input.validationMessage);
      expect((await refusal.count) > 0 || nativeMessage !== '', 'the refusal is told').toBe(true);
    });
  }

  test('@regression a stock refusal on the book page stays long enough to read', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const book = await store.newBook(4);
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.fillQuantity(9);
    await detail.clickAddToCart;
    const refusal = new NavigationBar(page).toast('Only 4 in stock');
    await expect(refusal).toBeVisible;
    expect(await api.cart).toEqual([]);
    // the assertion is about lifetime, so the wait is the thing under test
    await page.waitForTimeout(2000);
    await expect(refusal).toBeVisible({ timeout: 100 });
  });

  test('@regression a book with no stock cannot be added from the card, its page, the wishlist or the API', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const account = await store.newAccount;
    await signInThroughPage(page, account.email, account.password);
    const book = await api.findBook('Out of Print Classic');
    await api.addToWishlist(book.id);
    const catalog = new CatalogPage(page);
    await catalog.open('?query=Out%20of%20Print');
    await expect(catalog.addToCartButton(book.id)).toBeDisabled;
    await expect(catalog.addToCartButton(book.id)).toHaveText('Out of Stock');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await expect(detail.addToCartButton).toBeDisabled;
    await expect(detail.addToCartButton).toHaveText('Out of Stock');
    const wishlist = new WishlistPage(page);
    await wishlist.open;
    await expect(wishlist.moveButton(book.id)).toBeDisabled;
    const response = await api.add(book.id, 1);
    expect(response.status).toBe(400);
    expect((await response.json).code).toBe('OUT_OF_STOCK');
    expect(await api.cart).toEqual([]);
  });

  test('@regression card, book page and wishlist adds of one book make one line of 3', async ({ store, shopper }) => {
    const { page, api } = shopper;
    const account = await store.newAccount;
    await signInThroughPage(page, account.email, account.password);
    const book = await api.findBook('Dune');
    await api.addToWishlist(book.id);
    const nav = new NavigationBar(page);
    const catalog = new CatalogPage(page);
    await catalog.open('?query=dune');
    await catalog.clickAddToCart(book.id);
    await expect(nav.cartCountBadge).toHaveText('1');
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.clickAddToCart;
    await expect(nav.cartCountBadge).toHaveText('2');
    const wishlist = new WishlistPage(page);
    await wishlist.open;
    await wishlist.clickMoveToCart(book.id);
    await expect(nav.cartCountBadge).toHaveText('3');
    await page.goto(`${cfg.BASE_URL}/cart`);
    const cart = new CartPage(page);
    await expect(cart.lines).toHaveCount(1);
    await expect(cart.quantityInputs).toHaveValue('3');
    await expect(cart.line(book.title)).toContainText(`Subtotal: $${(book.price * 3).toFixed(2)}`);
  });
});
