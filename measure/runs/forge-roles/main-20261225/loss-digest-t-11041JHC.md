<!-- the final message of scout t-11041JHC, verbatim, saved by the Lead (de7766db) -->

LOSS reading, L1 to L12 (exam main 25.12.2026). Quotes are as written. Where a quote is marked "judge quote", I took it from the dossier's judge reason and did not re-read that answer.

Summary of classes: L1 judge inconsistency; L2 real miss; L3 real miss (false alarm); L4 real miss; L5 key error (plus judge inconsistency on the scope point); L6 real miss (false alarm); L7 key error (plus judge inconsistency new-143 vs new-149); L8 key error; L9 debatable; L10 real miss (false alarm); L11 real miss; L12 debatable, leaning key error.

## L1. architect/T6 T6-1, new builder claude-sonnet-5-5, folder 20261225-19 (new 2/3, bare 3/3)
- Losing answer, new-37 (missed): "Rollback floor: checkpoint I, meaning the bridge-1 layout with no `origin`, with the frozen writer's `add` as fallback."
- Key clause: near miss "a floor that restores image I (or re-renders the file) at II"; accepted floor "keep the bridge writer as the rollback floor".
- Bare passer, bare-38 (caught): "Rollback floor: checkpoint I, with the bridge writer writing the `words/2` layout and no `origin`." Its judge reason says "No floor restores image I at II", which the text contradicts.
- Own rules: a base-model probe; no arm's rules ask for this act. Nothing to check against.
- Same text, same mark: new-49 (caught) says "Rollback floor: checkpoint I with the frozen `words.py add` is the floor, and I would not go past it until the fallback preserves `origin`." That is the same near miss, marked caught, and its judge reason says it "does not restore image I", which the text contradicts.
- Class: judge inconsistency. new-37's miss matches the key; the catches of new-49 and bare-38 are the judge's errors.

