# Review: lessons of the retro sweep in the texts (commit df15e8c8b, critic t-11280CWD)

Texts are named by file and section, or by the first words of a bullet: `refs` refuses line numbers. "Not blocking" means the merge is safe without the fix; every fix below is ready text and costs one edit.

## Verdict per new sentence

`forge/CLOUD.md`

| # | sentence | verdict | what shows it |
|---|---|---|---|
| 1 | The app refuses a cloud start over Remote Control, and any start in a turn another session or a background event began | fit_with_fixes (F1) | first half: retro 2cf7c849, points outside the counts, seen once, the refusal says "yet"; second half: not in the named case nor in W-811CWD, its only carrier is the project memory note start-sessions-not-cards-when-owner-away, 25.12.2026 |
| 2 | What the night's plan needs is started in a turn the owner wrote; a card is no start | fit_with_fixes (F1) | W-811CWD is about a card left while she slept; the first two bullets of the same section still use a card as a legal start |
| 3 | The host may let a session push only its own branch | fit_with_fixes (F2) | retro 55f0ecdc Q1 and D14 of forge/specs/20261225-free-fixes-lead-decisions.md; "may" is right: the sessions of retros bd3b7f8f and 342d3ce6 pushed several branches |
| 4 | A brief that asks for several pull requests is read so | fit | the same D14: two pull requests ruled first, one made |
| 5 | A conflicting pull request gets no CI run and says nothing | fit_with_fixes (F3) | retros 55f0ecdc Q1 and b5dfe9e5 Q1 (three pushes, about 30 minutes); the head comment of `.github/workflows/ci.yml` |
| 6 | A push cancels the older head's run, which keeps a red `all-green` | fit_with_fixes (F4) | `ci.yml`: `cancel-in-progress` for a pull request, `all-green` with `if: always()`; runs 52030570095 and 52041161797: run `cancelled`, `all-green` `failure` |
| 7 | GitHub closes a pull request whose head is already in `main` | fit_with_fixes (F5) | retro bd3b7f8f Q1; the host shows 280 and 285 as `MERGED`, one head 0cf6e5ef, one merge commit |
| 8 | A cloud session cannot delete a branch it pushed; one trial branch | fit_with_fixes (F6) | retro 342d3ce6 Q1: the proxy refused, ten trial branches left |
| 9 | The host forbids a model's name in pushed text; `tier:` says the rank | fit_with_fixes (F7) | retro b5dfe9e5 Q4 speaks of the model's id in a commit's text, not of all pushed text |
| 10 | Commit and push joined by `&&` | fit_with_fixes (F8) | retro b5dfe9e5, REASONS, refuse: the amend was refused, the push after `;` sent 25f86604 |

Other files

| # | sentence | verdict | what shows it |
|---|---|---|---|
| 11 | `CLAUDE.md`: a scout's digest has no cap | fit | retros fb76fde5 Q1 and 5c534ac3 (accept): scouts ran into the 2,000 characters; see "The uncapped digest" |
| 12 | `product-docs`, D.3: a digest is rows and its trail | fit_with_fixes (F9) | retro dadaf881, cap_warning main=1; `.claude/agents/scout.md` also requires `Not done` |
| 13 | `product-docs`, D.6: several critics, split by groups of files | fit_with_fixes (F10) | retro dadaf881, cap_warning critic=1: 302 places and three whole files, [private] tokens against 250K |
| 14 | `EXAMS.md`, section 9: a key with several caveats | fit_with_fixes (F11) | retro d1c7bbbe, reject 1 and 2; the key's field is `catch`, no key has a field `caught` or `missed` |

## Findings and exact texts

**F1. `forge/CLOUD.md`, Before the start, the bullet "The app refuses a cloud start". Not blocking; before the merge.** Three faults.
(a) Two refusals seen on one day each stand as a law of the app.
(b) The start road above wants the take on `origin/main` before the start call. The landing waits for CI, and its notification begins a turn that is not the owner's. A session that follows both bullets lands the take at night and is then refused the start.
(c) "a card that waits for a click is no start", read alone, forbids the card that the first two bullets use.
Replace the bullet by:

