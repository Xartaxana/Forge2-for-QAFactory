import type { Page, Response } from '@playwright/test';
import { test, expect } from '../../../core/fixtures/store.fixture';
import { CatalogPage } from '../../../core/pages/CatalogPage';
import { CartPage } from '../../../core/pages/CartPage';
import { NavigationBar } from '../../../core/pages/NavigationBar';
import { signInThroughPage } from '../../../core/pages/signIn';

const isAdd = (response: Response) => response.url.endsWith('/api/cart') && response.request.method === 'POST';

async function firstAvailable(page: Page): Promise<number> {
  const id = await page.locator('[data-testid^="add-to-cart-button-"]:not([disabled])').first.getAttribute('data-testid');
  return Number(id!.split('-').pop);
}

async function expectSameView(page: Page, before: string): Promise<void> {
  // the list can reload after the add: give it the chance to move before comparing
  await page.waitForTimeout(1500);
  const now = new URL(page.url);
  const was = new URL(before);
  now.searchParams.sort;
  was.searchParams.sort;
  expect(now.search).toBe(was.search);
}

test.describe('Cart / Add from a catalog card',  => {
  for (const who of ['guest', 'signed-in user']) {
    test(`@smoke @regression ${who} adds one book from a card of the home list`, async ({ store, shopper }) => {
      const { page, api } = shopper;
      if (who !== 'guest') {
        const account = await store.newAccount;
        await signInThroughPage(page, account.email, account.password);
      }
      const catalog = new CatalogPage(page);
      const nav = new NavigationBar(page);
      await catalog.open;
      const book = await api.book(await firstAvailable(page));
      await catalog.clickAddToCart(book.id);
      await expect(nav.toast('Book added to cart')).toBeVisible;
      await expect(nav.cartCountBadge).toHaveText('1');
      const cart = new CartPage(page);
      await cart.open;
      await expect(cart.lines).toHaveCount(1);
      await expect(cart.line(book.title)).toContainText(`Subtotal: $${book.price.toFixed(2)}`);
      await expect(cart.quantityInputs).toHaveValue('1');
    });
  }

  const views: Array<[string, string, string]> = [
    ['a category', '?category=fantasy', 'The Hobbit'],
    ['a category with search and sort', '?category=fantasy&query=the&sort=price_desc', 'The Hobbit'],
    ['a search', '?query=dune', 'Dune'],
    ['an author filter', '?author=Austen', 'Persuasion'],
    ['a price filter', '?minPrice=20&maxPrice=30', 'Sapiens'],
    ['another sort order', '?sort=price_desc', 'The Pragmatic Programmer'],
  ];
  for (const [name, query, title] of views) {
    test(`@regression adding from a list with ${name} adds that book and keeps the list`, async ({ shopper }) => {
      const { page, api } = shopper;
      const book = await api.findBook(title);
      const catalog = new CatalogPage(page);
      await catalog.open(query);
      await expect(catalog.addToCartButton(book.id)).toBeVisible;
      const url = page.url;
      const titles = await catalog.bookTitles.allInnerTexts;
      await catalog.clickAddToCart(book.id);
      await expect(new NavigationBar(page).toast('Book added to cart')).toBeVisible;
      expect(await api.quantities).toEqual({ [book.id]: 1 });
      await expectSameView(page, url);
      expect(await catalog.bookTitles.allInnerTexts).toEqual(titles);
    });
  }

  for (const [name, query] of [['plain', '?page=2'], ['with price filter and sort', '?page=2&minPrice=10&sort=price_desc']]) {
    test(`@regression adding from page 2 (${name}) keeps the shopper on page 2`, async ({ shopper }) => {
      const { page, api } = shopper;
      const catalog = new CatalogPage(page);
      await catalog.open(query);
      const url = page.url;
      const titles = await catalog.bookTitles.allInnerTexts;
      const bookId = await firstAvailable(page);
      await catalog.clickAddToCart(bookId);
      await expect(new NavigationBar(page).toast('Book added to cart')).toBeVisible;
      expect(await api.quantities).toEqual({ [bookId]: 1 });
      await expectSameView(page, url);
      expect(await catalog.bookTitles.allInnerTexts).toEqual(titles);
    });
  }

  for (const [list, query] of [['a filtered list', '?query=the&sort=price_desc'], ['page 2', '?page=2']]) {
    for (const failure of ['answers 500', 'has no connection']) {
      test(`@regression a card add on ${list} that ${failure} is told and changes nothing`, async ({ shopper }) => {
        const { page, api } = shopper;
        const catalog = new CatalogPage(page);
        const nav = new NavigationBar(page);
        await catalog.open(query);
        const url = page.url;
        const bookId = await firstAvailable(page);
        await page.route('**/api/cart', (route) => {
          if (route.request.method !== 'POST') return route.continue;
          return failure === 'answers 500'
            ? route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } })
            : route.abort('internetdisconnected');
        });
        await catalog.clickAddToCart(bookId);
        await expect(nav.toast(/error|failed/i)).toBeVisible;
        // counted at once: a retrying "count 0" would wait a success message out
        expect(await nav.toast('added to cart').count).toBe(0);
        await expectSameView(page, url);
        expect(await api.cart).toEqual([]);
      });
    }
  }

  for (const [list, query] of [['the home list', ''], ['a filtered list', '?query=the'], ['page 2', '?page=2']]) {
    test(`@regression a double click with a human pause on a card of ${list} loses no press and shows no error`, async ({ shopper }) => {
      const { page, api } = shopper;
      const catalog = new CatalogPage(page);
      const nav = new NavigationBar(page);
      await catalog.open(query);
      // the guest's cart cookie exists before the presses, as on a page that has settled
      await api.cart;
      const bookId = await firstAvailable(page);
      const statuses: number[] = [];
      page.on('response', (response) => {
        if (isAdd(response)) statuses.push(response.status);
      });
      await catalog.addToCartButton(bookId).click({ clickCount: 2, delay: 75 });
      await expect.poll( => statuses.length).toBeGreaterThan(0);
      await page.waitForTimeout(1000); // the messages of both presses are still on screen
      const errors = await nav.toast(/error|already exists|failed/i).count;
      // two presses are two additions: a press the page drops without sending it is lost too
      expect.soft(statuses, 'both presses are sent and accepted').toEqual([201, 201]);
      expect.soft(await api.quantities).toEqual({ [bookId]: 2 });
      expect(errors, 'no error message').toBe(0);
    });
  }
});
