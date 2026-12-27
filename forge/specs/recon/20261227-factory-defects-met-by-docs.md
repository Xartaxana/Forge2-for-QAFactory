# Defects and rough edges of the factory met while describing it (27.12.2026)

Met by the builders and critics of the description pass (pull request 323, record L-686DJU) while they read code and ran the program in scratch projects. None is fixed here: factory code and data are another node's zone, and the pages state the behaviour as it is. Each line names who saw it (the journal task of session 1e5c3234) and how (`run` = seen in a scratch project on the package built from this branch's head with main 603f3cf5 merged; `code` = read only). The verdict files are `forge/specs/reviews/20261227-product-docs-pages-<a|b|c|d>-review.md`, their `-rereview.md` twins and `20261227-product-docs-older-pages-review.md`. A fixer checks each again before acting on it: these are observations of one pass, not accepted findings of the program's own review.

Earlier records of the same pass: L-690ERL (a secret in the person's answer is stored unmasked), L-691ERL (eight places where texts or data say more than code).

## Breaks

1. `factory free next` panics, index out of range, in `factory/tools/free/next.go` (needSaid), after `plan.json` is overwritten in the middle of a check so that checker 1 has one page. Seen twice on a copied request (run, builder t-11164ERL).
2. An onboarding whose `onboard.json` is missing or is not JSON ends with `state: done`, writes no mark and records no end in the journal; the next ordinary start is refused as not onboarded, and no dashboard rebuild follows (run, critic t-11168ERL, builder t-11174ERL).
3. Onboarding can be marked done with empty `topics` and no rows (run, builder t-11160ERL).
4. A stop from a chat whose agent host gave no session id records no end for a running request: `journal tickets` still shows it `open` and the dashboard page is not rebuilt. A stop at the closing list of a finished request does record its end (run, critics t-11167ERL and t-11172ERL).
5. A start that fails while its record folder is written leaves its journal row (code, critic t-11167ERL).
6. `journal tickets --ticket` shows `ended` for an unfinished request once its chat starts another (run, builder t-11163ERL).

## Secrets and private data

7. `free said --file` with a token is stored raw in the request's `questions/<n>.answer.md` and `checks/` and reaches the next brief (L-690ERL is this); the install's `.light-factory/.gitignore` does not leave out `free/` or `requests/journal.jsonl`, so a raw secret in a reply, or a mail address typed with `--about`, can be committed (run, builders t-11161ERL and t-11163ERL).
8. A base64 token passes the secret check (run, builder t-11161ERL).
9. The name of the AWS secret access key variable followed by a variable reference is refused, though other names followed by a reference pass (run, critic t-11168ERL).
10. Mail addresses of unusual form are not masked in collected words and findings: a name at a host with no dot, a quoted name, a bracket address; an address with an unusual mark right before the `@`, or with an underscore in the first name after it, stays whole (run, critics t-11170ERL and t-11175ERL, builder t-11169ERL).
11. The pack replaces the user and project names only as whole words: a short name inside a longer word stays, a project named with two letters stays, and only a user name of one or two characters gets a warning; a path reached through a link stays (run, critic t-11170ERL, builder t-11169ERL).
12. Only tracked words files are set aside from the pack; a tracked fault note is packed (run, critic t-11170ERL, builder t-11169ERL).
13. A finding's `task` and a path's `story` are dropped from the pack with no message (code and run, critic t-11170ERL).
14. The `qa-collect` text tells the person the pack is cleaned of "secrets and addresses", while the pack also replaces names and folder paths, and cleans less than the word "addresses" promises (run, builder t-11169ERL).
15. The doubt's `request_masked` field is written by the agent and is not checked by the program (code, critic t-11170ERL).

## Knowledge store

16. `factory knowledge set <key>` with a key outside the table over a row that came from the person's answer is not refused: a second row stands beside the first (run, critic t-11173ERL).
17. `factory knowledge add --supersedes` naming a key row from an answer is refused with `no live entry ... to supersede`, not with the words about the person's answer (run, critic t-11173ERL).
18. A table key at a stand or area the store does not know is kept as a text row, silently (run, critic t-11173ERL).
19. A table key given again with the same value is saved again as a new row (run, critic t-11168ERL).
20. A learned row that stands only in an earlier stage's file is dropped at the end of the request with no message (run, critic t-11168ERL).
21. A terminal `add` can cite any answered question, and the row can then be neither ended nor replaced from the terminal (run, builder t-11160ERL).
22. The message that tells the person to move `knowledge.yaml` aside does not say that the onboarding mark goes with it; with an unreadable `knowledge.yaml` an ordinary request starts and `--onboard` starts again (run, builders t-11160ERL and t-11174ERL).
23. A project can hold one secret pattern of its own: a second value and a second key are refused, and the first cannot be changed from the terminal (run, builders t-11161ERL and t-11174ERL).
31. After `stand.name` is ended, `factory knowledge set` at that stand adds a text row beside a row from the person's answer: two values stay live for one key (run, builder t-11160ERL, attempt 3).
32. A second onboarding that was already open when the first one finished goes on to `done` and writes a second mark and its rows (run, critic t-11176ERL).

## Messages

24. `.light-factory` as a regular file makes the install print that the factory is stopped, "who and when: not readable" (`stop.go::Standing` reads the error as a standing stop) (run, builder t-11159ERL).
25. The refusal `remove the old receipt: ...` names no next step (code, critic t-11166ERL).
26. The refusal for a missing craft page ends with a stray `(<nil>)` (`record.go::craftFiles`) (run, builder t-11164ERL).
27. `dashboard page` prints `Nothing unmeasured.` beside models with no rate that show `unmeasured` in price cells (run, builder t-11162ERL).
28. `dashboard/cmd.go::page` appends `; free the folder` to any build error, not only to folder errors (code, builder t-11162ERL).
29. `journal refile` leaves the ticket inside the request's own record unchanged; a later end carries the old name (code, builder t-11163ERL).
30. Installed pages are not re-hashed per command: an edited installed craft page is used silently, while a code comment in `host_adapter/adapter.go` calls shipped data "digest-pinned" (code, builder t-11164ERL).
