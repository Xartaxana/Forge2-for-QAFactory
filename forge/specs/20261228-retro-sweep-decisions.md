# Problems of the retro entries since 23.12.2026: what is fixed, what is dropped

The owner's order of 28.12.2026: collect every problem and bug from the retro entries of the last sessions, the cloud ones included, and fix what has piled up. Read: 40 entries (36 in `logs/retro/`, 4 that stood only on cloud branches), 226 points that name a fix place; 70 of them stand, 55 stand in part, 20 could not be judged by reading, the rest are fixed, dropped earlier or gone. Digests with their trails: `forge/specs/recon/20261228-retro-sweep-a.md` to `-e.md`. Grouped by class below; which entry told what stands in the digests.

Where a rule goes: `CLAUDE.md` with the role files has 73 bytes left under its ceiling and `forge/COORDINATOR.md` with BOOT 51, and a ceiling rises only by the owner's word. So a lesson goes where it is met: the text `dispatch.py` prints at the move, a refusal, a skill page, `forge/CLOUD.md` (COORDINATOR, Cost of a mechanism, the line on where a lesson is written).

## Fixed in this round

| # | class | fix | node |
|---|---|---|---|
| F1 | `foreign_write.py` refuses git in a scratch clone or a linked worktree (L-642XKW, reopened) | measured: 78 of 97 refusals since 23.12 fell on a folder named through a variable whose value stood in the same command; the hook reads such a value, and of the 97 commands 21 stay refused (`measure/runs/20261228-foreign-write-refusals/`) | N2 |
| F2 | `dispatch.py new`: a second value or a newline of `--edges`, `--test` is refused with no reason; a repeated flag silently loses the first value | several values and lines are joined by `; ` | N1 |
| F3 | a scout started as general-purpose (for the web) leaves no `dispatch` line | the hook reads the description's role, not only the agent type | N1 |
| F4 | commit and pull request text has no Cyrillic check; `grep -P` with a code point fails without a locale and looks like a pass | one command in `universality.py` | N4 |
| F5 | `refs.py` reads a byte count after the word "plan" as a plan key | a plan key has at most two digits | N1 |
| F6 | `words.py add` takes a date in the future; its help does not say what to write when nothing is to be built | a refusal; one help line | N3, after the other session's change of `words.py` lands |
| F7 | `worklist.py`: help lists no kinds, topics, sources; a wrong `--feature` is refused with no list; a question answered by a spec has no named door; `--note-ru` replaces the old text silently | help and refusal texts; the replaced text is printed | N3, the same wait |
| F8 | Go complexity over the limit is seen only on CI | `go_checks.py cyclomatic`, no test run; named in the builder's duties | N4, N1 |
| F9 | the narrow Go test of a change in `factory/tools` misses the command's own tests | a fact line of `new` | N1 |
| F10 | the environment of the cloud host is typed into each dispatch by hand | the duties line carries it on a cloud host | N1 |
| F11 | a critic's verdict with a probe value or a secret variable's name is refused by pre-commit | the critic's duties line | N1 |
| F12 | a rule stated as a list of forms, a class stated by its symptom, states of a file left out, "who else orders this row" not asked, both sides of a boundary not tested, "exact" with no condition | duties lines per role and two lines of the requirements print | N1 |
| F13 | the cloud page is silent on: one branch and one pull request at a time, no CI on a conflicting pull request, the red `all-green` of a cancelled run, a closed pull request with an equal head, probe branches, a start refused under Remote Control, `tier:` against the host's rule on model names | `forge/CLOUD.md` | Lead |
| F14 | the sweep of a product's texts: the list review was one piece, digests came into the coordinator's context | `product-docs` skill | Lead |
| F15 | an exam key with caveats is not read against all of them | `measure/seeded/EXAMS.md` | Lead |
| F16 | a scout's digest is bound by the 2,000 characters of a final message | `CLAUDE.md`, size caps | Lead |
| F17 | `json.load(open(...))` with no encoding in `test_worklist.py` | the encoding | N3 |
| F18 | (told by the local Lead, 28.12.2026) `go test` with no `-count=1`: two runs of `./tools/free` over 30 minutes against 180 to 270 s with it; the same cause is measured in `go_checks.py` for the Windows job (L-669CWD) | the text `dispatch.py` prints for a Go builder, and a line of `forge/TESTING.md` | N4 |
| F19 | (the same) a false `docs:` line is named after the push, when the message can no longer be changed: 3 misses of 16 on pull request 344 | pre-push prints the misses of `product_docs.py changes` for the pushed commits; it warns and refuses nothing | N2 |
| F20 | (the same) `mutate_once.py` ends a test at 90 s, which a loaded machine reaches: a critic's try is lost | the limit is raised to five minutes; it stays as the guard against a mutant that hangs | N4 |
| F21 | (the same) a blocker accepted with no re-review: the builder's task and the critic's are not linked by a field, so code cannot refuse | `journal.py --event return` of a critic whose note says `blocker` prints what is owed: a `reject` on the reviewed task and a re-review of the fix | N4 |
| F22 | (the same) a design named no way back for a stop it lifted: two rejects | a question of the requirements print: how is this undone, and who does it | N4 |

