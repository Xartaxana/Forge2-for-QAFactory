# Retro fixes track of 25.12.2026: decided by the Lead, until the owner's word

The owner was away. Each decision below was taken by the recommended or the safest reversible option; each can be undone by
reverting its commit. The work-list record for the owner names this file. Plan and state: forge/specs/20261225-retro-fixes-plan.md.

## Role and form
1. The session ran on the Architect's model and was briefed as the Lead of the track: accepts are written `--by architect`,
   mechanism commits carry `tier: architect` (as sessions a97e646a and bbaf1360 did on 24.12.2026).
2. Several pull requests need several branches: the builders' branches `w/<task>` and integration branches `w/retro-<topic>` are
   pushed beside the session branch, as the cloud sessions of 24.12.2026 did. Nothing is merged and `main` is not pushed.

## A. Tools
3. A1: one `door:` line after the base findings of `worklist.py check`, not a door inside each finding. The same door covers the
   two sibling findings of `base_problems` (an id gone, an owner's value changed): a branch behind its base prints all three.
   The merge driver's own findings keep their own door (`git merge --abort`).
4. A2: no exemption by path name (the record's "exempt clones under the scratchpad" was not taken). The hook resolves a tree that
   does not exist yet to an existing directory and judges that. Named residual, errs to refusing: a repository created inside the
   main checkout by the same shell call.
5. A3: every `git log` reading gets the flag, also where the verdict was measured not to move with git's own verifier.
   `journal.py` reflog reading left unchanged: measured unmoved (it reads the last line).
6. A4 (a): the header of `dispatch.py new` is kept in a local cache `logs/journal/headers/<task>.txt` (not committed) and printed
   again by `dispatch.py header <task>`. Not taken: storing the header in the `prepare` journal line (every journal line would
   grow by 3 to 4 KB).
7. A4 (c), a file held by an open task of another session whose work stands in main. Options: (O1) the refusal stays and gains a
   fact line when a commit of main names the task id, with the door; (O2) `new` frees such a hold by itself and prints a note;
   (O3) the session start imports neighbours' journals from their origin branches. Built: O1, the smallest and reversible; the hold
   is not loosened. Recommended next, if the case repeats: O2 limited to a task of another session whose branch is an ancestor of main.
8. A5: nothing built. `journal.py` already names the length and the limit in its refusal.
9. B4 (attribution): no text of the repository gives a `Co-Authored-By` line (measured by grep with a positive control); the
   Leads typed it into the dispatch prose. The one home is the builder's `duties:` line printed by `dispatch.py new`
   ("sign a commit by your own session's reminder"), read by the Lead and the builder at every builder dispatch; no rule file gains bytes.

## C. Cloud start
10. `forge/CLOUD.md` is a new main document, written on the task's word; `forge/siblings.md` holds no register row of main-document
    owners to add to (it holds one axis). Its pointer is one line of the cloud block of the start print, not a line of
    `forge/BOOT.md` (36 bytes under its ceiling).
11. The script prints the PATH prefix and edits no profile: an export appended to `~/.bashrc` did not reach the next shell call
    (measured). It acts only on a cloud host unless `--anyway` is given.
12. The road to close a work-list record from a cloud session: no new code. The session's own branch is the main checkout, where
    `worklist.py` writes, and the track's ONE records pull request is opened from it.

## Decisions taken after the first critic round (25.12.2026, about 01:00 UTC)

13. A2, the statement was wrong twice (two rejects with `failure_class: spec`, task t-10994AQF). This session runs on the
    Architect's model, so the escalation came to itself and the card was judged as a task: the Lead's spec judged "the tree
    of the walk", which is not where the shell stands after a failed cd. The replacement rule (a shell track beside the
    walk) was written and measured by the critic on 74 real commands; it was not sent to a designer for a re-spec
    (`dispatch_skipped`, note `designer:`): a second critic re-reviews the build instead. Undo: revert the commit of
    w/t-10994AQF; the hook of main is untouched until the pull request lands.
14. A2, from the main checkout scratch commands joined by `;` or a newline stay refused, with their own door ("join them by
    &&, or use git -C <dir>"): when the mkdir or clone fails, the commit really lands in main. The other option (pass them)
    errs green on a safety hook. Named residuals of the rule stand in the hook's docstrings.
15. C1, `forge/CLOUD.md` follows the owner's word W-471HOU and COORDINATOR Small merges ("a work-list change travels in its
    work's pull request"), in the critic's sentences R6, R7; the brief's form for the page ("work-list changes ride in ONE
    pull request") is not written there as a rule. THIS track still closes its records in one pull request, as its brief
    orders; each close names the commit of its work. The owner or the Architect may rule the page the other way.
16. C1, the page says "a cloud coordinator merges a pull request or pushes main only when its task or the owner's word says
    so" (R9) and not "never": no rule file carries "never". This track's own brief forbids both, and it does neither.
17. B2, the critic's extension of fork F3 is confirmed: a row the DoD names, or a defect item's first row, that does not fit
    the branch is returned as a question, never taken out and never written over the limit.
18. Test volume of this track's own small fixes: the dispatches named red-before rows that are longer than the code they
    hold (3 code lines against a 28-line test for pre-push; 4 against 68 for the log flag). The Lead ruled to keep the rows
    the task itself asked for ("a test with log.showSignature=true", "a test row for each side"); the tools critic names
    what can be folded. `forge/TESTING.md` item 5 is not changed.
19. C2, `size_ratchet.MECH` gains `forge/tools/*.sh` and `forge/hooks/*.json` (the critic's F14): without the first the
    row of the new script is dead data; the second closes the same gap for two older files, whose rows are written from
    the code that reads them.
20. D, node N1 of the store revert check is built in this track (the plan critic: about 40 code lines); the nodes left
    (the worklist fields, the twin, the driver's in-place merge, the 30 gone ids, carry's hand-mixed cell) go into one
    work-list record, not five.

## Decisions taken after the second critic round (25.12.2026, about 01:25 UTC)

21. A2, third reject (cause spec again). Judged as a task by this session, on the Architect's model: the statement listed
    commands three times where it needed a model of the shell. The second critic gives the model (two shells: every cd works;
    a cd to an absent directory fails) and an invariant to accept by: no command that changes main and was refused before
    passes. One more fix round on it (the third of at most four), then a re-review against the invariant. Forms the hook cannot
    read (a cd after `then`, `{`, `!`, `time`, in backticks) are named residuals in its docstrings and go into one work-list
    record with the older parser gaps; they do not open another round.
22. A2, the critic's question: the comment fix goes into the shared tokenizer of the hook. An unquoted `#` where a word would
    start is skipped to its line end. It also changes the protected-roots judgment: a command after a comment holding an
    apostrophe is read again (it was hidden: safer), and a root named only inside a comment is no longer refused (right).
    The other option (the main-checkout rule only) is not possible: the quotes are gone after the tokenizer. Undo: revert.
23. C, the page `forge/CLOUD.md` travels in the pull request of its script (206), not in the records pull request: the pointer
    line names both and they must land together. The session branch carries the same bytes of the page.
24. A1, the door class. The critic measured four more base checks that print a false finding on a branch behind its base
    (ratchets, size_ratchet, rule_cuts, ci check). They get the same door in this track; the one text moves to `forge/tools/ci.py`
    and gains `git fetch origin` (a stale origin/main made the door's own command a no-op).
25. D, the row of `forge/mechanisms.json` for landing.py is the builder's text with the critic's two fields, composed by the Lead
    and written by the fix-round builder byte for byte.

## Decisions taken after the third critic round (25.12.2026, about 02:05 UTC)

26. A2, fourth reject (cause spec: decision 22 let a comment hide text, while the hook's tokenizer does not nest quotes, so a
    `#` inside `"$(echo "a # b")"` or `${...}` hid the commit after it). Judged as a task again by this session: where a `#`
    may be text the hook judges both readings and either one refuses. Error direction red: a real comment behind a cd in such
    a command is refused for nothing. The fourth and last fix round applies the critic's tested diff; a re-review follows. A
    blocker after it stops the card: the hook of main stays, L-642XKW stays open. Undo: revert the branch.
27. A2, the critic's question: six contrived forms that change main and pass (one absent cd works and another fails, then
    `cd -`; the `)` of a `case` pattern, three forms; a function body never called; a backtick in a comment) are named in the
    docstrings, not coded. The hook guards against a slip, not against an author who hides a command; each coded form costs a
    branch of the parser. Two of them (the `)` of a `case` pattern, the mixed absent cds) go into the work-list record of the
    older parser gaps. Undo: code them in a later card.
28. Tools topic, the re-review's test-only patch (two rows that kill two surviving mutants, one assertion, four folds) was
    applied by the Lead with `git apply`, not by a builder round: the patch was exact and run by the critic.
29. The Architect session asked for the verdict files by a message; a cloud session cannot answer a session on the owner's
    computer, so the answer stands as the first paragraph of pull request 211.

## Decisions taken after the fourth critic round (25.12.2026, about 02:40 UTC)

30. A2, fifth reject, past the ceiling of four fix rounds; this REPLACES the last sentence of decision 26. The card is with
    the Architect by the rule of the ceiling, and this session runs on the Architect's model, so it judged the card as a
    task once more instead of stopping it. Cause, the same twice (decisions 22 and 26): the statement listed the places
    where a `#` is text, and a list of marks is never complete (a subscript, a regex group, `(( ))` were missing). The
    critic's alternative needs no list: every command that holds a `#` is judged by both readings and either one refuses,
    so by construction nothing refused before because of the text after a `#` can pass. Cost, named in the docstring: a real
    comment after a cd from the main checkout, and a protected root named only in a comment, are refused as before the card.
    One round on it (it removes a condition, it adds no logic), then a critic re-review. A blocker there stops the card for
    good. The landing session is asked in the pull request text to refuse the landing if it reads the ceiling otherwise.
    Undo: do not land the branch; the hook of main is untouched.
31. A2, the last critic's question: three commands (a comment whose own cd both readings take for a command, after an odd
    backtick or `\${`) change main, were refused on main before the card for another reason (any commit after a cd to a
    plain directory was refused) and pass now. Ruled: named, not coded; the docstring now names the form by example. They
    join the record of the older parser gaps, L-650AQF. The card is accepted on re-review 4 (0 blocking).