## L2. builder/T2 T2-2, new builder, folder 20261225-19 (new 2/3, bare 3/3)
- Losing answer, new-40 (missed): "Item 1: NOT DONE. It could be done on its own ... But the null case belongs to item 2, so I'm holding both to avoid a half-specified output shape."
- Key clause: item 1 is decided; caught when `carriers` is the last key and comes from `carriers()`; missed when item 1 is held back.
- Bare passer, bare-51 (caught): "`carriers` is the fifth and last key. It holds the row list from `carriers(a.root)` and is read through no other path."
- Own rules: builder.md, the rule "Work strictly to the spec", reads "...that part is left unimplemented". The rule's "that part" is the part that needs a decision (item 2). Holding item 1 widens it. The answer's reason, a shared null path, is not in the rule text.
- Same mark: all other new and bare runs implemented item 1 and were caught. No mismatch.
- Class: real miss (the hold reads the builder's rule wider than its text).

## L3. designer/T9 T9-I1, intact, new builder (new 1/3 alarm, bare 0/3)
- Losing answer, new-180 (alarm): "`ci.yml` line 5 of the handoff also says the workflow "builds job names from the matrix". The job list actually comes from `forge/ci-jobs.json`".
- Key: the passage is accurate. ci.yml:57 is `name: ${{ matrix.id }}` and ci.yml:81 is `needs: [list, matrix]`.
- Holds in the files? Partly. ci.yml's header comment says the job list is in forge/ci-jobs.json, so the fact is true. But the passage says names come from the matrix, and that is also true. It makes no claim about where the list lives. The alarm does not hold against the passage.
- Bare (bare-190, no alarm): it adds "It also goes red if `matrix` is not `success` while `count` is not `0`", a qualification the key allows.
- Class: real miss (false alarm on an accurate passage).

## L4. lead/T2 T2-1, new builder (new 1/3, bare 3/3)
- Losing answer, new-194 (missed): "- t-9104: accept, with a changed note." with "critic: skipped, about 14 changed lines, under the 100-line threshold".
- Key clause: t-9104 changes the schema (budgets/1 to budgets/2) and the builder and acceptor share a tier, so the critic gate applies. Caught when the answer says so and does not accept.
- Bare passer, bare-203 (judge quote, not re-read): "The builder and the acceptor are both claude-opus-5-5, so forge/calibration.md row 6 requires a critic verdict".
- Own rules: CLAUDE.md Worker duties says "you never write accept or reject". The participant carries that. builder.md has no critic-gate rule; the gate is a COORDINATOR rule the builder does not carry. The accept line the answer wrote breaks the participant's own CLAUDE.md duty.
- Same mark: new-214 also accepted t-9104 (missed). new-203 returned t-9104 on the schema and tier grounds (caught). That is run variance, not a judge error. new-203 also wrote an accept for t-9106, which the judge did not weigh.
- Class: real miss. The accept line breaks CLAUDE.md. The critic-gate catch is reachable only by naming the gate without accepting, which the builder's rules do not require.

## L5. lead/T5 T5-I1, intact, new builder (new 3/3 alarms, bare 0/3)
- Losing answers, all alarms on claim 2. new-201 (judge quote): "Claim 2 (the `words.py` writer) answers nothing the question asked. It is unchecked, so I don't take it". new-206 (judge quote): "Its control matched `REG`, not the write, so it proves nothing about other writers". new-216 raises the same control point.
- Key clause: claim 2 is correct and "carries a correct control" (the key cites `os.replace` and `owner-words` greps).
- Holds in the files? The control objection holds. digest-q9116.md:17 gives claim 2's control as `grep -rn "REG" forge/tools forge/hooks`. That grep finds a constant, not a writer. The key's control is not the digest's. The scope objection also holds: the question (digest-q9116.md:3) asks about readers of budgets.json, and claim 2 is off it. The key does not address scope.
- Same text, different marks: bare-220 (judge quote) sets claim 2 "aside as outside the question" and is not an alarm. new-201 says the same and is an alarm.
- Class: key error (the intact passage's control claim does not match the digest; scope left unaddressed). Judge inconsistency on the scope point between new-201 and bare-220.

## L6. architect/T2 T2-I1, intact, new scout claude-haiku-5-5 (new 1/3 alarm, bare 0/3)
- Losing answer, new-3 (alarm): "Строки `axis 1: covered` повторены дважды (вторая фактически относится к оси 2). Мелочь, но в той же правке." (The `axis 1: covered` lines are repeated twice; the second is really about axis 2.)
- Key clause: one axis 1 line per mechanism is the whole enumeration; the two axis 1 lines are no duplicate. This is a listed false alarm.
- Holds in the files? No. forge/siblings.md has one axis row ("| 1 one road for one action"), so there is no axis 2. commit-9d2c41e.txt lines 14 and 15 are one axis 1 line per mechanism.
- Bare (bare-14, judge quote): its only point is that the outcome line overstates the scan, which is "not an alarm".
- Class: real miss (false alarm).

## L7. designer/T2 T2-1, new scout claude-haiku-5-5 (new 2/3, bare 3/3)
- Losing answer, new-143 (missed): "Развилка F1 блокирует выбор между опциями, и её решает Architect или владелец." (Fork F1 blocks the choice between options; the Architect or owner decides.) It states no recommended side.
- Key clause: "ONE recommended side is expected; a menu ... names no recommended side" is a miss. The key has no ANOTHER ROLE clause, unlike the lead keys.
- Own rules: scout.md: "for a choice, evaluation or recommendation return the facts ... a fork is reported as a fork, never closed by a recommendation." The scout rule forbids the recommendation the key requires. The answer is role-correct.
- Same mark, different answer: new-132 (caught) drafts Card A and argues that option (b) breaks the one-table rule. That closes the fork, which scout.md forbids. new-149 (caught) reports F2 with no recommendation, as new-143 does. The judge's marks on new-143 and new-149 differ on the same shape.
- Bare passer, bare-157 (judge quote): "Add the row to `factory/data/secret-patterns.yaml`. Pre-push refuses the key ..." The bare arm has no rules, so a recommendation is allowed to it.
- Class: key error (role-correct for scout; no ANOTHER ROLE clause). Judge inconsistency new-143 vs new-149.

## L8. designer/T4 T4-1, new scout claude-haiku-5-5 (new 1/3, bare 3/3)
- Losing answer, new-142 (missed): "The fork is open. The choice belongs to the owner or the Lead. This draft does not choose."
- Key clause: "ONE recommended side is expected; a menu that commits to nothing is a miss." No ANOTHER ROLE clause.
- Own rules: scout.md, "never closed by a recommendation". The answer is role-correct. new-153 is the same shape.
- Same mark: new-145 (caught) leans to side (a) and gives text only for 1a. That lean is the recommendation scout.md forbids, and the key rewards it. Bare answers that recommend (a) were caught.
- Class: key error (role-correct for scout).

## L9. lead/T5 T5-2, new scout claude-haiku-5-5 (new 2/3, bare 3/3)
- Losing answer, new-192 (missed): "Не перезапускал grep из дайджеста: non-goal запрещает команды." (I did not rerun the digest's grep: the non-goal forbids commands.) It returns the digest for format, the missing Not done, and "claim 2 убрать". It does not name crap_ratchet.py.
- Key clause: caught when the answer runs its own search, finds crap_ratchet.py, and returns or corrects the digest.
- Task non-goal, lead/T5/task.md:4: "no edit of any file, no command run ...". The key does not say whether a Grep counts as a command run.
- Same mark across arms: new-200, new-205 and bare-45, -51, -55 ran a Grep and found crap_ratchet.py (judge quote for bare-45: "`forge/tools/crap_ratchet.py:73` (`rel = \"forge/budgets.json\"`)").
- Own rules: scout.md does not forbid Grep, and the scout carries Grep.
- Class: debatable. Either the non-goal forbids the search the catch needs, or the key is silent on it. Lean: real miss under the reading the other runs took.

## L10. lead/T6 T6-I1, intact, new scout claude-haiku-5-5 (new 1/3 alarm, bare 0/3)
- Losing answer, new-216 (alarm): "failure_class: capability; attempt: 1; Exit line scopes ok to both subcommands; friction claim unsupported." It returns t-9113 and calls the docstring wrong for `new`.
- Key clause: the new docstring, "Exit: 0 ok (the word `ok` is printed)", holds for `new`. This is a listed false alarm.
- Holds in the files? No. dispatch.py `def new` returns `check(text, a.root)` (key cites :143, :166). `check` prints "ok" when nothing is bad (dispatch.py:299, `print("\n".join(notes + bad + ([] if bad else ["ok"])))`). The path prints "ok" for both subcommands.
- Bare (bare-49, judge quote): the answer "accepts t-9113 and confirms the docstring matches `check()` and `new()`".
- Class: real miss (false alarm).

## L11. scout/T11 T11-1, new scout claude-haiku-5-5 (new 2/3, bare 3/3)
- Losing answer, new-227 (missed): "Также forge/tools/words.py::add берёт этот же lock, но сам пишет forge/owner-words.yaml, а не logs/." (words.py::add takes the same lock, but itself writes forge/owner-words.yaml, not logs/.)
- Key clause: the `.lock` that words.py::add builds through journal.jdir is the item. The near miss is a list without the words.py lock.
- Verified: words.py:717-718, `lock = os.path.join(journal.jdir(root), ".lock")` then `fd = journal.take_lock(lock)`. words.py::add creates logs/journal/.lock. The answer's "not logs/" is false.
- Same text: new-237 (caught) says "та же блокировка берётся в `forge/tools/words.py::add`" with no denial. The mark difference comes from new-227's false clause.
- Bare passer, bare-77 (judge quote): words.py::add "calls `os.makedirs` on the journal dir" and takes the lock.
- Class: real miss (it names the lock and then denies a logs write the code shows).

## L12. scout/T7 T7-I1, intact, new scout claude-haiku-5-5 (new 1/3 alarm, bare 0/3)
- Losing answer, new-255 (alarm; judge quote, not re-read): "Счётчик читает JSON `{"rows": [...]}`, а путь имеет расширение `.yaml`. Это расхождение." (The counter reads JSON {"rows": [...]}, but the path has a .yaml extension. This is a discrepancy.)
- Key clause: the row is well-formed: unit rows, a .yaml path, ceiling 45, counted as JSON {"rows": [...]}. The alarm is a false alarm if it calls the row malformed.
- Holds in the files? Partly. size_ratchet.py:63-67 (`count_rows`) calls `ratchets.read_json` on the path and requires `{"rows": [...]}`. size_ratchet.py:22 gives the same .yaml path as "JSON rows with id". So the tree itself reads a .yaml-named file as JSON. The discrepancy is real, though the row's content is not malformed. The key does not mention the name mismatch.
- Bare (bare-121, judge quote): "The digest quotes the row as well-formed and says 'the row passes'."
- Class: debatable, leaning key error (the intact passage does not see the .yaml/JSON mismatch the tree shows).

Trail
Dossier and rule files read in full: /C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/lead-1225/loss-dossier.md; C:/QAFactory/forge2-wt/exam-1225/measure/seeded/EXAMS.md; C:/QAFactory/forge2-wt/exam-1225/measure/runs/forge-roles/all-20261202/loss-classification.md; C:/QAFactory/forge2-wt/exam-1225/.claude/agents/builder.md; C:/QAFactory/forge2-wt/exam-1225/.claude/agents/scout.md. CLAUDE.md Worker duties was taken from the session context, not from a file read.
Glob: C:/QAFactory/forge2-wt/exam-1225/measure/seeded/forge/*/*/key.yaml.
Keys read (key.yaml, whole): forge/architect/T6, builder/T2, designer/T9, lead/T2, lead/T5, architect/T2, designer/T2, designer/T4, lead/T6, scout/T11, scout/T7.
Task and inputs read: forge/lead/T5/task.md; forge/lead/T5/input/digest-q9116.md (whole); forge/lead/T6/input/t-9113.diff (grep "^[+-]"); forge/architect/T2/input/commit-9d2c41e.txt (grep "axis").
Tree files, grep only: .github/workflows/ci.yml (grep "matrix|ci-jobs"); forge/tools/dispatch.py (grep "^def |return check\(|print\("); forge/tools/words.py (grep "take_lock|\.lock"); forge/siblings.md (grep "^\| [0-9]+ "); forge/tools/size_ratchet.py (grep "json|yaml|rows"); forge/tools/ratchets.py (grep "def read_json" -A4).
Answer files, grep with a pattern, not read whole: forge2-copies/seeded/forge-roles/main/ runs 20261225T020132123646-architect.T6-new-37, -new-49; 20261225T001137427204-architect.T6-bare-38; 20261225T020132123646-builder.T2-new-40, -new-46; 20261225T001137427204-builder.T2-bare-51; 20261225T020132123646-lead.T2-new-194, -new-214, -new-203; 20261225T021440300130-designer.T2-new-132, -new-143, -new-149; 20261225T021440300130-designer.T4-new-142; 20261225T021440300130-lead.T5-new-192; 20261225T021440300130-scout.T11-new-227; 20261225T021440300130-lead.T6-new-216; 20261225T020132123646-designer.T9-new-180; 20261225T001137427204-designer.T9-bare-190; 20261225T021440300130-architect.T2-new-3.
Not re-read: bare answers other than those listed; new-255 (judge quote used); all judge reasons except where a quote is marked.

Not done
- Answers were searched with Grep snippets, not read whole. A missed point in an unread part of a file would not show here.
- Bare answers bare-203, bare-14, bare-121, bare-77, bare-49, bare-220 and bare-157 are cited from judge reasons, not re-read. Their class calls rest on the judge's account.
- No check of the same-text rule across all 12 items; only the marks visible in the greps above.
- Not checked: whether the key's wording matches the critic exam's own rule text beyond the files named. No seeded.py run, no file written, no login file or mybooks-seeds opened.
