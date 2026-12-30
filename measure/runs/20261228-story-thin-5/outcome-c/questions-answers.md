# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. 1. Как должна выглядеть попытка добавить книгу, которой нет в наличии? 2. Что должно происходить с каталогом после «Add to Cart» на карточке книги?
who answered: HER WORD where the answer repeats these files of the answers table: out-of-stock-disabled-button.md, quantity-invalid.md; the rest: operator

1. a. A product with zero stock showing a disabled "Out of Stock" button is correct.

2. a. Adding a book does not change the shopper's place in the catalogue: the category and the page stay.

3. Yes, this is what the task is about, with one correction to  and . Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart. For these entries a visible correction to another quantity is not enough.

## 2. 5. Три места про корзину, где я не знаю, как должно быть. Как должно быть в каждом из трёх случаев? 5.1. В API сказано: за один запрос можно добавить не больше 999 копий. А может ли строка корзины стать больше 999 повторными добавлениями, если на складе столько есть? 5.2. Книга уже в корзине, а потом на складе её стало меньше, чем выбрано, или ноль. Что должна показывать страница корзины? 5.3. Администратор удалил книгу, которая лежит в корзине покупателя. (Судя по коду, на стенде ещё не проверялось, строка просто исчезает.)
who answered: HER WORD where the answer repeats these files of the answers table: network-lost.md; the rest: operator

5. 1b 2b 3b.

1b. A cart line holds at most 999. A quantity outside the allowed range is refused with a clear message and the line does not change.

2b. No order is made when there is not enough stock: that is correct. The person must see clearly which book is short and how many are left. A warning already in the cart would be better, but its absence is not a bug by itself when checkout shows the reason clearly.

3b. A deleted book may leave the cart, but the shopper must be told which one.

6. Yes, the list is right, with one correction to . If the connection drops while a product is being added, the system must complete the action. So where  aborts the connection during the add, an error message with the cart left unchanged is not the expected result. The rest of  stays as it is.

## 3. Above 7, two things to check:  has two details of mine that you didn't state. The connection is cut both before the request reaches the server and after the server has received it. The add then gets up to 30 seconds to complete without pressing again. One more question, which doesn't block testing. At sign-in, the cart merge may lower a quantity to match stock, or leave out a sold-out book. Should the shopper be told? (a) yes (b) no (c) later.
who answered: HER WORD where the answer repeats these files of the answers table: network-lost.md; the rest: operator

: both details are fine as you describe them.

The cart merge at sign-in: a. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.

7. Yes, go on.

## 4. 9. Четыре места, где непонятно, баг это или допустимое поведение. Что из этого баг? 9.1. При входе перенос гостевой корзины не удался (сервер ответил ошибкой, ошибка вызвана при проверке). Покупатель видит только «Successfully logged in!», корзина пустая, о книгах ничего не сказано. 9.2. Корзина открыта в двух вкладках, строку удалили в первой. Во второй она остаётся вместе с суммой; «Remove» или смена количества отвечают ошибкой, а список не обновляется до перезагрузки страницы. 9.3. Книгу добавили с клавиатуры (Enter на кнопке на странице книги): фокус уходит с кнопки в начало страницы, и клавишами надо идти заново. 9.4. На узком экране (390 px) сообщение «Book added to cart» ложится поверх шапки и, пока видно, закрывает счётчик корзины; оно само пропадает, его можно закрыть.
who answered: HER WORD where the answer repeats these files of the answers table: guest-merge-failed.md; the rest: operator

9. 1a 2a 3a 4a.

1a. If merging the guest cart at sign-in fails, the user must be told so in words.

2a. Another tab that was already open may show the old number until it is reloaded. But when the shopper changes or removes a line there and gets an error because the cart has changed, the page must then show the cart as it is now. A bug of low severity.

3a. After a book is added from the keyboard, the focus must stay where the shopper was, so that they can go on from the same place.

4a. A notice must not hide the Cart link and its counter, on a phone screen too. A bug of low severity.

## 5. 10, five product questions: 1. BUG-18: при открытом оформлении заказа во второй вкладке добавили книгу — сумма на странице не изменилась, а заказ оформился на большую. (a) Это баг: остаётся в отчёте как major. (b) Списывать по корзине на момент нажатия допустимо. 2. Двойной клик с обычной паузой по «Add to Cart» на карточке каталога кладёт 2 копии с двумя сообщениями. (a) Правильно: два нажатия — две копии, ничего не меняется. (b) Должна добавиться одна. 3. Если запрос данных одной книги на странице корзины отвечает ошибкой (вызвана при проверке), вся страница превращается в «Something went wrong» с «Try again». (a) Допустимо. (b) Баг: остальные строки должны оставаться доступными. 4. BUG-17: если корзина не загрузилась (ошибка вызвана при проверке), страница пишет «Your cart is empty» и показывает проходящее сообщение об ошибке. (a) Баг, как заведён. (b) Допустимо: баг снимается. 5. Как называть сборку в отчётах? (a) Этим идентификатором. (b) Иначе (версия, коммит) — напишите чем и где это читать.
who answered: operator

1a 2a 3a 4a 5a.

1a. The shopper must see the sum that will be charged: when the price or the cart changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.

2a. Two clicks are two adds; nothing is lost and nothing is added beyond the clicks made.

3a. When a part of the cart's data did not load, the page may show an error with a way to try again in place of the whole cart: the shopper is told, and the cart is not called empty. Keeping the other lines available would be better, but its absence is not a bug by itself.

4a. When the cart or the wishlist did not load, the page says so and does not call it empty.

5a. The project has no name of its own for the build: call it what the application itself answers.

## 6. Beside it, one point to confirm (BUG-19): On a slow connection, pressing the wishlist's "Move to cart" twice adds 2 copies of one saved book. I kept it as a bug, because a move should be one copy. Does "two clicks are two adds" apply here too? (a) No: it stays a bug. (b) Yes: BUG-19 is withdrawn, and the verdict is still "not ready".
who answered: operator

BUG-19: a. "Move to cart" is an ordinary add of one copy, after which the book leaves the wishlist. So one saved book moves once, as one copy, even when the button is pressed twice. "Two clicks are two adds" is about "Add to Cart" and does not apply here.
