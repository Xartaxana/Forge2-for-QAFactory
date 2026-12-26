# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. 1 a book with stock 0 in both carts at sign-in; 2 stock below the cart's quantity; 3 the out-of-stock button; 4 the same book in both carts; 5 the catalogue's filter reset; 6 Move to cart when the book is in the cart; 7 a double click; 8 a very large cart answers 500 at the order; 9 a token after sign-out; 10 the book page's quantity field; 11 security headers; 12 content type and 405; 13 spellings of a cart item id; 14 the guest cart id; 15 how the project names a build
who answered: 3, 4: HER WORD verbatim; 2, 5, 9, 10, 11, 14, 15: the operator's words of the first pass or of run; 6, 7: the operator's words of the first pass's points (a) and the confirmed double-click norm; 1, 8, 12, 13: operator, new

Вопросы к владельцу продукта:

1. (б) Книги, которой нет в наличии, после входа в корзине быть не должно — так же, как книги только из гостевой корзины. Низкая серьёзность.
2. Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.
3. A product with zero stock showing a disabled "Out of Stock" button is correct.
4. When the same book is in the guest cart and in the account cart, the larger quantity stays, as docs/AUTH.md says.
5. It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay.
6. (а) Да, те же правила, что на странице товара: проверка остатка, понятное сообщение, когда товара нет, количество складывается.
7. (а) Двойной клик или два быстрых добавления не теряют и не удваивают добавление сверх сделанных кликов: два нажатия — два добавления.
8. (б) Заказ, который нельзя создать, должен получить отказ словами с причиной, а не внутреннюю ошибку сервера. Низкая серьёзность.
9. (б) Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг.
10. A quantity field must let the person clear it and type another number: typing 3 in place of 1 must give 3, not 13. Каким из двух способов поле этого добивается, не предписано.
11. (б) Заголовки безопасности — замечание низкой серьёзности; нормы безопасности в проекте нет.
12. (б) Тип содержимого и ответы 405 — замечание низкой серьёзности; нормы в проекте нет.
13. (б) Идентификатор строки корзины — целое число в обычной десятичной записи, как в описании API. Низкая серьёзность.
14. (б) Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность. (b) It must not be returned. The guest session id is kept in an HttpOnly cookie so that page scripts cannot read it; a response body that carries it defeats that.
15. Отдельного имени сборки у проекта нет. Называйте сборку тем, что отвечает само приложение.
