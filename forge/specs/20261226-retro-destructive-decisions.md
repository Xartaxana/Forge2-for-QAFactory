# retro.py names the destructive commands a session ran: decisions taken without the owner

Session b5dfe9e5-10f5-5228-afae-1c6ef24140ab (cloud), branch `claude/exciting-lovelace-8ovdf0`, record L-677NCK.
The task came from the Architect session of 26.12.2026 on the owner's word to build now (her word number 846, suffix
YTF, on the Architect's record number 682, suffix YTF; neither is on origin/main yet, so they are named in words).
Every item below is "decided by the Lead, until the owner's word": reversible, with its undo. By the owner's word of
25.12.2026 such lists are checked by the Architect, so nothing here waits for her. Nothing was merged or pushed to
`main` by this session.

Spec: `forge/specs/20261226-retro-destructive.md`. Brief: `forge/specs/20261226-retro-destructive-brief.md`.
Recon: `forge/specs/recon/20261226-retro-destructive-recon.md`.

## Decisions

- **D1. Role.** The session's actual model is the Architect's (the host's session data, read at start), so by
  COORDINATOR (Tiers and roles) it is an Architect session doing a Lead's track; its journal lines are written
  `--by architect`. It ran the track as given (dispatches, acceptance, fix rounds) and did not merge: the mechanism
  commit is reviewed and merged by the Architect session on the owner's computer, as the task says.
  Undo: none needed.
- **D2. One road for reading shell (R1).** The reader is the hook's own walker (`foreign_write.walk`, `parse`,
  `events`, `positional`, `LETTERS`, `git_target`, `git_writes`), loaded by `dispatch.foreign_write()` as
  `retro.py::store_tools` loads it. Rejected: `shlex` or a regex over the raw command (a second reader of shell beside
  the hook's, the class of t-10994AQF). `forge/hooks/` is not edited. Undo: none needed; a later change of the hook's
  walker changes the counter with it, which is the point.
- **D3. The statement is a model, the command list is test rows (R2, R3).** A segment runs the program at its command
  position: the head, the word after a shell word, the first acting command after a wrapper, the words after find's
  `-exec`; an interpreter string (`bash -c`, `eval`, `powershell -Command`, `cmd /c`) is read as a text of the same
  model to depth 3. Not read, named residuals that err green: a heredoc body fed to a shell, a script file, an alias,
  backticks, another language. Undo: a row or a word in the tables of the spec's section 1.
- **D4. Direction of error (R4).** The counter is advice with a reason owed, never a gate; text the model cannot
  decide is counted (a variable in a path, a command behind `&&`, a call with no result). A false finding costs one
  reason line; a miss is silent. Undo: flip a row's relation in the table and its test.
- **D5. What destroys (R5 and F3).** The table of the spec's section 1. The hook's own family goes through the hook's
  own classifier (`LETTERS == "a"`); `stash` only for `drop` and `clear` (a push loses nothing outside main).
  Added by the statement beyond the task's start list: `checkout -f`, `switch --discard-changes`, `git rm -f`,
  `reflog expire`, `prune`, `gc --prune`, `find -delete`, cmd's `/s`, and the removal of a published ref
  (`push --delete`, `push o :ref`, `--mirror`, `--prune`). The last is also the routine cleanup after a merge: it
  will make the counter non-zero in landing sessions, and one reason line covers the group. Undo for it alone: one
  line of the table and two test counts (fork F3, option b).
- **D6. The classifier never asks the disk (F1).** The hook's `LETTERS` are called with a tree that cannot exist and
  with every word that may be a directory replaced by `.`, so the block is a function of the transcript and not of the
  worktree's state at count time: `check` stays green after the worktree is gone. Cost: `git restore -- Makefile`
  (a file with no extension) is a false finding. Undo: call `LETTERS` with the real tree (fork F1, option b).
- **D7. A refused call is not counted (R6).** Signals, both measured on this host: the paired result is an error whose
  text starts `PreToolUse:`, or its transcript line carries `permissionDecision` with decision `reject` and source
  `hook`. A person's own denial has no measured sample and is counted. Undo: one predicate, `refused`.
- **D8. The scratch exemption (R7).** Only path removals are exempt, when every operand is a literal path strictly
  inside a temp root or a `scratchpad` folder (the roots are text: `/tmp`, a path holding `/appdata/local/temp/`, a
  `scratchpad` component; never this host's `TMPDIR`, so the count does not change with the environment; another temp
  root is counted); a git row is counted wherever it runs. A removal under a temp root is
  still counted when the path is, holds or lies inside a checkout the same session's transcripts made earlier
  (`git clone`, `git worktree add`, `git init`): the recorded case is the worker rule of `CLAUDE.md` on scratch
  folders. Not covered, a named residual: a checkout made by another session. Undo: drop the `made` set.
- **D9. The counter follows the evidence counter (R8).** The line is printed when the session was counted, zero
  included; absent with no transcript on the host or for a window before `DESTRUCTIVE_SINCE`; `sum` reads the file's
  line for a session whose transcript is on another host and says `not counted for k of n sessions`.
- **D10. `DESTRUCTIVE_SINCE = "2026-12-28"`.** The landing day is the Architect's; the constant is the first day a
  window is counted. A session whose window starts on or after it and that wrote its retro before the code reached its
  branch holds no line and reads as not counted, never as zero; `check` of such a file on a host with its transcript
  would be red until it is written again. The constant must be later than the UTC day of the merge: whoever merges on
  or after 2026-12-28 sets the next day in `retro.py` and in row B9; the tests take their days from the constant.
  Undo: one constant.
- **D11. The detail line (R9).** `destructive: <main|sub>: <directory>: <command>`, at most 100 characters of
  command; the user-info of a URL and the value of a git `-c` are replaced by `<cut>` before the cut, and `VAR=`
  prefixes are not printed: a retro file is committed.
- **D12. Tests (R10, amended by measurement).** One table of command lines as a data joint (TESTING.md layer 2): each
  row carries the expected count from the spec and its relation to what real bash ran with logging shims (`=`, `>`
  by D4, `<` only for the backticks residual). PowerShell and cmd rows stand on the spec alone: neither runs on this
  host (measured: `which pwsh powershell` prints nothing; the CI runner: estimate, not verified). Undo: none needed.
- **D13. The owns gain `forge/tests/test_start_tools.py` for one assertion (F2).** `"not counted" not in out`
  becomes `"evidence page read: not counted" not in out`: the new `not counted` line of an older window would turn
  it red. Undo: print the line only when some session was counted (fork F2, option b).
- **D14. No new row of `forge/mechanisms.json`.** The path `forge/tools/retro.py` has its row; three of its cells
  change (protects, cost, detector). The detector stays calibration check B9, whose text gains the reading of the new
  total and of its reasons.
- **D15. The detector reads a silent miss (plan critic F4).** Calibration check B9 gains, beside the reading of the
  total and of its reasons, a search of one counted session's transcript for the plain forms (`reset --hard`,
  `clean -f`, `stash drop`, `push --force`, `rm -r`, `Remove-Item`): a destroying command that stands in no detail
  line is a finding. Cost: one search per weekly reading, paid by the Architect. Without it the row would read only
  what the counter already saw, and by COORDINATOR (Cost of a mechanism) would be no detector of this counter's own
  failure. Undo: one clause of row B9 and of the `detector` cell.
