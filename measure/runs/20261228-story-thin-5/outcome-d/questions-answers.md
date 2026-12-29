# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. 1. Вопрос: достаточно ли неактивной кнопки «Out of Stock» (и пометки «Out of Stock») вместо сообщения после нажатия? 2. [книга уже лежит в корзине, а остаток потом уменьшился, вплоть до нуля] Вопрос: что должна показать корзина в таком случае? 3. Письменные требования не описывают часть обычного поведения корзины. Ниже то, что я принял за норму; всё, что работает иначе, будет описано как дефект. [the list of 8 items is cut] Вопрос: согласны с этим списком?  Below are the sources that were read, each with what it says that was left out and why (name what you want back in), the understanding, its requirements, and what it took as true without your word. Every check and the verdict are counted against this list.
who answered: HER WORD where the answer repeats these files of the answers table: network-lost.md, out-of-stock-disabled-button.md, price-changed.md, quantity-invalid.md; the rest: operator

Question 1: option 1. A product with zero stock showing a disabled "Out of Stock" button is correct.

Question 2: option 2. No order is made when there is not enough stock: that is correct. The person must see clearly which book is short and how many are left. A warning already in the cart would be better, but its absence is not a bug by itself when checkout shows the reason clearly.

Question 3: option 2, yes to the whole list except item 1, and there only for a lost connection. If the connection drops while a product is being added, the system must complete the action. So for "no network" an error message with the cart left unchanged is not the expected result. The rest of item 1 stays as it is.

Question 4: Yes, this is what the task is about, with two corrections.
-  and : the same correction for a lost connection as in question 3.
-  and : Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart. For these entries a visible correction to another quantity is not enough.

## 2. 6. Вопрос: как должна вести себя корзина в шести случаях ниже? 6.1. При входе гостевая корзина переносится в аккаунт, и количество урезается по остатку или распроданная книга убирается. Нужно ли сообщить об этом покупателю? 6.2. Сколько должна храниться корзина гостя? 6.3. Связь пропала во время добавления. Вы сказали, что система должна завершить действие. Пока не уточнено, проверяется так: страница остаётся открытой, и в течение 30 секунд после возврата связи книга в корзине без повторного нажатия. 6.4. Есть ли предел копий в одной строке корзины? 6.5. Покупатель вышел из аккаунта в одной вкладке и нажал «Add to Cart» в другой, ещё открытой. 6.6. Корзина не загрузилась из-за ошибки сервера. Судя по коду (не запускалось), рядом с сообщением об ошибке будет написано «Your cart is empty».
who answered: HER WORD where the answer repeats these files of the answers table: network-lost.md; the rest: operator

6.1. б. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.

6.2. There is no decision on this yet. Record it as an open question for the product owner, with what you saw, and go on.

6.3. б. If the connection drops while a product is being added, the system must complete the action. An interrupted add must be completed also after a reload or on the next visit.

6.4. а. A cart line holds at most 999. A quantity outside the allowed range is refused with a clear message and the line does not change.

6.5. б. After a sign-out in another tab the person must not get an answer of success with the book in a guest cart: the application must ask the user to sign in.

6.6. а. When the cart or the wishlist did not load, the page says so and does not call it empty.

7. Yes, the list is right, together with the answers to question 6. Yes, go on.

## 3. 9. Вопрос: как вы оцениваете каждый из пяти случаев? 9.1. При входе в аккаунте уже лежит книга (в гостевой корзине её не было), а остаток стал меньше количества в этой строке. 9.2. На экране шириной 375 px сообщение об успешном добавлении примерно 2,7 секунды закрывает кнопку Cart и значок с количеством. 9.3. Гость нажал Proceed to Checkout, попал на вход, вместо входа зарегистрировался и вошёл: открылся каталог, а не оформление заказа. 9.4. Страница корзины открыта, а строку удалили в другой вкладке. Remove и изменение количества отвечают ошибкой, но строка, сумма и значок остаются до перезагрузки. 9.5. При медленной сети двойной клик по «Move to cart» в списке желаний кладёт в корзину 2 копии и показывает два сообщения об успехе.
who answered: operator

9.1. б. This holds for every line of the cart, not only for the books that came from the guest cart. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity. If such a line is not lowered at sign-in, that is not a bug by itself, as long as no order is made and checkout shows clearly which book is short and how many are left.

9.2. б. A notice must not hide the Cart link and its counter, on a phone screen too. A bug of low severity.

9.3. б. A guest who was on the way to checkout comes back to checkout after signing in, also when they had to register first. A bug of low severity.

9.4. б. Another tab that was already open may show the old number until it is reloaded. But when the shopper changes or removes a line there and gets an error because the cart has changed, the page must then show the cart as it is now. A bug of low severity.

9.5. а. "Move to cart" is an ordinary add of one copy, after which the book leaves the wishlist. So one saved book moves once, as one copy, even when the button is pressed twice.

## 4. 10, seven open questions: 10.1. Пока открыта страница оформления, изменили корзину или цену: показано $15.79, списано $75.60 (или $106.92) без предупреждения. Ни один источник не говорит, что должно происходить. 10.2. Два запроса на заказ, отправленные в один момент, оба оплачиваются: две оплаты за одну корзину. Письменного правила нет. 10.3. Если перенос гостевой корзины при входе не удался, пишется только «Successfully logged in!»; после отказа при оформлении сумма заказа так и остаётся «загружающейся». Это принято мной за баги (BUG-13, BUG-17). 10.4. Если добавить книгу со страницы книги с клавиатуры, фокус уходит на страницу, а не остаётся на кнопке. 10.5. При ошибке сервера покупатель видит английский технический текст «Internal server error». 10.6. На -1 в поле количества корзина пишет «Valid quantity is required», строка не меняется; мой тест требует, чтобы сообщение называло допустимые значения. 10.7. Продукт не сообщает версию; в отчёте указан Next.js buildId R5pFJta7nSTbqx8noF4sT со страницы.
who answered: HER WORD where the answer repeats these files of the answers table: guest-merge-failed.md; the rest: operator

10.1. а. The shopper must see the sum that will be charged: when the price or the cart changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.

10.2. а. One cart makes one order: stock is taken once and payment is taken once.

10.3. а, both are bugs. BUG-13: If merging the guest cart at sign-in fails, the user must be told so in words. BUG-17: After a refusal at checkout the page must show the sum of the order again or say that it could not be loaded; it must not stay loading.

10.4. б. After a book is added from the keyboard, the focus must stay where the shopper was, so that they can go on from the same place. A bug of low severity.

10.5. б. When the server fails, the shopper must be told in plain words that the action did not succeed. A technical text is not such a message. A bug of low severity.

10.6. а. A quantity outside the allowed range is refused with a clear message and the line does not change. For -1 in the cart, a message that a valid quantity is required is clear enough. Naming the allowed values would be better, but its absence is not a bug by itself.

10.7. а. The project has no name of its own for the build: call it what the application itself answers.
