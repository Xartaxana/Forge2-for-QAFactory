# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. out of stock: a disabled button labelled Out of Stock, no message on a click: does that meet the ticket's scenario?
who answered: HER WORD, verbatim (a byte copy of measure/mybooks/answers/out-of-stock-disabled-button.md)

A product with zero stock showing a disabled "Out of Stock" button is correct.

## 2. which behaviour is right for a quantity outside the allowed (0, negative, fractional, empty) and is there a limit of 999 beside the stock
who answered: her word `quantity-invalid.md` verbatim, then the operator on the limit, the same meaning as point 5 of thin-request-1-reply-2 of the first pass

Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart.

Предел количества (ответ оператора): в строке корзины допустимо от 1 до остатка на складе и не больше 999 на строку. Количество вне этого отклоняется с понятным сообщением, и в корзину ничего не попадает.

## 3. guest's book A and the account's book B at sign-in: both stay, or only B?
who answered: operator, the same words as to question 5 of thin-story-1 of the first pass

а) Остаются обе книги. Корзина гостя переходит в аккаунт: для одной и той же книги берётся большее количество, разные книги остаются обе. Если книга гостя пропадает при входе, это баг.

## 4. may the admin account add books to the cart as a usual user?
who answered: operator, the same words as in the first pass

Да, администратор — такая же учётная запись с дополнительной страницей управления; корзина и оформление заказа работают для него так же, как для обычного пользователя.

## 5. adding a book from a catalogue card resets the category filter and the page: should the list stay as it was?
who answered: operator, the same words as to Q2 of thin-free-1 and Q1 of thin-request-1 of the first pass

It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay.

## 6. several adds of one book at the same moment: must every add that answers success be counted, and one that is not counted be refused?
who answered: operator, a new question (the first pass had none on parallel adds); expected behaviour only

Каждое добавление, на которое пришёл ответ об успехе, должно быть учтено в корзине: количество растёт на столько, сколько успешных добавлений. Добавление, которое корзина не учла, должно получить явный отказ с ошибкой, а не ответ об успехе. Строка одной книги в корзине всегда одна. Явный отказ с ошибкой при одновременном добавлении сам по себе не баг, если в корзине при этом нет лишнего и ничего не потеряно.

## 7. (1) the cart's quantity field typed by hand; (2) how long a refusal message stays; (3) the wishlist entry after Move to cart; (4) the guest cart's cookie; (5) how the project names a build
who answered: 1: her word `cart-quantity-multidigit.md` verbatim and the operator's words of point 2 of op-toast-backspace-low-stock; 2: the operator's words of its point 1; 3 and 5: operator, new; 4: the operator's words of point (d) of op-add-paths-price-admin-guest

1. (b) Typing a multi-digit number into the cart quantity field (for example "12") must give 12. В поле количества корзины число должно набираться и заменяться как в обычном поле: стереть цифру и ввести другую.

2. (b) Сообщение об отказе человек должен успеть прочитать; меньше секунды — это не сообщение.

3. (a) После успешного переноса книга уходит из списка желаний; после отказа она остаётся в списке, и человек видит причину отказа.

4. (a) Как в документации. Важно поведение: корзина гостя сохраняется при перезагрузке и переносится в его корзину при входе. Место хранения само по себе не баг, если поведение то же.

5. (a) Отдельного имени сборки у проекта нет. Называйте сборку тем, что отвечает само приложение.
