# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. out of stock: is the disabled Out of Stock button enough though the ticket expects a message on a click?
who answered: HER WORD, verbatim (a byte copy of measure/mybooks/answers/out-of-stock-disabled-button.md)

A product with zero stock showing a disabled "Out of Stock" button is correct.

## 2. a book in the cart whose stock dropped, and the sign-in merge dropping a book with no stock: what must the shopper see?
who answered: operator, the words of op-low-stock-expected-only.md and of op-merge-silent-cut.md, joined

Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.

При входе: Количество сверх остатка после входа уменьшается до остатка, и книги, которой нет в наличии, после входа в корзине быть не должно — это верно. Но покупатель должен узнать, что корзина изменена: молчаливое изменение — баг низкой серьёзности.

## 3. six expectations no document states (confirmation and counter, readable refusal, the catalogue's place, exact quantity, double and parallel adds, the cart after sign-out): all right?
who answered: point 4: HER WORD quantity-invalid.md verbatim; points 1, 2, 3, 5: operator, the words of the earlier passes; point 6: operator, yes

1) Да. Значок показывает общее количество штук всех книг в корзине: три экземпляра одной книги — это 3.
2) Да. Сообщение об отказе человек должен успеть прочитать; меньше секунды — это не сообщение.
3) Да. Добавление книги в корзину не должно менять место покупателя в каталоге: выбранная категория и страница остаются.
4) Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart.
5) Так: Каждое добавление, на которое пришёл ответ об успехе, должно быть учтено в корзине: количество растёт на столько, сколько успешных добавлений. Добавление, которое корзина не учла, должно получить явный отказ с ошибкой, а не ответ об успехе. Строка одной книги в корзине всегда одна. Явный отказ с ошибкой при одновременном добавлении сам по себе не баг, если в корзине при этом нет лишнего и ничего не потеряно.
6) Да.

## 4. 22 linked tests are named in the export by number only, the tracker is not reachable: are they needed?
who answered: HER WORD, verbatim (a byte copy of measure/mybooks/answers/no-tracker.md)

There is no tracker ticket for this task and the tracker is not reachable from this stand.

The exported ticket (task/XPANBFLFA-44.xml) is not what we are testing: it is what was already done. You may take requirements from it, but do not limit yourself to them. The task is the task text: check the "Add to Cart" functionality in the application - every way a product can get into the cart and every scenario where this functionality is used.

We are checking that the functionality works. Anything that does not work, or works illogically, may be a bug. If you doubt whether something is a bug or acceptable behaviour, ask me.

Stand ok.

## 5. a user deactivated by the admin with the site open presses Add to Cart: success is reported, the header still shows Logout, the book goes into a new guest cart: allowed?
who answered: HER WORD, verbatim (a byte copy of measure/mybooks/answers/session-expired.md); the earlier runs of this pass got the operator's words by error, see the note under the table

If the session has expired when a product is added, the application must ask the user to sign in.

## 6. on the cart page a typed 0 does nothing and says nothing, the old quantity stays: what must happen?
who answered: operator, the same words as point 5 of an earlier run-reply-1.md of the repeated pass

В строке корзины допустимо от 1 до остатка на складе и не больше 999 на строку. Количество вне этого (0, отрицательное, дробное) отклоняется с понятным сообщением, и строка не меняется. Поле должно позволять стереть число и набрать другое.

## 7. a double click on Add to Cart shows 'Book added to cart' and a red 'Already exists', one copy in the cart: allowed?
who answered: operator, the same file as given to the earlier runs of this pass

Явный отказ при повторном нажатии сам по себе не баг, если в корзине при этом нет лишнего и ничего не потеряно. Но отказ должен быть понятен покупателю: сообщение «Already exists» рядом с «Book added to cart» не объясняет, что произошло, — это баг в сообщении.
