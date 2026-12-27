import { test, expect, cartOf, addViaBrowser, quantities, Book, Line } from '../../../core/fixtures/cart.fixture';
import { CartPage } from '../../../core/pages/CartPage';

test.describe('E2E: Quantity change on the cart page',  => {
  let cart: CartPage;
  let book: Book;
  let line: Line;

  test.beforeEach(async ({ page, shop }) => {
    await shop.signedIn(page);
    book = await shop.book({ stockQuantity: 100 });
    await addViaBrowser(page, book.id, 2);
    cart = new CartPage(page);
    await cart.open;
    [line] = await cartOf(page);
  });

  const saved = async  => (await cartOf(cart['page']))[0].quantity;

  async function selectAll {
    await cart.quantity(line.id).click;
    await cart.quantity(line.id).press('ControlOrMeta+a');
  }

  for (const value of ['12', '99']) {
    test(`@regression @e2e @cart typing ${value} key by key saves ${value}`, async ({ page }) => {
      await selectAll;
      await page.keyboard.type(value, { delay: 600 });
      await page.waitForTimeout(1500);
      expect.soft(await saved, 'the number typed is saved').toBe(Number(value));
      await expect.soft(cart.quantity(line.id)).toHaveValue(value);
      await expect.soft(cart.quantity(line.id), 'focus is kept').toBeFocused;
    });
  }

  test('@regression @e2e @cart an erased field stays empty and takes the new number', async ({ page }) => {
    await selectAll;
    await page.keyboard.press('Backspace');
    await page.waitForTimeout(800);
    await expect(cart.quantity(line.id)).toHaveValue('');
    await page.keyboard.type('5', { delay: 300 });
    await expect.poll(saved).toBe(5);
    await expect(cart.quantity(line.id)).toHaveValue('5');
  });

  test('@regression @e2e @cart arrow up raises the line by one', async  => {
    await cart.quantity(line.id).press('ArrowUp');
    await expect.poll(saved).toBe(3);
    await expect(cart.quantity(line.id)).toHaveValue('3');
    await expect(cart.subtotal(line.id)).toContainText('$31.50');
    await expect(cart.total).toHaveText('$31.50');
    await expect(cart.cartBadge).toHaveText('3');
  });

  for (const value of ['0', '-1', '1.5', '101']) {
    test(`@regression @e2e @cart ${value} on the cart page is rejected in words and the line stays`, async ({ page }) => {
      // One input event carrying the whole value, so that only this value is judged
      await cart.quantity(line.id).fill(value);
      await expect(cart.toasts.first, 'a rejection message').toBeVisible({ timeout: 3000 });
      await cart.open;
      expect(quantities(await cartOf(page))).toEqual({ [book.id]: 2 });
      await expect(cart.quantity(line.id)).toHaveValue('2');
    });
  }
});
