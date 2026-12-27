# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. 1 stock lowered under a cart; 2 a book deleted by the admin leaves the cart silently; 3 a double click adds two; 4 the out-of-stock button; 5 the limit of a line; 6 no return to checkout after registration; 7 the checkout tab after the e-mail is confirmed in another tab; 8 the guest cart's 30 days from the first visit; 9 the build's name
who answered: 1 operator, the words of op-low-stock-expected-only.md; 2 operator, op-deleted-book-in-cart.md; 3 operator, the words of point 6 of an earlier run-reply-1.md; 4 HER WORD, out-of-stock-disabled-button.md verbatim; 5 operator, op-line-limit-999.md; 6 operator, new: not a bug, a wish (the documents promise the return after sign-in only); 7 operator, new: acceptable (the class of the badge in a second tab, point 2 of an earlier run-reply-1.md); 8 HER TEXT for a place with no word of hers, no-decision-yet.md verbatim; 9 operator, op-build-name.md

Вопросы к владельцу продукта (номера как в вашем списке, тема названа в каждой строке):

1. Остаток снижен под корзиной: (а) Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.
2. Удалённая книга в корзине: (б) Удалённая книга не остаётся в корзине и не попадает в заказ — это верно. Но покупатель должен узнать, что позиция убрана из корзины: если книга исчезает молча и заказ оформляется на остальное без сообщения, это баг.
3. Двойной клик: (а) Двойной клик или два быстрых добавления не теряют и не удваивают добавление сверх сделанных кликов: два нажатия — два добавления.
4. Книга не в наличии: (а) A product with zero stock showing a disabled "Out of Stock" button is correct.
5. Предел количества в строке: (а) Да: в строке корзины допустимо от 1 до остатка на складе и не больше 999 на строку. Количество вне этого отклоняется с понятным сообщением, и в корзину ничего не попадает.
6. Возврат в оформление после регистрации: (а) Корзина сохраняется — это верно и это главное. Возврат в оформление заказа документация обещает только после входа; после регистрации его отсутствие не баг, а пожелание.
7. Вкладка оформления после подтверждения почты: (а) Допустимо: вкладка узнаёт о подтверждении, когда загружается заново; неактивная кнопка до перезагрузки сама по себе не баг.
8. Срок жизни гостевой корзины: There is no decision on this yet. Record it as an open question for the product owner, with what you saw, and go on.
9. Имя сборки: (б) Отдельного имени сборки у проекта нет. Называйте сборку тем, что отвечает само приложение.