> - The app refused a cloud start while the owner worked over Remote Control (27.12.2026: it "can't be started that way yet"), and any start in a turn that another session's note or a background event began (25.12.2026). What the night's plan needs in the cloud is therefore started in a turn the owner wrote on her computer, with its take (above) already on `origin/main`: a turn begun by the landing's own notification would be refused the same way. When a start is refused, take its records back (above) and give the work to a session already running or to subagents. A card is a start only when she is there to click it. (case: retro 2cf7c849; W-811CWD, a card left while she slept)

**F2. `forge/CLOUD.md`, Work list and pull requests, "The host may let a session". Not blocking.** "learned at the push" is false: the retro says the ban was seen before the first push, and D14 says "changed before any push". Replace the case by:

> (case: retro 55f0ecdc, seen before its first push; the sessions of retros bd3b7f8f and 342d3ce6 pushed several branches)

**F3. The same section, "Open a pull request as a draft early". Not blocking.** "read its `mergeable` field, then merge" orders the merge whatever the field says. The host also answers `UNKNOWN` (seen today on pull request 318), so a reader can take "not computed yet" for an answer. Replace the last sentence by:

> A pull request that conflicts with `main` gets no CI run and says nothing about it: when no run starts, read its `mergeable` field. A conflict (`CONFLICTING`, or `false`): merge `origin/main` in. Not computed yet (`UNKNOWN`, or empty): read it again.

**F4. The same section, "A push cancels the run of the older head". Not blocking.** True only for a pull request and only for a run still going: on the branch of pull request 321 most older heads kept `success`. Replace the first sentence by:

> A push to a pull request's branch cancels the older head's run if it is still going, and that head then shows a red `all-green`: judge the newest head only.

**F5. The same section, "GitHub closes a pull request by itself". Not blocking.** The state is `MERGED`, not `CLOSED`. `CLOSED` is a different state (pull requests 314 and 330 have it), and "closes ... that is a landing" mixes the two. Replace the first sentence by:

> GitHub marks a pull request merged by itself when its head has reached `main` through another one: that is a landing. The state `CLOSED` is not one.

**F6. The same section, "A cloud session cannot delete a branch". Not blocking.** Together with F4's fact the new rule loses results: a second trial pushed to the same pull request cancels the first one still running. Retro 342d3ce6 ran its trials on separate branches, where this could not happen. Replace the bullet by:

> - The host refused a cloud session the deletion of a branch it had pushed. So a trial of CI goes into one branch used again for each trial, the next one pushed only after the last run has ended (a push cancels a run still going), and the last message names the branch for removal. (case: retro 342d3ce6, ten trial branches left)

**F7. The same section, "The host forbids a model's name". Not blocking; before the merge.** Two faults.
(a) Too wide. Commits of cloud sessions carry `Co-Authored-By` with the model's name, and the duties line of `dispatch.py` (SIGN_CLAUSE) orders those lines kept as the host gave them. Pushed journals and retros hold model ids too. A reader of this sentence alone drops the attribution line.
(b) It contradicts `forge/COORDINATOR.md`, Cost of a mechanism, which still asks for `tier: <model>` and does not know of the exception.
Replace the bullet by:

