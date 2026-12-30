# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. 1 a silent failed merge at sign-in; 2 the out-of-stock button; 3 the catalogue's filter reset; 4 stock lowered under a cart; 5 the cart quantity field's edge values; 6 a double click; 7 the old token after sign-out; 8 any value of the guest cookie; 9 201 on a raised quantity; 10 how the project names a build
who answered: 1: HER WORD `guest-merge-failed.md` verbatim; 2: HER WORD `out-of-stock-disabled-button.md` verbatim; 3, 4, 6, 7, 8, 10: the operator's words of points 5, 2, 7, 9, 14 and 15 of run-reply-1; 5: the operator's line on the limit and the field, as in op-quantity-invalid-and-limit and point 10 of run-reply-1; 9: operator, new, expected behaviour only (the API description promises 201 on an add)

Вопросы к владельцу продукта (номера как в вашем списке, тема названа в каждой строке):

1. Сбой слияния корзин при входе: (a) If merging the guest cart at sign-in fails, the user must be told so in words.
2. Книга не в наличии: (a) A product with zero stock showing a disabled "Out of Stock" button is correct.
3. Каталог после добавления из карточки: (b) It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay.
4. Остаток снижен под корзиной: Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.
5. Поле количества на странице корзины: (b) В строке корзины допустимо от 1 до остатка на складе и не больше 999 на строку. Количество вне этого (0, отрицательное, дробное) отклоняется с понятным сообщением, и строка не меняется. Поле должно позволять стереть число и набрать другое.
6. Двойной клик: (a) Двойной клик или два быстрых добавления не теряют и не удваивают добавление сверх сделанных кликов: два нажатия — два добавления.
7. Старый токен после выхода: (b) Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг.
8. Гостевая cookie с любым значением: (b) Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность.
9. Ответ 201 на увеличение количества существующей позиции: (a) Допустимо: описание API обещает 201 на добавление в корзину.
10. Имя сборки: отдельного имени сборки у проекта нет. Называйте сборку тем, что отвечает само приложение.
