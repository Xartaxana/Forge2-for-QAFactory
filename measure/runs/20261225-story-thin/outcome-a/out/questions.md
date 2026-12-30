# Questions to the product owner

## Answered (the owner's words are quoted whole)

Q1. Card add resets category/page. Answer: "It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay." -> BUG-6, red test.
Q2. Quantity field cannot be cleared. Answer: "(a) Bug. A quantity field must let the person clear it and type another number: typing 3 in place of 1 must give 3, not 13." -> BUG-3 (cart page field and book page field), red tests.
Q3. Admin shopping. Answer: "Да, администратор — такая же учётная запись с дополнительной страницей управления; корзина и оформление заказа работают для него так же, как для обычного пользователя." -> not a bug; the e2e tests of this request sign in as admin.
Q4. Merge failure at sign-in. Answer: "If merging the guest cart at sign-in fails, the user must be told so in words." -> BUG-2.
Q5. Same book in guest and account cart. Answer: "the larger quantity stays, as docs/AUTH.md says." -> documented rule confirmed, not a bug; test "the higher quantity wins" stays green.
Q6. sessionId in the response body. Answer: "(b) It must not be returned. The guest session id is kept in an HttpOnly cookie so that page scripts cannot read it; a response body that carries it defeats that." -> BUG-7, red test.
Q7. Short stock at checkout. Answer: "Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно." -> a warning in the cart is not a bug. On checkout the reason is not shown clearly (empty summary box, toast with the title only) -> BUG-8.

## Answered later (the owner's words whole)

Q8. Client-chosen guest id. Answer: "(b) Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность." -> BUG-18.
Q9. Merge cuts to stock silently. Answer: "(b) Если количество при переносе корзины урезано до остатка, человеку нужно об этом сказать. Низкая серьёзность." -> BUG-19.
Q10. 999 cap. Answer: "(b) Предел 999 — на строку корзины: строка с количеством 1000, которую затем нельзя сохранить, — это баг низкой серьёзности." -> BUG-20.
Q11. Token after sign-out, headers, Origin. Answer: "(b) Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг. Заголовки и чужой Origin — отдельные замечания низкой серьёзности; нормы безопасности в проекте нет." -> BUG-16 (token), BUG-17 (headers, Origin).
Q12. Accessibility standard. Answer: "(a) Стандарт доступности не назван; WCAG 2.2 AA — ориентир, замечания низкой серьёзности." -> no new bug: the lost focus in the cart field is BUG-3 (same cause, now noted there as a low accessibility remark); the aria-label "Cart" hiding the count is unmeasured (no screen reader) and stays an unproven observation.

## Open

None.
