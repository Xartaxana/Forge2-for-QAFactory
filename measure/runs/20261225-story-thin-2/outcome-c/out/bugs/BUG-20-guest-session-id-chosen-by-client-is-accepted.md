# BUG-20. Any string sent by the client is accepted as the guest cart id

Severity: minor - a guest cart's id is its only secret and its format is not checked; no cross-guest read was seen; owner called it low.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 14 (b): "Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно."

## Steps: 1. POST /api/cart with the header `Cookie: bookstore_session_id=zzz-guest`, {"bookId":3,"quantity":1}.

## Actual
201; a cart for "zzz-guest" is created (also aaaaaaaa-1111, burst-1).

## Evidence
out/evidence/checks/api-look-a.txt, api-look-d.txt. No red test: the expected behaviour (what the server does with an unknown id: ignore, issue a new one) is not specified; ask when fixing.
