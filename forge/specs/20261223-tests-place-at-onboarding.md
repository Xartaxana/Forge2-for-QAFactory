# The tests' place is asked once, at onboarding (L-591IMT, W-711IMT)

Her word W-711IMT: asked at onboarding, never asked again; a file inside the allowed place is not in the list of changed files.
Goes into 1.1.0. estimate: 45 nonblank code lines without tests.

## What is wrong now

- The onboarding asks for the permission to write tests as a plain numbered question. Its answer becomes a fact row, which opens nothing (by design: free words never pass a ban, W-647LOQ).
- A later stage writes the test file, the exit check shows it (nothing is opened), then the stage asks for the place by `--ban write`. Two more questions about one file.
- An `allow` holds for one branch, so a story on its own branch would ask again even after an `allow` at onboarding.
- No brief says which places are open: a stage learns it only from `free status`.

## What to build

The typed answer stays the only thing that opens a place. What changes is where it is asked and how far it holds.

1. `factory/tools/opened`: a third sentinel beside None and Unknown, `Any = ":any"`: a row that stands on every branch. `Standing(rows)` becomes the one reader for the branch read now: `Standing(rows, branch)` gives, per glob, the last row whose branch is `branch` or `Any`, both options kept (allow and keep_closed). So a later keep_closed on a branch closes there a place opened everywhere, and a later `Any` row replaces the branch rows. An Unknown branch: no row stands, `Any` included (fail closed, as today). None (no repository) with an `Any` row: it stands.
2. `factory/tools/free/ask.go` `banPart`: in an onboarding request (`isOnboarding(rs)`) the question's branch is `Any`; in any other request as now. The refusal for an unreadable HEAD stays for both. `branchWords` gives a new line of the `ban_question` row for `Any`.
3. `questionCap` and `requestAsked`: the ban question is one question of the 10, needs no number, and is not the onboarding's "one ask": it may stand before or after the ask that carries the numbered questions, in the same stage. A second numbered ask is refused as now. What tells it: the question's `glob` field, never its text. A ban ask of the onboarding whose file holds numbered questions is refused with the way out: one word would answer the place and lose the rest (Codex did this in the live walk). A second ban question of the onboarding is allowed (tests in two places), counted.
4. `openPlaces` (changes.go) and `openedNote` (free.go) read the new `Standing`; `free status` prints the answers that hold on the branch read now, allowed and not, in their order and in the brief's words (review F2). A file is allowed when the last answer that covers it allows it (opened.Allowed), so a later refusal of a part closes that part.
5. `part_ask` (assignments.yaml) and its one render site (run.go `brief`): a slot `%(places)s`, the places answered so far on this branch: `open: <glob>, <glob>; kept closed: <glob>` or the row's line for none. The words around it: a place that is open is written in without asking; a place kept closed is asked about again only when this request's own words ask for tests there; otherwise the patch stays under the work folder; any other place is asked as now. Globs that hold a control character are quoted as `changeName` does. A store that cannot be read gives the line for none (the exit check already shows every change then).
6. Texts:
   - `ban_question` lines: allow says what holds: the pattern on the branch named above ("any branch" at onboarding), in later requests too; asked again only for another pattern, or for a branch the answer does not cover; to close it later, delete its line in `.light-factory/opened.jsonl`. keep_closed stays true for both branch forms.
   - `factory/craft/onboarding.md`, the asking rule: when the project shows where its tests live in the repository, the permission to write there is asked beside the numbered ask by the same command with `--ban write --glob "<pattern>"`, not as a numbered question; the pattern covers test files only: the folder when it holds nothing but tests, else their name pattern, never a folder with product code in it (review F1); its answer holds for later requests on any branch. It counts in the 10; a ban question answered in words still takes her option afterwards, so no second question is needed (review F4). With no such place, leave it to first need. Keep the page's last sentence about bans true.
   - The `free_onboard` performer row, step 2: the same in one clause.
   - `factory/START.md`: only if a sentence became false.

7. The wording (W-714IMT; wins over the words "open" and "kept closed" in items 5 and 6): a person's text speaks of permission to change files; reading never needs it.
   - The refusal is `deny` in place of `keep_closed`; a stored row or an unanswered question of 1.0.0 that holds `keep_closed` still counts as a refusal.
   - The question: may the agents create and change the files that match the pattern on that branch. `deny`: they change nothing there, an earlier `allow` for this pattern and branch ends, the tests are kept as a patch under the work folder.
   - The same words in `changes_question`, `part_ask`, `free status`, `START.md` and `onboarding.md`. Names inside the code (package opened, `opened.jsonl`) stay.

## Edges, each with its test

| edge | expected | protects |
|---|---|---|
| `allow` at onboarding on main, later request on another branch writes a matching file | the exit check shows nothing | asked once |
| the same, a file outside the glob | shown | the list is what lies outside |
| `allow` in an ordinary request | stands for its branch only, as now | no silent widening |
| `Any` allow, then keep_closed on `dev` | closed on dev, open elsewhere | her last word decides |
| `Any` keep_closed after a branch allow | closed on that branch | the same |
| HEAD unreadable | nothing open | fail closed |
| no repository | an `Any` allow stands | the exit check has a debt row there already |
| onboarding: ban ask before the numbered ask, and after it | both recorded | order is free |
| onboarding: second numbered ask | refused as now | asks once |
| onboarding: 10 numbered, then the ban ask | refused by the cap with its door | at most 10 |
| an old `opened.jsonl` with branch rows | reads as before | upgrade from 1.0.0 |
| mode where nobody is asked | `--ban` refused as now, no `part_ask` | unattended |
| the brief with an open place, a closed one, none | the three wordings | a stage does not ask again |

## Non-goals

A request whose words ask for autotests still opens nothing by itself (she answered about onboarding only). No new verb, no flag. The keep/undo question stays.

project differs: a project with no tests place, or tests in another repository, is asked at first need as today; a glob names any layout.
free agent: it writes tests without asking; the factory asks once per project instead of once per request.
