import { ShopApi } from '../../../core/api/ShopApi';
import { expect, test } from '../../../core/fixtures/shop.fixture';
import { CartPage } from '../../../core/pages/CartPage';
import { HomePage } from '../../../core/pages/HomePage';
import { ToastList } from '../../../core/pages/ToastList';

test.use({ storageState: { cookies: [], origins: [] } });

test('@regression  cart sums are exact and removal hits one line', async ({ page, shop }) => {
  const api = new ShopApi(page.request);
  for (const [price, quantity] of [[12.99, 3], [14.99, 1], [8.99, 3]]) {
    await api.addToCart((await shop.createBook('sum', 10, price)).id, quantity);
  }
  const lines = await api.cartLines();
  const [cart, home] = [new CartPage(page), new HomePage(page)];
  await cart.open();
  await expect.soft(cart.subtotal(lines[0].id)).toContainText('$38.97');
  await expect.soft(cart.total).toHaveText('$80.93');
  expect.soft(await api.cartTotal()).toBe(80.93);
  await cart.removeButton(lines[0].id).click();
  await expect(cart.total).toHaveText('$41.96');
  await expect(home.cartCountBadge).toHaveText('4');
  expect((await api.cartLines()).map((l) => l.id)).toEqual([lines[1].id, lines[2].id]);
  expect((await api.clearCart()).status()).toBe(200);
  await cart.open();
  await expect(cart.emptyMessage).toBeVisible();
});

test('@regression  a two-digit quantity can be typed on the cart page', async ({ page, shop }) => {
  const book = await shop.createBook('typing', 20);
  const api = new ShopApi(page.request);
  await api.addToCart(book.id, 3);
  const [line] = await api.cartLines();
  const cart = new CartPage(page);
  await cart.open();
  const field = cart.quantity(line.id);
  await field.click();
  await field.press('ControlOrMeta+A');
  // Typed at a person's pace
  await page.keyboard.type('12', { delay: 500 });
  await expect.soft(field, 'the field holds what was typed').toHaveValue('12');
  await expect.soft(field, 'focus stays in the field').toBeFocused();
  await expect.poll(() => api.quantityOf(book.id)).toBe(12);
});

// One refused value per class: below 1, above stock, a fraction
for (const value of ['0', '21', '1.5']) {
  test(`@regression  cart page refuses quantity ${value} with a message`, async ({ page, shop }) => {
    const book = await shop.createBook('refuse', 20);
    const api = new ShopApi(page.request);
    await api.addToCart(book.id, 5);
    const [line] = await api.cartLines();
    const [cart, toasts] = [new CartPage(page), new ToastList(page)];
    await cart.open();
    await cart.quantity(line.id).fill(value);
    await expect.soft(toasts.all.first(), 'a message says why').toBeVisible({ timeout: 3000 });
    expect.soft(await api.quantityOf(book.id), 'the previous quantity is kept').toBe(5);
    await expect(cart.quantity(line.id)).toHaveValue('5');
  });
}
