# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. out of stock: a disabled button labelled Out of Stock, no message on a click: intended, or must the button answer a click with the message?
who answered: HER WORD, verbatim (a byte copy of measure/mybooks/answers/out-of-stock-disabled-button.md)

A product with zero stock showing a disabled "Out of Stock" button is correct.

## 2. which price has a book already in the cart after the admin changes its price
who answered: HER WORD, verbatim (a byte copy of measure/mybooks/answers/price-changed.md)

When the price of a book changes, the price in the cart changes too. That is correct.

## 3. guest's books that the account's cart does not hold, at sign-in with a non-empty account cart: added or dropped?
who answered: operator, the same words as to question 3 of run

а) Остаются обе книги. Корзина гостя переходит в аккаунт: для одной и той же книги берётся большее количество, разные книги остаются обе. Если книга гостя пропадает при входе, это баг.

## 4. adding a book from a catalogue card resets the category filter and the page: intended?
who answered: operator, the same words as to question 5 of run

It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay.

## 5. four derived norms: parallel adds never pass the stock nor make two lines; a cart is seen by its owner only; a failed add is not shown as success; a failed Move to cart leaves the book in the wishlist
who answered: operator, the same words as to the norms question of the first pass

1. (a) Подтверждаю все четыре.

## 6. quantity 0, empty, negative or fractional on the book page: replaced by 1 silently, or refused with a message?
who answered: her word quantity-invalid.md verbatim, then the operator's line on the limit; the same file as to question 2 of run

Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart.

Предел количества (ответ оператора): в строке корзины допустимо от 1 до остатка на складе и не больше 999 на строку. Количество вне этого отклоняется с понятным сообщением, и в корзину ничего не попадает.

## 7. the cart holds more copies than the stock after the admin lowered it: is the refusal at the order's quote enough, or must the cart warn?
who answered: operator, the same words as in the first pass and to question 2 of run

Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.

## 8. what the cart badge counts: all copies, or the lines
who answered: operator, new (read in the unseeded product's own code: the badge sums the quantities)

1. Значок показывает общее количество штук всех книг в корзине: три экземпляра одной книги — это 3.

## 9. Move to cart for a book already in the cart: one more copy by the rules of any add, the book leaves the wishlist
who answered: operator

1. «Move to cart» — это обычное добавление одного экземпляра в корзину по тем же правилам, что и любое добавление (не больше, чем есть на складе), после которого книга уходит из избранного. Если книга уже лежит в корзине, её количество растёт на один.

## 10. (1) how long a stock refusal message stays (0.5 s); (2) the badge in a second tab stays stale until reload; (3) how the project names a build
who answered: 1: the operator's words of point 2 of run-reply-1; 2: operator, new, expected behaviour only (a tab's badge follows its own changes and its reload); 3: the operator's words of point 5 of run-reply-1

1. (b) Сообщение об отказе человек должен успеть прочитать; меньше секунды — это не сообщение.

2. (a) Значок обновляется, когда вкладка сама меняет корзину или загружается заново. Прежнее число во второй вкладке до её перезагрузки допустимо: живого обновления между вкладками от приложения не ждут.

3. Отдельного имени сборки у проекта нет. Называйте сборку тем, что отвечает само приложение.
