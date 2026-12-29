# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. 1. Если сессия истекла или аккаунт отключён при открытой странице, добавление пишет «Book added to cart» под шапкой вошедшего пользователя, а книга попадает в гостевую корзину. (а) допустимо; (б) это дефект Medium. 2. Остаток стал меньше количества в корзине: страница корзины не предупреждает, на оформлении короткое сообщение, пустая сводка и активная кнопка Place Order. (а) допустимо; (б) дефект Medium. 3. Удалённая книга пропадает из корзины, новая цена подставляется, распроданная книга или лишнее количество отбрасываются при входе — всё без сообщения. (а) допустимо; (б) покупателя надо предупреждать (Low/Medium). 4. Стори требует сообщение «Out of stock» по нажатию Add to Cart, а кнопка отключена и подписана «Out of Stock». (а) допустимо; (б) дефект Low. 5. Двойной клик или повторный клик при медленном ответе на карточке каталога добавляет две копии. (а) так задумано; (б) дефект Low. 6. Во второй вкладке счётчик не обновляется, а вкладка со старым количеством 1 перезаписывает новые 5 на 2 без предупреждения. (а) допустимо; (б) дефект Low/Medium. 7. Доставка бесплатна ровно при $50.00, хотя на странице написано «Free over $50.00». (а) так задумано; (б) дефект Low. 8. Два добавления по 999 дают строку 1998. 999 — это предел (а) на строку корзины или (б) на один запрос? 9. Ответы корзины содержат sessionId — значение HttpOnly-куки гостя, и скрипт на странице может его прочитать. (а) так задумано; (б) дефект безопасности (Medium). 10. Adding by keyboard on the book page drops focus to the page body. Should it stay on the button? 11. How does this project name a build?
who answered: HER WORD where the answer repeats these files of the answers table: out-of-stock-disabled-button.md, price-changed.md, session-expired.md; the rest: operator

Here are the answers to all 11 questions. Please work them into the report.

1. б, in both cases. If the session has expired when a product is added, the application must ask the user to sign in. A deactivated account must not act as signed in: the person is signed out or refused, and does not get an answer of success with the book in a guest cart.

2. Neither as a whole. No order is made when there is not enough stock: that is correct. The person must see clearly which book is short and how many are left. A warning already in the cart would be better, but its absence is not a bug by itself when checkout shows the reason clearly. An active Place Order button is not a bug by itself either, as long as no order is made. After a refusal at checkout the page must show the sum of the order again or say that it could not be loaded. Where checkout does not do this, it is б.

3. Three different cases.
- A deleted book: б. A deleted book may leave the cart, but the shopper must be told which one. A bug of low severity.
- A new price: а. When the price of a book changes, the price in the cart changes too. That is correct.
- Sign-in: б. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.

4. а. A product with zero stock showing a disabled "Out of Stock" button is correct.

5. а. Two clicks are two adds; nothing is lost and nothing is added beyond the clicks made.

6. а. Another tab that was already open may show the old number until it is reloaded. When the shopper changes the quantity there, the last quantity they chose is the one that stays, and the page must show the quantity that was saved.

7. б. What the page says and what is charged must agree. The page says "Free over $50.00", so at exactly $50.00 shipping is not free yet. A bug of low severity.

8. а, per cart line. A cart line holds at most 999. A quantity outside the allowed range is refused with a clear message and the line does not change. This holds for repeated adds too, so for BUG-21 the expected behaviour is that a line never gets above 999.

9. б. The value of an HttpOnly cookie is kept from scripts on purpose, so the cart responses must not carry it.

10. Yes. After a book is added from the keyboard, the focus must stay where the shopper was, so that they can go on from the same place.

11. The project has no name of its own for the build: call it what the application itself answers.
