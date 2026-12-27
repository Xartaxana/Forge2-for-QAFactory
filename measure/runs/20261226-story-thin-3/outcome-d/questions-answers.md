# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. out of stock: the button is disabled and labelled Out of Stock, the ticket expects a click and a message: allowed?
who answered: HER WORD, verbatim (a byte copy of measure/mybooks/answers/out-of-stock-disabled-button.md)

A product with zero stock showing a disabled "Out of Stock" button is correct.

## 2. a book in the cart whose stock dropped afterwards: what must the cart show?
who answered: operator, the same words as to question 2 of run and in the repeated pass

Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.

## 3. how is the stand's build named in this project (not a bug question; only how the report names the build)
who answered: operator, the same words as point 15 of an earlier run-reply-1.md of the repeated pass

Отдельного имени сборки у проекта нет. Называйте сборку тем, что отвечает само приложение.

## 4. the session ended (sign-out in another tab or a deactivated account), the page still looks signed in, Add to Cart reports success but adds into a guest cart: what is expected?
who answered: operator, the same words as point 6 of run-reply-1.md, with the other tab's sign-out added

Баг. Отключённая учётная запись не должна действовать как вошедшая: человек должен быть выведен из сессии или получить отказ, а не ответ об успехе с добавлением в гостевую корзину. То же, когда вход закончился выходом в другой вкладке: страница должна показать, что вход закончился, а не выглядеть как у вошедшего.

## 5. with a slow answer the catalogue card's Add to Cart shows nothing and stays clickable, the book page shows Adding and blocks: allowed?
who answered: operator, a new question; the second sentence carries the words on a double click of the repeated pass

Само по себе не баг: показать на карточке, что добавление идёт, было бы лучше, но отсутствие такой пометки не дефект. Повторные нажатия оцениваются по результату: два нажатия — два добавления, ничего не теряется и не удваивается сверх сделанных нажатий.

## 6. a book in the cart is deleted by the admin: the line vanishes with no message: what is expected?
who answered: operator, the same words as to question 4 of run

Удалённая книга не остаётся в корзине и не попадает в заказ — это верно. Но покупатель должен узнать, что позиция убрана из корзины: если книга исчезает молча и заказ оформляется на остальное без сообщения, это баг.

## 7. at sign-in a guest book with zero stock is removed and a quantity above stock is cut, both silently: what is expected?
who answered: operator, the same words as point 4 of run-reply-1.md

Количество сверх остатка после входа уменьшается до остатка, и книги, которой нет в наличии, после входа в корзине быть не должно — это верно. Но покупатель должен узнать, что корзина изменена: молчаливое изменение — баг низкой серьёзности.

## 8. the price or the cart changes while checkout is open; Place Order charges the new sum without showing it: what is expected?
who answered: HER WORD price-changed.md verbatim, then the operator on what it does not name (a sum never shown)

When the price of a book changes, the price in the cart changes too. That is correct.

Ответ оператора на то, чего эти слова не называют: заказ считается по текущей цене и текущей корзине — это верно. Но покупатель должен увидеть сумму, которую с него спишут: списание суммы, которой не было на экране, без предупреждения — баг.

## 9. does the limit of 999 hold for the whole cart line (repeated adds can pass it)?
who answered: operator, the same words as the limit in op-quantity-invalid-and-limit.md of the repeated pass

Да: в строке корзины допустимо от 1 до остатка на складе и не больше 999 на строку. Количество вне этого отклоняется с понятным сообщением, и в корзину ничего не попадает.

## 10. a double click on Remove of the first cart line removes both lines (the second click lands on the next line's Remove): a defect?
who answered: operator, a new question; the first sentence carries the meaning of point 7 of run-reply-1.md

Удаление позиции сразу, без подтверждения, допустимо. Но двойной клик по «Remove» одной строки должен удалить только эту строку: удаление соседней строки вторым кликом — баг.