- **D16. The plan critic's blocker was fixed by the Lead, with no second critic pass.** Verdict
  `forge/specs/reviews/t-11117NCK-retro-destructive-plan.md` (blocker, cause spec, 4 blocking and 7 other findings),
  every one a local text change with its replacement, traced by the critic in a scratch build; none changes the
  architecture or a ruled fork, so by COORDINATOR (Critic gate) the Lead applied and checked them (the spec's
  Revision r1 block lists finding, change, section). The journal holds the reject of the designer's task before its
  accept. Undo: none needed; the code critic reads the spec whole again with the diff.
- **D17. The code critic's blocker goes to one fix round and a re-review.** Verdict
  `forge/specs/reviews/t-11118NCK-retro-destructive-code.md` (blocker, cause spec, on head 23de89ee): the classifier
  still asked git for a `checkout` with no `--`, a `VAR=` or `-c` secret could reach the detail line, common
  PowerShell blocks were missed, an unhashable call id crashed `write`; two test gaps and a quadratic pattern beside
  them. The spec follows as revision r2. A fresh builder applies F1-F6 as prescribed; by COORDINATOR (Acceptance) a
  blocker is outside the Lead's border, so a critic re-reads the fix diff. Undo: none needed.
- **D18. Finding F7 of that verdict is dropped.** The critic asked for the SKILL bullet as one line, byte for byte as
  the spec gave it; the builder had wrapped it to lines under 200 bytes, as `.claude/agents/builder.md` asks for any
  SKILL text. The words are unchanged and the role rule stands above a spec's layout. Undo: join three lines.
