import { test, expect } from '../../../core/fixtures/shop.fixture';
import { BookPage } from '../../../core/pages/BookPage';
import { CartPage } from '../../../core/pages/CartPage';

test.describe('Cart / Add from the book page', () => {
  test('@regression book page adds the chosen quantity to one line', async ({ guest, makeBook }) => {
    const book = await makeBook(10, 19.99);
    const detail = new BookPage(guest.page);
    await detail.openBook(book.id);
    await detail.add();
    await expect(detail.toast('Book added to cart')).toBeVisible();
    await expect(detail.badge).toHaveText('1');
    expect(await guest.api.quantitiesOf(book.id)).toEqual([1]);

    await guest.api.clearCart();
    await detail.openBook(book.id);
    await detail.typeQuantity('3');
    await detail.add();
    await expect(detail.toast('3 copies added to cart')).toBeVisible();
    expect(await guest.api.quantitiesOf(book.id)).toEqual([3]);
    const cart = new CartPage(guest.page);
    const [line] = await guest.api.cart();
    await cart.openCart();
    await expect(cart.line(line.id)).toContainText('$19.99 each');
    await expect(cart.subtotal(line.id)).toContainText('$59.97');

    await detail.openBook(book.id);
    await detail.typeQuantity('2');
    await detail.add();
    await expect(detail.badge).toHaveText('5');
    expect(await guest.api.quantitiesOf(book.id), 'the second add raises the line').toEqual([5]);
  });

  test('@regression the focus stays on the button after a keyboard add: book page', async ({ guest, makeBook }) => {
    const book = await makeBook(10);
    const detail = new BookPage(guest.page);
    await detail.openBook(book.id);
    await detail.addButton.press('Enter');
    await expect(detail.toast('Book added to cart')).toBeVisible();
    await expect(detail.addButton).toBeFocused();
  });

  // The reason a refusal has to give: the allowed range or the stock limit.
  const belowRange = /valid quantity|at least 1|minimum|greater than (0|zero)|positive|between 1|1 (to|and|-) ?999/i;
  const notWhole = /valid quantity|whole number|integer|decimal|fraction|between 1|1 (to|and|-) ?999/i;
  const noNumber = /valid quantity|enter a (quantity|number)|quantity is required|must be a number|whole number|at least 1|between 1|1 (to|and|-) ?999/i;
  const invalid = [
    { label: 'zero', typed: '0', stock: 5, reason: belowRange },
    { label: 'negative', typed: '-1', stock: 2000, reason: belowRange },
    { label: 'fraction', typed: '1.5', stock: 2000, reason: notWhole },
    { label: 'letters', typed: 'abc', stock: 5, reason: noNumber },
    { label: 'empty', typed: '', stock: 5, reason: noNumber },
    { label: 'above stock', typed: '6', stock: 5, reason: /only 5|5 (copies )?(in stock|available|left)|(exceeds|more than)[^.]*stock/i },
    { label: 'above 999', typed: '1000', stock: 2000, reason: /999|valid quantity/i },
  ];
  for (const { label, typed, stock, reason } of invalid) {
    test(`@regression book page refuses the quantity entry: ${label}`, async ({ guest, makeBook }) => {
      const book = await makeBook(stock);
      const detail = new BookPage(guest.page);
      await detail.openBook(book.id);
      const messages = await detail.recordToasts();
      await detail.typeQuantity(typed);
      await detail.add();
      await expect.configure({ soft: true }).poll(async () => (await messages()).join(' '), { message: 'the refusal gives its reason' }).toMatch(reason);
      expect.soft(await messages(), 'no success message').not.toContainEqual(expect.stringContaining('added to cart'));
      expect(await guest.api.cart(), `nothing is added for '${typed}'`).toEqual([]);
    });
  }

  test('@regression clearing the quantity and typing 3 adds 3', async ({ guest, makeBook }) => {
    const book = await makeBook(50);
    const detail = new BookPage(guest.page);
    await detail.openBook(book.id);
    await detail.quantity.click();
    await detail.quantity.press('End');
    await detail.quantity.press('Backspace');
    await detail.quantity.pressSequentially('3', { delay: 100 });
    await expect(detail.quantity).toHaveValue('3');
    await detail.add();
    await expect(detail.toasts.first()).toBeVisible();
    expect(await guest.api.quantitiesOf(book.id)).toEqual([3]);
  });
});