Landed in main, each node reviewed by a critic and its fixes read again: N1 (F2, F3, F5, F9 to F12, F18, F22) b311ea815; N2 (F1, F19) b2bf85ff6 with 877730600; N3 (F6, F7, F17) c2f57fd90; N4 in two pieces, F8, F20, F21 60fc950f2 and F4 the merge of w/t-11312CWD; the Lead's texts F13 to F16 before them. Every row of the table is built.

## Settled already, found so while checking

- The merge of `git-hooks.jsonl`: nothing writes that file since L-650BVV. The merge door stands in the refusal.
- The text limits of `worklist.py`: `add --help` prints them; the entries read the module's text.
- `dispatch.py context --changes` (this session): the names go with `new --changes`; the sentence in COORDINATOR says so.
- The remerge walk of `product_docs.py changes`, 47 to 50 s in the entry: 0.7 s today.
- The rows on the owner's plan, on briefs of closed sessions and on a retry script outside the repository have no carrier here.

## Dropped, each with its reason

| class | why |
|---|---|
| the same critic continued instead of a fresh one; the Lead applies a verdict's wording fixes itself; the border at "any count above zero" | independence is what the border protects; a Lead's own edit of a text has its door, `dispatch_skipped` with a reason |
| a reminder in `journal.py` that a blocker needs a `reject` first; `--by` checked against the model; `accept` after a merge compares nothing | one case each; the rule stands in COORDINATOR and the weekly calibration reads all three |
| `--run` goes through sh, `<(...)` fails | the failure is loud and names the character |
| a warning of the Python complexity ratchet from 18 | the builder's duties already ask for the complexity of every touched function |
| a helper that reads CI logs of one job | `trim.py` and `--log-failed` serve; one case |
| a tool that decodes an exam key, a one-command key check | exams are rare by the owner's word |
| a tool that shows a spec overlapping a branch | the start print names the live neighbours; sessions tell each other |
| a question asked through the app's window has no journal line | the rule covers every question; no code sees the window |
| size estimates that were two to three times low | D30 of the forge fixes; the designer's line on what an estimate counts stands |
| `calibration.py` counts a critic by the note | its message says to name the critic; the weekly reading does |
| `COORDINATOR.md` is read whole after each compaction | the dearer mistake is acting by half of the rules; its size is held by a ceiling |
| `set --note` with an id that is not on the branch | pre-push names it before it leaves the machine |
| a held path of work already in main (the second half) | decided on 25.12.2026, the retro-fixes decisions, item 7 |
| the trail check does not read the other vendor's run (told by the local Lead) | such a verdict comes at three places only, and its run file is read by hand there; one case, put right in the journal |
| a dispatch has no list of the tests that name each table row (the same) | the command's own tests are named by F9; for table rows no measured case |
| four cases met once with no loss (an estimate's number, a wording of a principle, the owner's sentence, the pair's now-side) | no repeat; the count rises if one comes back |

Not touched: L-684YTF (the signs of a faked check in the factory's craft) is a card of the factory with its own state, not a leftover of the forge. L-690ERL (a secret in a person's answer) belongs to the story code, which is frozen until the fourth pass ends.
