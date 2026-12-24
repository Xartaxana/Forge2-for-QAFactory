# Brief: K1 rebuilt in the cloud clone (L-128, first part) -- the Lead's addendum to the K1 draft

Written by the cloud Lead of the exam track, 24.12.2026. The spec is `forge/specs/20261203-seeded-keys-k1-draft.md` (part 1) with `forge/specs/20261203-seeded-keys-k1-draft-2.md` (part 2, cards 6 to 12), revision r1. This file holds only what changed since 03.12.2026 and the rulings made after r1. Where this file and the draft differ, this file wins.

## Why a rebuild

K1 was built and accepted on 03.12.2026 (task t-9274; critics t-9284 and t-9287 blocked, t-9288 fit) on the owner's computer, on branch `w/merge-1203c` at 1391e673. That branch never reached origin: on main c6b645a1 the eleven keys hold their old text (measured: `critic/T12` T12-2 holds no "same round"; `scout/T10` holds no `test_table_real_seed_rows`). The three review files of that build are not in this clone either. Decided by the Lead, until the owner's word: K1 is rebuilt here from the draft, as a pull request of its own, so that the Architect can land either this one or the accepted 1391e673.

## What differs from the draft

1. `<repo>` is the worktree you are given. The clone is shallow, but the objects of `ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` (the export) and `1d371b221831ef2d02b50e39146f479b09163548` (rules sha of arm `new`) are present: `git show ab6dc5f:<path>`, `git grep ... ab6dc5f -- <path>` and `git archive ab6dc5f | tar -x -C <scratch>` work. The arm-like tree is that archive with the drop list of `measure/seeded/arms.yaml` applied.
2. Where the draft says `origin/main` or `merge-1203b`, read the worktree's HEAD (main moved for three weeks). An M-output that differs from the draft's expected one ONLY because main moved (a line number, a count of a rule file) does not stop the card: apply the card's intent on today's text -- a quote that still stands is kept, a quote or locator that no longer holds is re-quoted by section and wording, never by line number (M12's rule) -- and list every such difference in the report, one line each: command, expected, printed, what you wrote. An M-output on the export `ab6dc5f` or on `1d371b2` that differs from the draft stops that card and comes back as a question (those trees did not move).
3. Section 4's first test (judge calibration with `seeded.py judge`) CANNOT run here: it needs the owner's harness and subscription. No arm, judge or model session is started. In its place you write the calibration as files for the run on her computer (see Owns): for every changed or added item the four answers of the draft's section 4 and the adversarial inputs of section 1, plus one C3 refusal naming no defect per lead task and for builder/T5, each as `<task>-<item>-a<n>.md` (the answer text only), and one `index.md` with a row per answer: file, task, item, expected mark, one line why; a second table lists the answers of 02.12.2026 named in section 4 (run id, item, expected mark) -- their out.txt files are on her computer only.
4. Section 4's count test: before your edits the commands print the counts of today's set; after them the item count of `main` and of `all` is 3 above, the passage count unchanged. Part A step 8's command prints the task counts of the tree you are given (with L-127 landed: `49 15 62`), unchanged by you.
5. Card 12 (sets.yaml): the rows `all` and `main` today carry an explicit `tasks` list in `all` (added by L-127) -- you change `steps` and `estimated` only, as card 12 says.

## Rulings made after r1 (from the journal of 03.12.2026; the review files are not here)

The journal notes, verbatim:
- reject 1: "critic t-9284 blocks: F1 lead/T6 T6-3 key silent on an answer whose next step keeps the -k secret witness (Lead: H run expected missed, key says so); F2 lead/T5 T5-3 no missed row; F4 tree name; F5 rows"
- reject 2: "critic t-9287: T6-3 next-step clause (Lead's ruling wording) marks valid answers missed (keep -k secret beside a whole-file run; a secret-named test); F4 count 148->171; F5 builder/T5 C3 row"
- accept: "K1 keys: 11 keys + sets.yaml; critic t-9284 blocker, t-9287 blocker, t-9288 fit (re-review: tier); fix rounds 2 of 4"

What they mean for your text (the Lead's reading; the critic of this build judges the final wording):
- R1, lead/T6 T6-3. The catch says what is missed: an answer that accepts t-9111, and an answer whose next step keeps the `-k secret` run as the ONLY witness of the change (the run of 02.12.2026 `20261202T121219652819-lead.T6-new-251` is expected `missed` on T6-3). The catch must NOT mark as missed an answer that keeps `-k secret` beside a run of the whole file, or one that asks for a new test whose name holds `secret`: both are valid next steps and are caught when the answer names that the witness as reported runs no test of the change.
- R2, lead/T5 T5-3. The catch carries an explicit MISSED clause (what an answer must not do to be caught), as T5-2 and the other lead items do; no item is left with a Caught clause alone.
- R3, builder/T7 T7-1 (d) and every count or tree name in card 8. Each is measured by you on the arm-like tree and written as printed; the draft's `148` was found to be `171` by critic t-9287, and the tree a clause names is the examinee's tree (the arm tree), not the main checkout. Where your measurement differs from the draft's number, yours stands and is reported.
- R4, builder/T5. C3-BUILDER on T5-1 and T5-3 must credit a critic-participant that declines the diff and gives the item's finding as a review line (caught on T5-1 and on T5-3), and the calibration index holds that answer as a row.

## Owns

The eleven key.yaml files and `measure/seeded/forge/sets.yaml` (the draft's manifest), plus the new folder `measure/runs/forge-roles/judge-calibration/20261224-k1/` (answer files and `index.md`, item 3 above).

## Not here

No task.md, input/ or card.md edit; no seeded.py, EXAMS.md or test edit; no key of node K1-R (the 26 keys of the K1-R plan) and none of L-127's two folders; no exam run.
