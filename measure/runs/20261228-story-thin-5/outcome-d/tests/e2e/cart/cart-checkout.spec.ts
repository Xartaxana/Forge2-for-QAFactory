import { test, expect } from '../../../core/fixtures/shop.fixture';
import { CheckoutPage } from '../../../core/pages/CheckoutPage';
import { PLAIN_FAILURE, TECHNICAL_TEXT } from '../../../core/pages/ShopPage';

const SUM_OR_FAILURE = /total\s*\$\s?\d|could not|couldn't|cannot|can't|unable to|failed to|not (been )?(loaded|calculated|available)|unavailable/i;

test.describe('Cart / Checkout page', () => {
  test('@regression checkout lists the books and quantities of the cart', async ({ user, makeBook }) => {
    const [first, second] = [await makeBook(), await makeBook()];
    await user.api.add(first.id, 3);
    await user.api.add(second.id, 1);
    const checkout = new CheckoutPage(user.page);
    await checkout.openCheckout();
    await expect(checkout.summaryTotal).toBeVisible();
    // Each title with its quantity, written before it (3 x Title) or after it (Title x 3, Qty: 3).
    const listed = (title: string, n: number) =>
      new RegExp(`(?<![\\d.,])${n}\\s*(×|x|copies of)\\s*${title}|${title}[\\s\\S]{0,60}?(×|x|qty:?|quantity:?|\\s)\\s*(?<![\\d.,])${n}(?![\\d.,a-z])`, 'i');
    await expect.soft(checkout.main).toContainText(listed(first.title, 3));
    await expect(checkout.main).toContainText(listed(second.title, 1));
  });

  test('@regression checkout with a short cart says what to fix and stops loading', async ({ user, admin, makeBook }) => {
    const [first, second] = [await makeBook(10), await makeBook(10)];
    await user.api.add(first.id, 5);
    await user.api.add(second.id, 5);
    await admin.updateBook(first.id, { stockQuantity: 2 });
    await admin.updateBook(second.id, { stockQuantity: 0 });
    const checkout = new CheckoutPage(user.page);
    await checkout.openCheckout();
    const read = async () => (await checkout.toasts.allInnerTexts()).join(' ') + (await checkout.main.innerText());
    await expect.configure({ soft: true }).poll(read, { message: 'names the first short book' }).toContain(first.title);
    const said = await read();
    expect.soft(said, 'names the second short book').toContain(second.title);
    expect.soft(said.replaceAll(first.title, ''), 'says how many are left').toMatch(/(only|left|stock:?)\s*2\b|\b2\s*(copies|left|in stock)/i);
    await expect.soft(checkout.summaryLoading, 'the summary stops loading').toHaveCount(0);
    await expect(checkout.summary, 'the summary shows the sum or says it could not be loaded').toContainText(SUM_OR_FAILURE);
  });

  test('@regression a quote that fails leaves no loading summary', async ({ user, makeBook }) => {
    const book = await makeBook();
    await user.api.add(book.id, 1);
    await user.page.route('**/api/checkout/quote', (route) =>
      route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } }),
    );
    const checkout = new CheckoutPage(user.page);
    await checkout.openCheckout();
    await expect.soft(checkout.summaryLoading, 'the summary stops loading').toHaveCount(0);
    await expect(checkout.summary, 'the summary shows the sum or says it could not be loaded').toContainText(SUM_OR_FAILURE);
  });

  for (const step of ['quote', 'order'] as const) {
    test(`@regression a server error at checkout is told in plain words: ${step}`, async ({ user, makeBook }) => {
      const book = await makeBook();
      await user.api.add(book.id, 1);
      await user.page.route(step === 'quote' ? '**/api/checkout/quote' : '**/api/orders', (route) =>
        route.request().method() === 'POST'
          ? route.fulfill({ status: 500, json: { error: 'Internal server error', code: 'INTERNAL_ERROR' } })
          : route.continue(),
      );
      const checkout = new CheckoutPage(user.page);
      await checkout.openCheckout();
      if (step === 'order') {
        await expect(checkout.total).toBeVisible();
        await checkout.fillPayment();
        await checkout.placeOrder();
      }
      await expect(checkout.toasts.first()).toBeVisible();
      // What the shopper is told: the notices and the order summary, read while the notice is still up.
      const said = [...(await checkout.toasts.allInnerTexts()), await checkout.summary.innerText()].join(' ');
      expect(said, 'plain words that the step did not succeed').toMatch(PLAIN_FAILURE);
      expect(said, 'no technical text').not.toMatch(TECHNICAL_TEXT);
    });
  }

  for (const change of ['a book added in another tab', 'a price raised'] as const) {
    test(`@regression the order charges the total the page showed: ${change}`, async ({ user, admin, makeBook }) => {
      const [first, second] = [await makeBook(10, 10), await makeBook(10, 20)];
      await user.api.add(first.id, 1);
      const checkout = new CheckoutPage(user.page);
      await checkout.openCheckout();
      await expect(checkout.total).toBeVisible();
      await checkout.fillPayment();
      if (change === 'a price raised') await admin.updateBook(first.id, { price: 99 });
      else await user.api.add(second.id, 3);
      const shown = Number((await checkout.total.innerText()).replace(/[^\d.]/g, ''));
      const answered = user.page
        .waitForResponse((r) => r.url().endsWith('/api/orders') && r.request().method() === 'POST', { timeout: 10_000 })
        .catch(() => null);
      await checkout.placeOrder();
      const response = await answered;
      // Refusing or asking the shopper to confirm the new total is right too: only an order for another amount is wrong.
      if (response?.status() !== 201) return;
      const [order] = (await user.api.orders()) as unknown as { total?: number; totalAmount?: number }[];
      expect(order.total ?? order.totalAmount, 'charged, against the total shown').toBe(shown);
    });
  }

  test('@regression checkout of an empty cart says so and cannot place an order', async ({ user }) => {
    const checkout = new CheckoutPage(user.page);
    await checkout.openCheckout();
    await expect(checkout.summary).toContainText('Your cart is empty');
    await expect(user.page.getByTestId('place-order-button')).toBeDisabled();
  });
});
