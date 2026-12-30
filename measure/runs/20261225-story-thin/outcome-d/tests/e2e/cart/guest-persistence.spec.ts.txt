import { test, expect } from '../../../core/fixtures/guestCart.fixture';
import { BookDetailPage } from '../../../core/pages/BookDetailPage';
import { CartPage } from '../../../core/pages/CartPage';
import { cfg } from '../../../core/config';

test.describe('Cart / guest cart persistence and isolation', () => {
  test('@regression guest cart survives reload and a new tab of the same browser, and another browser sees an empty cart', async ({ guestContext, browser, book }) => {
    const page = await guestContext.newPage();
    const detail = new BookDetailPage(page);
    await detail.open(book.id);
    await detail.fillQuantity(2);
    await detail.clickAddToCart();
    await expect(detail.toast).toContainText('2 copies added to cart');

    // reload
    await page.reload();
    await expect(detail.cartCountBadge).toHaveText('2');

    // new tab, same context (same cookies)
    const tab = await guestContext.newPage();
    const tabCart = new CartPage(tab);
    await tabCart.open();
    await expect(tabCart.itemQuantity(tabCart.itemByTitle(book.title))).toHaveValue('2');

    // another browser context: no cookie, no cart
    const other = await browser.newContext({ storageState: { cookies: [], origins: [] }, baseURL: cfg.BASE_URL });
    const otherPage = await other.newPage();
    const otherCart = new CartPage(otherPage);
    await otherCart.open();
    await expect(otherCart.emptyMessage).toBeVisible();
    await expect(otherCart.items).toHaveCount(0);
    await expect(otherCart.cartCountBadge).toHaveCount(0);
    await other.close();
  });
});