- **D19. The count is of commands in the text, not of the times they ran.** A loop body that runs three times is one
  finding (the critic's differential run met it); named in the spec's residuals. Undo: none sensible: the transcript
  holds the command, not its executions.
- **D20. The second blocker is judged as a task, not sent to a third fix round as it stands.** Re-review
  `forge/specs/reviews/t-11118NCK-retro-destructive-code-r2.md` (blocker, cause spec, on head 82e9cc1e): F1-F6 were
  fixed as prescribed, and three new findings G1-G3 came with ready texts. Two spec rejects on one task mean, by
  COORDINATOR (Escalation and delegation), that the statement was wrong; the work goes one tier up, and this session
  already runs on the Architect's model (D1), so the judgment is made here. The cause, in two parts: invariant I3 was
  a list of three carriers of a secret and the detail line hid by list, so each review found the next carrier; and
  PowerShell blocks had no model of their own, only three fixes about one brace each. The spec's Revision r3 block
  holds it. Undo: none needed.
- **D21. The detail line hides by rule (I3 restated).** Its direction of error is the reverse of the count's: the
  line is committed, so a word hidden for nothing is cheap and a shown secret is not. Each shown word and the
  directory lose the user-info of a URL, everything after the first `=`, and everything from the first substitution
  on; the wrapper, the interpreter and `VAR=` prefixes are never shown. The critic's G1 texts (a wider pattern, a
  cut after `-exec`, the directory) are covered by this rule and were not taken as written. Cost: `git push
  --force-with-lease=<cut>`, `rm -rf a=<cut>` show less than they could. Named residual: a secret that is a bare
  word of the destroying command. Measured: 40 secret forms, 0 shown (13 on 82e9cc1e). Undo: `hidden` and the
  pattern `SECRET` in `retro.py`, two rows of the story test. Corrected by D24.
- **D22. A PowerShell brace is read both ways (model M6).** Every brace ends a command in one reading and stays in
  its word in the other; the reading in which more commands act stands for the segment, the split one on a tie (its
  operands carry no brace, so the scratch exemption holds). It is the device the spec already uses for `#`. The
  critic's G2 text (a `}` ends a command only before a shell word or a block) fixed its three inputs; the two
  readings fix them too and count three forms G2 left silent (a block after an option, an empty block before
  `else`, a case of `switch`), in ten fewer lines. Cost, erring red: a block that is only stored or printed is
  counted. Undo: `blocks` and five lines of `programs`; three test rows. Corrected by D24.
- **D23. The re-spec is written here and read by a plan critic before any code.** By COORDINATOR (Delegation and
  roles) a spec edit between attempts is a spec like any other, and two spec rejects are that rule's own detector:
  revision r2 went to the builder with no plan review. r3 is two rules inside one file, below the designer
  threshold, so it is drafted here (journal: `dispatch_skipped`, `designer:`); its texts were run in a scratch clone
  first (DoD 160 passed, seven mutants killed). Then one fresh builder and a critic re-review of its diff. Undo:
  none needed.
- **D24. The plan critic's blocker on r3 is taken whole; no second plan pass.** Verdict
  `forge/specs/reviews/t-11118NCK-retro-destructive-plan-r3.md` (blocker, cause spec): both rules of D21 and D22
  were not right yet. A brace pair that opens and closes inside one word (`"${d}/x"`, a GUID in a registry path) is
  an operand, not a block: the first draft counted such removals 0 (1,043 of 20,000 generated forms fell below head
  82e9cc1e). And a secret may stand in the words AFTER a shown word, which belong to another command, in a URL whose
  `@` was cut off, or in the directory. The corrected rules: every brace ends a command save a pair glued into a
  word; the detail line ENDS where another command's words may begin (a substitution, what a find runs, a comment,
  a PowerShell block's brace), each word before that shows nothing after an `=` or a URL's scheme, and an uncertain
  directory is `?`. Cost taken: a URL no longer shows its host, and what a find runs is not named. The critic ran
  its texts together (DoD 162 passed, 20,000 forms none lower, 61 secret forms none shown, 13 mutants killed); the
  Lead re-ran them in its own clone (162 passed; 73 secret forms, none shown). The fixes refine two rules and change
  no architecture, so by COORDINATOR (Critic gate) the Lead checked them and no second plan pass runs; the code
  re-review reads the builder's diff against them. One form now counts lower than on 82e9cc1e and is a named
  residual: `ri -r /tmp/t9/x "}b"`. Undo: none needed.
