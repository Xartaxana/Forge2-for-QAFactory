import { test, expect } from '../../../core/fixtures/books.fixture';
import { HomePage } from '../../../core/pages/HomePage';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { CartClient } from '../../../core/clients/cartClient';

// A guest: no saved sign-in
test.use({ storageState: { cookies: [], origins: [] } });

test.describe('E2E: guest adds a book to the cart', () => {
  for (const entry of ['catalog card', 'book page'] as const) {
    test(`@smoke @regression guest adds one copy from the ${entry}: one line, quantity 1, the shown price`, async ({ page, shop }) => {
      const book = await shop.book(5, 13.49);
      const home = new HomePage(page);
      const bookPage = new BookDetailPage(page);
      const cartPage = new CartPage(page);
      const price = entry === 'catalog card' ? home.bookPrice(book.id) : bookPage.price;

      if (entry === 'catalog card') await home.openCatalog(book.title);
      else await bookPage.open(book.id);
      await expect(price).toHaveText('$13.49');

      if (entry === 'catalog card') await home.clickAddToCart(book.id);
      else await bookPage.clickAddToCart();

      await expect(home.message('Book added to cart'), 'the shopper is told the book was added').toBeVisible();
      await expect(page, 'no sign-in is asked').not.toHaveURL(/\/login/);
      await expect(home.cartCountBadge, 'the header counts one copy').toHaveText('1');

      const lines = await new CartClient(page.request).lines();
      expect(
        lines.map(({ bookId, quantity }) => ({ bookId, quantity })),
        'the stored cart holds exactly one line of one copy',
      ).toEqual([{ bookId: book.id, quantity: 1 }]);

      await cartPage.open();
      await expect(cartPage.lines).toHaveCount(1);
      await expect(cartPage.line(lines[0].id)).toContainText(book.title);
      await expect(cartPage.line(lines[0].id), 'unit price equals the price shown when adding').toContainText('$13.49 each');
      await expect(cartPage.quantityInput(lines[0].id)).toHaveValue('1');
    });
  }
});
