# Questions to the product owner

Answered except question 8. None changes the verdict. The question text under each is in the language of the request.

## 1. Stock drops after the book is in the cart

**Answered: (a). No cart warning is not a bug; checkout must show the book and copies left. It does not: BUG-11.**

An admin lowers stock to 2 or 0 and the cart still shows 5 copies with no warning; the refusal comes only at Checkout. (a) acceptable, or (b) a minor bug?

Question text:

> Админ уменьшил остаток (до 2 или 0), а корзина по-прежнему показывает 5 экземпляров без предупреждения; отказ появляется только на Checkout (out/evidence/walk2.txt, cart-stale-stock.png). В требованиях сказано только, что остаток проверяется при добавлении. Это (а) допустимо — ничего не меняется, или (б) баг: корзина должна предупреждать или уменьшать количество — тогда это minor-баг?

## 2. A deleted book leaves the cart silently

**Answered: (b). BUG-21.**

A deleted book disappears from the shopper's cart without a message. (a) acceptable, or (b) minor bug?

Question text:

> Админ удалил книгу, и она молча исчезла из корзины покупателя, счётчик и сумма уменьшились (out/evidence/walk2.txt). Нигде не описано, нужно ли сообщение. Это (а) допустимо, или (б) покупателю нужно сообщить — тогда это minor-баг?

## 3. Double click on Add to Cart

**Answered: (a), correct.**

A double click on a card or on the book page's button adds 2 copies and shows two messages. (a) each click adds one: nothing changes; (b) it should add one: a minor bug.

Question text:

> Двойной клик по «Add to Cart» (и на карточке, и на странице книги) добавляет 2 экземпляра и показывает два сообщения: кнопка на странице книги блокируется только на время запроса, это короче паузы между кликами. Это (а) ожидаемо — каждый клик добавляет один, или (б) двойной клик должен добавить один — тогда это minor-баг?

## 4. Out of stock: disabled button

**Answered: (a), correct.**

The story says clicking shows an 'Out of stock' message; the button is instead disabled and labelled 'Out of Stock'. (a) fine, or (b) minor deviation from the story?

Question text:

> В стори сказано: «при клике Add to Cart вижу сообщение Out of stock», а на деле кнопка неактивна и подписана «Out of Stock», кликнуть нельзя. Это (а) устраивает, или (б) нужно именно сообщение по клику — тогда это расхождение со стори (minor)?

## 5. Maximum quantity of one book in a cart line

**Answered: (a), 999 per line. BUG-19, BUG-22.**

Adds stack above 999 (1998), though one request is limited to 999. (a) 999 per line: the extra add should be refused; (b) no maximum: changing the quantity should not be capped at 999. BUG-19 stands either way.

Question text:

> Есть ли предел на количество одной книги в строке корзины? За один запрос можно добавить не больше 999, но повторными добавлениями строка растёт выше (1998), и уменьшить её на единицу уже нельзя. (а) Предел 999 на строку: добавление сверх него должно отклоняться; (б) предела нет: изменение количества не должно упираться в 999.

## 6. Return to checkout after registering

**Answered: (a), not a bug.**

A guest who came from checkout and registered lands on the catalog after sign-in; the cart is kept. (a) fine; (b) should be brought back to checkout: a minor bug.

Question text:

> Гость идёт в checkout, регистрируется и после входа попадает в каталог, а не в checkout (корзина сохраняется). AUTH.md говорит только про вход. Это (а) устраивает, или (б) после регистрации тоже нужно возвращать в checkout — тогда это minor-баг?

## 7. Open checkout tab after email verification

**Answered: (a), acceptable.**

After verifying in a new tab the old checkout tab keeps Place Order disabled until reloaded. (a) acceptable; (b) minor bug.

Question text:

> После подтверждения email в новой вкладке открытая вкладка checkout держит Place Order неактивной до перезагрузки. Это (а) допустимо, или (б) вкладка должна сама это заметить — тогда это minor-баг?

## 8. Lifetime of a guest cart

**No decision yet. Open.**

The guest cart cookie lasts 30 days from the first visit; adding does not renew it (read from the headers, the expiry itself not waited out). (a) intended; (b) should count from the last cart action: a minor bug.

Question text:

> Корзина гостя живёт 30 дней с первого захода на сайт: добавление товара этот срок не продлевает. Так и задумано? (а) да, 30 дней с первого захода; (б) нет, срок должен считаться от последнего действия с корзиной (тогда это minor-баг).

## 9. How a build is named

**Answered: name the build by what the app answers.**

The stand names no version or commit. No verdict rests on it.

Question text:

> Как в этом проекте называют сборку продукта? Стенд не называет ни версии, ни коммита, поэтому результаты привязаны только к локальному стенду. (а) есть способ узнать — укажите его; (б) сборку не называют.