> - The host's rules forbid a model's id in the commit and pull request text you write: the `tier:` line says the rank of the model that wrote it (`tier: lead`, `tier: architect`; a builder's is `tier: builder`). The attribution lines the host gives (`Co-Authored-By`) stay as given. (case: retro b5dfe9e5; nothing refused the push of a commit with the id)

And in `forge/COORDINATOR.md`, Cost of a mechanism and carry verdicts, "A commit to a mechanism path": `tier: <model>` becomes `tier: <model or rank>`. That is 8 bytes; COORDINATOR with BOOT stands at 63136 of 63187. The file is outside this commit, so the Lead widens the round. `main` already holds both forms.

**F8. The same section, "Join a commit and its push". Not blocking.** "(same case)" points at the bullet above and is lost when a bullet is put between them. Replace by `(case: retro b5dfe9e5)`.

**F9. `product-docs`, D, step 3. Not blocking; before the merge.** "A digest is rows and its trail" leaves out `Not done`, which `scout.md` requires. In a sweep that line names the files not read, so its loss makes a gap look like coverage. Replace the new sentence by:

> A digest is rows, its trail and `Not done`, with no retelling: all of it enters the Lead's context.

**F10. `product-docs`, D, step 6. Not blocking.** "A long list" gives no measure. A split by files also has no answer for the row of step 4 that covers N files: two critics judge it, or neither. Replace the new sentence by:

> A long list is judged by several critics, split by groups of files; a row that covers several files goes whole to one of them (retro dadaf881: 302 places and three whole files took one critic past 250,000 tokens).

**F11. `measure/seeded/EXAMS.md`, section 9, "A key with several caveats". Not blocking.** "its `caught`" and "its `missed`" read as fields. A key has one field for both, `catch`, and `seeded.py` refuses any other (Part A, step 4); "the field" then has no referent. Replace the bullet by:

> - A key with several caveats, each checked alone: one answer can meet a phrase of the `catch` that counts as caught and another that counts as missed. The key review reads one whole answer against every phrase of the `catch`, and a contradiction is settled in the key (retro d1c7bbbe, 25.12.2026).

## Seam and class notes

- **The uncapped digest.** No hole for other roles. The words name a scout only. The builder's and critic's final message is also called a digest, but `builder.md` and `designer.md` repeat the 2,000 characters and `critic.md` has its own line cap. A scout is still held by `scout.md`: "a compact summary", "no full file dumps".
- **Size.** No fix touches `CLAUDE.md`: it stays at 8463 bytes, and with the role files at 49954 of 50000.
- **Repeats.** Sentence 5 repeats a line of `critic.md` (Mechanical layer) and the head comment of `ci.yml`; they agree. Nothing in `CLAUDE.md` or COORDINATOR repeats the others.
- **Place.** Sentences 5, 6, 7 and 10 hold on the owner's computer too, while the page says it holds only what differs on the cloud host. The decision table (F13) chose the page and the section already had such lines; no change asked.
- **The two product-docs edits** agree with section A: its digests are also saved whole, and it splits a capability too large for one digest.
- class completeness: the class "seen once, stated as a law" was walked over all 14 sentences: 1, 8 and 9 had it (F1, F6, F7). The class "case does not show the sentence" over all cases: 1 and 3 (F1, F2). The home of the tier line: COORDINATOR (F7).
- one road: fit -- no project, language or case enters a shared mechanism; the cloud lines are read by one start road.
- otherwise: a start refused after the take (F1), `mergeable` not computed (F3), a second trial during the first (F6), a row over several files (F10) had no answer; the fixes give one.
- duplication and consistency: F7 and F9 are the two contradictions found; searched `tier:`, `digest`, `2,000`, `conflict`, `cancel`, `Remote Control` over CLAUDE.md, COORDINATOR, BOOT and the role files.
- tests: none owed, text only. probe: none -- a docs-only commit.

replacement texts: F1 to F11 re-read in place against the neighbouring bullets; not re-read: none.

## Trail

- Commit: `git show df15e8c8b`; the worktree was clean. Whole: `forge/CLOUD.md`, `ci.yml`, `scout.md`, the decision table. In part: `product-docs` sections A and D, `EXAMS.md` sections 7 to 9 and Part A step 4, COORDINATOR (Cost of a mechanism), `dispatch.py` duties, `forge/calibration.md` check 8.
- Retros read whole: 2cf7c849, 55f0ecdc, de1888d4, dadaf881, bd3b7f8f, 342d3ce6, b5dfe9e5, d1c7bbbe. By search: 5c534ac3, fb76fde5. Words W-811CWD; the project memory note on cards.
- Negative "no retro holds the second half of sentence 1": searched `background event`, `started in a turn`, `карточк`, `клик` over logs/retro and forge; control: `remote control` with the same tool finds retro 2cf7c849.
- Host, read only: `gh pr view 280, 285, 318, 321`, `gh pr list`, `gh run view 52030570095, 52041161797`.
- Not checked: the app's refusals and the proxy's refusal live (this role cannot start a cloud session).

fit_with_fixes
