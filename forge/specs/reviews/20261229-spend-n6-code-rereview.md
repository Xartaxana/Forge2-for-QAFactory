# Re-review: N6, the fixes of the six findings (t-11608ZSB)

Diff: 1457513d2..1548d4a9b in `w/t-11599ZSB`. First review: 20261229-spend-n6-code-review.md. Critic, 29.12.2026.

N6 fix diff: fit_with_fixes -- the blocker is closed, 0 blocking; one page sentence promises more than is known (R1)
Finding 1, the host of `gh`: fit -- closed: `--hostname github.com` stands in the call, and a mutant without it is killed
Finding 2, three rows without a kill: fit -- closed: the smaller count of a computer re-run here, killed; the other two by the Lead's runs
Finding 3, how to stop or correct: fit_with_fixes -- closed as asked; the new text needs one more sentence (R1)
Finding 4, the unclear "it": fit -- closed: "does not show that session"
Finding 5, the way out: fit -- closed in code, test and spec item 5, one text in all three
Finding 6, the spec: fit -- closed: item 1, item 5, the row "public" and the live acceptance
N6 tests: fit -- new rows kill, no duplicate, expected values come from section 8
class completeness: old wordings walked over the whole tree (code, pages, skill, spec); for R1 the neighbours "correct" and "stop" are one sentence's work

## Findings

R1. **The page tells how to stop cloud sending and does not say that it may take time.** forge/docs/spend-devices.md:76 and :106. Fix before merge, does not block.
   - forge/CLOUD.md (First command) and the recon of 29.12.2026 say that the host keeps a built environment for about two days, and that this was seen in two sessions. `setting.json` is a part of that environment.
   - Scenario: a person removes the two lines and closes a new cloud session the same day. If the kept environment is used, the file is still there and the counts go out, after a page that said how to stop.
   - Whether the host builds the environment anew when the script changes is written nowhere in this repository and was not measured: estimate, not verified. The sentence below is true in both cases.
   - The first review named this as not verified and proposed the text without it: the gap is that review's, not the Lead's.
   - Fix, at the end of the bullet "To correct the setting" (the stopping sentence links to this section):
     `An environment built before these lines were changed or removed may still serve sessions for about two days.`
   - And in the spec's line "Lead's acceptance", at the end of its list: `, whether a changed setup script reaches the next session`.

## Seams and standing questions

- Q1, Q2: no unknown became a pass. The verdict table below the call is untouched; only the arguments changed.
- Q3, Q8: local edits, no CR and no Cyrillic in the diff.
- Q4: the old words "attach it with the add_repo tool" and "answers without a login, so it is public" stand only in reviews and the build report, which are records. Spec line 22, line 277 and the comment of the test at line 123 speak of a computer: true.
- Q5: added lines against `w/cloud-send`, by `git diff --numstat` with three dots: 45 test, 45 in spend_share.py. The test text of section 8 still says "exit 1 with a 403 text"; the row has exit 1 with `private`, the harder case of the same rule: no fix owed.
- The computer's scene sets `on_cloud` and `computer` in a context that is undone before the refusals that follow; it does not weaken them.
- Q6 DUPLICATION AND CONSISTENCY: none found: the call of `gh` stays the only one with a visibility question (grep `api repos/` over the tree).
- Q7 CODE QUALITY: none found: one argument list, two constants on two lines; the comment gives the reason.
- Q9: no baseline row in the diff. CI was not read: no live call of `gh` here, and the dispatch names no run.
- Q10, Q11, Q12, `otherwise:`: untouched by the fixes; another host, no `gh`, the cap and another word still end in unknown, which is refused and said.
- The refusal's new text claims no more than the code knows: it is conditional.

## Spot-checks

- The patch of the first review and the commit's diff of docs, tests and tools are equal character by character, after decoding as UTF-8 (compared by a script, 6895 characters each).
- The finding 6 lines are the only change of the spec: 4 added, 3 removed.
- `gh api --help` on this machine: `--hostname string  The GitHub hostname for the request (default "github.com")`. How `gh` answers with it on a cloud host stays for the live acceptance.

## Trail

Read: the first review and spend_share.py whole; the diff whole; spend-devices.md whole; test_spend_share.py from line 255 to the end of the cloud story; the spec's sections 5 and 8 in part; forge/CLOUD.md in part; the recon of the cloud facts in part; the skill's bullet. The 50 passed and the Lead's three mutant runs are taken from the dispatch.

Run in a clone of 1548d4a9b; the worktree was not touched, and its status is empty:

```text
control: pytest forge/tests/test_spend_share.py -k "cloud or less"     9 passed, 41 deselected in 8.19s
probe 1: host_says, `"--hostname", "github.com", ` removed             7 failed, 1 passed    outcome: killed
probe 2: copy_own, `if cloud and spend_counts.tokens(` without `cloud` 1 failed (11 == 2)    outcome: killed
git status --porcelain after each probe                                empty
refs.py check                                                          refs: green, exit 0
```

In probe 1 the one row that passed is the address on another host, where no call is made: expected.

replacement texts: R1 (both) re-read; not re-read: none.
