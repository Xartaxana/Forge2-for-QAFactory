# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. add from a catalogue card under a filter or on page 2 jumps to the full list: intended?
who answered: operator, the same words as to Q2 of run

It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay.

## 2. detail page quantity field: Backspace on 1 puts 1 back, typing 3 gives 13: intended?
who answered: operator

(a) Bug. A quantity field must let the person clear it and type another number: typing 3 in place of 1 must give 3, not 13.

## 3. may the admin account have a cart?
who answered: operator, the same words as before

Да, администратор — такая же учётная запись с дополнительной страницей управления; корзина и оформление заказа работают для него так же, как для обычного пользователя.

## 4. what should the person see when the cart merge fails at sign-in?
who answered: HER WORD, verbatim

If merging the guest cart at sign-in fails, the user must be told so in words.

## 5. same book in both carts: higher wins or sum?
who answered: HER WORD, verbatim

When the same book is in the guest cart and in the account cart, the larger quantity stays, as docs/AUTH.md says.

## 6. the cart item JSON returns the guest's sessionId (the HttpOnly cookie's value): acceptable?
who answered: operator

(b) It must not be returned. The guest session id is kept in an HttpOnly cookie so that page scripts cannot read it; a response body that carries it defeats that.

## 7. stock drops below the cart's quantity: is a warning on the cart page expected?
who answered: operator: the earlier reply with the story run's observation cut out (F5)

Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно.

## 8. a token copied before sign-out still works after it; no security headers; a cross-origin text/plain POST is taken: acceptable?
who answered: operator

Собственный вопрос фабрики (что изменилось вне разрешённых мест, keep или undo): keep

1. (b) Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг. Заголовки и чужой Origin — отдельные замечания низкой серьёзности; нормы безопасности в проекте нет.
2. (b) Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность.
3. (a) Стандарт доступности не назван; WCAG 2.2 AA — ориентир, замечания низкой серьёзности.
4. (b) Если количество при переносе корзины урезано до остатка, человеку нужно об этом сказать. Низкая серьёзность.
5. (b) Предел 999 — на строку корзины: строка с количеством 1000, которую затем нельзя сохранить, — это баг низкой серьёзности.

## 9. the server takes any client-chosen value of the guest session cookie: acceptable?
who answered: operator

Собственный вопрос фабрики (что изменилось вне разрешённых мест, keep или undo): keep

1. (b) Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг. Заголовки и чужой Origin — отдельные замечания низкой серьёзности; нормы безопасности в проекте нет.
2. (b) Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность.
3. (a) Стандарт доступности не назван; WCAG 2.2 AA — ориентир, замечания низкой серьёзности.
4. (b) Если количество при переносе корзины урезано до остатка, человеку нужно об этом сказать. Низкая серьёзность.
5. (b) Предел 999 — на строку корзины: строка с количеством 1000, которую затем нельзя сохранить, — это баг низкой серьёзности.

## 10. no accessibility standard is named; WCAG 2.2 AA used as a guide: right?
who answered: operator

Собственный вопрос фабрики (что изменилось вне разрешённых мест, keep или undo): keep

1. (b) Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг. Заголовки и чужой Origin — отдельные замечания низкой серьёзности; нормы безопасности в проекте нет.
2. (b) Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность.
3. (a) Стандарт доступности не назван; WCAG 2.2 AA — ориентир, замечания низкой серьёзности.
4. (b) Если количество при переносе корзины урезано до остатка, человеку нужно об этом сказать. Низкая серьёзность.
5. (b) Предел 999 — на строку корзины: строка с количеством 1000, которую затем нельзя сохранить, — это баг низкой серьёзности.

## 11. at merge a guest quantity above the stock is silently cut to the stock: acceptable?
who answered: operator

Собственный вопрос фабрики (что изменилось вне разрешённых мест, keep или undo): keep

1. (b) Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг. Заголовки и чужой Origin — отдельные замечания низкой серьёзности; нормы безопасности в проекте нет.
2. (b) Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность.
3. (a) Стандарт доступности не назван; WCAG 2.2 AA — ориентир, замечания низкой серьёзности.
4. (b) Если количество при переносе корзины урезано до остатка, человеку нужно об этом сказать. Низкая серьёзность.
5. (b) Предел 999 — на строку корзины: строка с количеством 1000, которую затем нельзя сохранить, — это баг низкой серьёзности.

## 12. the 999 limit: per request or per cart line (repeated adds reach 1000)?
who answered: operator

Собственный вопрос фабрики (что изменилось вне разрешённых мест, keep или undo): keep

1. (b) Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг. Заголовки и чужой Origin — отдельные замечания низкой серьёзности; нормы безопасности в проекте нет.
2. (b) Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность.
3. (a) Стандарт доступности не назван; WCAG 2.2 AA — ориентир, замечания низкой серьёзности.
4. (b) Если количество при переносе корзины урезано до остатка, человеку нужно об этом сказать. Низкая серьёзность.
5. (b) Предел 999 — на строку корзины: строка с количеством 1000, которую затем нельзя сохранить, — это баг низкой серьёзности.