- **D25. A third reject line on the builder's task records the plan verdict, though no builder round was run.**
  The r3 draft was this session's own (D23), so its rejection is written where the draft was journaled, on
  t-11118NCK, with the note `no builder round`; and the spec the designer's task was accepted with gets a
  `defect_found` line on t-11117NCK (I3 as a list, no PowerShell model). Fix rounds of the builder actually run so
  far: one. Undo: none; the journal is append-only.
- **D26. The third code verdict is taken whole, and its rule is the stopping line of the PowerShell model.** Verdict
  `forge/specs/reviews/t-11118NCK-retro-destructive-code-r3.md` (blocker, cause spec, on df63dc3c): the secret rule
  holds; one finding in M6: a word that is one brace pair, and nested pairs, were read as blocks. Judged as a task
  again: the cause is one fact, the hook's tokenizer drops quotes, so a quoted brace cannot be told from a block's.
  The rule now says where that fact is decided and where it is not: braces that pair inside one word are the
  word's; a word that is exactly one pair is read both ways (R4); a brace that does not close in its word is read
  as a block's, and a removal lost that way is a residual named by this cause, not by a form. A quote-aware
  tokenizer is the hook's to change (`forge/hooks/`, another node's zone), and is not built here. The critic wrote
  and ran the texts (163 passed; 72,000 generated forms, none below 82e9cc1e without a lone brace); the Lead re-ran
  them. No separate plan pass: the spec text is the critic's own, and the re-review reads the builder's diff
  against it. This is the builder's third fix round of a ceiling of four. Undo: none needed.
- **D27. The fourth code verdict (fit_with_fixes) closes the review; its one fix is a last round checked by the
  acceptor.** Verdict `forge/specs/reviews/t-11118NCK-retro-destructive-code-r4.md` on 8ddc20d2: nothing blocks;
  J1 changes one operand of one test row so that the three-deep bound of the brace pattern has a killing row. No
  product logic, so by COORDINATOR (Acceptance, the border rule) a fresh builder makes it and this session, above
  the builder's tier, checks the fix diff itself: no further critic pass. It is the fourth and last fix round of
  the card's ceiling. Undo: none needed.
- **D28. The review by a critic of another vendor is not owed here.** The rule landed on main during this session
  (skill page `other-vendor`): it is owed for a spec of an idea with a goal document, a piece cut into more than
  four nodes, and a release. This card is one node with no goal document. Undo: the Architect may order one.
- **D29. Main was merged into the branch to get CI back.** After main moved by 33 commits the pull request could
  not merge on the host (the work list, which only the local merge driver joins), so no CI run started for three
  pushes. `git merge origin/main` in the session branch (BOOT, the CI line) fixed it. Undo: none needed.
- **D30. The code is accepted on the fourth verdict and the acceptor's own check of its one fix.** Journal
  `accept` on t-11118NCK by the Architect's model: the witness is the narrow test command, `163 passed, 293
  deselected`, run in the clean task tree at fdad9272; the fix check is
  `forge/specs/reviews/t-11118NCK-retro-destructive-code-r4-fixcheck.md` (border 0; the changed row fails when the
  brace pattern is cut to two levels). The branch was merged into the session branch after the accept, the record
  L-677NCK set done, the builder worktree and branch removed in the same move. Undo: revert the merge commit.
- **D31. The seven review files stay under `forge/specs/reviews/` and no `--for owner` record is opened.** The spec
  and this file cite the reviews by path, and the Architect reads them with the pull request; moving them to
  `forge/archive/` belongs to whoever merges. The task named this file as the one carrier of the forks, read by the
  Architect, so a second record for the owner would repeat it. Undo: the Architect opens the record or moves the
  files.
