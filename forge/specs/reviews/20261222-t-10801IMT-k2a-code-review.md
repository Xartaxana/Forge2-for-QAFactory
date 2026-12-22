# Code review of node K2a (t-10801IMT), diff d901a771..576d81ff, critic t-10802IMT, 22.12.2026

## Verdicts

- K2a: fit_with_fixes -- an existing store reads whole and nothing blocks; one lost refusal, one untested branch and a function with no job left are to be settled before the merge
- Q1 existing store: fit_with_fixes -- all 15 removed keys read, list, reach a stage and end by id; a new value for one no longer replaces the old (finding 3)
- Q2 broken store: fit_with_fixes -- going on is right for every command but `record` (finding 1); the line's `until then` misleads (finding 4)
- Q3 install over a broken store: fit -- install succeeds in silence; the person sees the line at the first store command
- Q4 ticket id constant: fit -- no change for any project: the old code read the package default, never the stored value
- Q5 tests that left: fit_with_fixes -- the rules that stay are pinned; the new line is pinned on one road only (finding 2)
- Q6 what else can go: fit_with_fixes -- installRedactor and its test (finding 5), one weak test row (finding 6)
- Q7 factory/RULES.md walk: fit_with_fixes -- "a safety refusal stays a refusal" is met only with finding 1
- Tests: fit_with_fixes -- probe: 1 killed, 2 survived (findings 2, 5)
- One road: fit -- no language, project or harness name enters a mechanism
- Factory node: fit -- `project differs` and `free agent` are answered in the draft's card K2; nothing reads a harness name
- VARIETY: fit -- an unknown key reads as a note, never a block; the English default of documents is unchanged
- DUPLICATION AND CONSISTENCY: fit -- the second store reader is gone; what is left is in finding 6
- CODE QUALITY: fit -- no long or nested function added; no dead caller found by grep of each removed name

class completeness: walked the commands over the store (knowledge, journal, record, exit_check, collect, free, dashboard, host_adapter, install); broken-store forms: null, empty, folder, over 1 MiB, doubled key, null events, wrong type, BOM, bad seq, a key split by U+200E and by U+200B.

## Findings

None blocks. All are for this round.

1. **`record` lost a refusal, and going on can shut a story (factory/cmd/factory/record_cli.go, recordCommand).** Run: own pattern `ZORK-[0-9]{6}`, story S-1.
   - Healthy store: `record pause --reason "token ZORK-123456 leaked"` is refused.
   - Broken store, old binary: every `record` command is refused. This head: exit 0, and the secret stands in stories/S-1/record.yaml.
   - Store repaired: `record load` and `record resume` both say "secret detected: mask the value before recording it". No command opens the story again.

   The other roads are not shut this way: free goes on after the repair, and the journal skips the line. `dashboard` also newly goes on; its page is rebuilt.
   Fix (tried, green; adds 3 lines of logic): before `runRecord`, `if _, err := knowledge.SecretPatterns(s); err != nil && a.action != "load" && a.action != "check" { return err }`. Limit: after `move knowledge.yaml aside` the store is empty and readable, so record writes again until the pattern is recorded. Not a blocker: this build runs no flow, and the person is warned.

2. **The last commit's new behaviour has no test (cmd/factory/project_test.go, TestApprovedStoreAndPrepare).** The mutant `err != nil && records` survives, so the line could vanish for `knowledge`, `record`, `dashboard` and `exit_check`. Fix (tried): in the same test run `exit_check` over the broken store and count `not your own` == 1. No logic.

3. **A new answer for a removed key leaves the old row beside it (knowledge.go, set and Ending).** Store: `docs_place: qa/reports` from their answer. The stage writes `{key: docs_place, value: qa/new, source: answer:T1/2}`. On d901a771 KN-1 is replaced. Here KN-1 and KN-2 are both live, and a stage gets both as their answer. The briefs invite this write: a key row is allowed for "a key a knowledge row of this brief already carries", and the note prints as `KN-3: docs_place: qa/reports`. `stale KN-1` with the new answer works. Fix, text only, not tried: in the four places of data/assignments.yaml name the living keys ("another commands., stand. or areas key a row of this brief carries"), so any other row takes the stale road the next sentence gives. K2b may carry it. The two stores in measure/free-path hold no removed key.

4. **"until then" reads as "until the file is moved aside" (cmd/factory/project.go, prepare).** Moving it aside removes the patterns and the warning together. Fix (tried): "until your own secret patterns are recorded again only the shipped ones are masked, not your own". The comment's "every command says so" is untrue for `host_adapter`, which never calls prepare: say "every command but host_adapter". No logic.

5. **installRedactor has no job left (cmd/factory/project.go).** It masked a stored key echoed by CheckWork. Install now reads no stored text; its refusals name the typed path, package file names and fixed words. With no secret table it hides the real reason. The mutant passing `nil` instead survives: the rewritten test calls the helper, not the command. Fix (tried, green): `report(install.Run(...), nil)`; the function and TestInstallReportRedactsStoredKey leave (about 15 code lines out). The lost U+200E case is still pinned in local/store_test.go and knowledge_test.go, and a binary run masks both split keys.

6. **Leftovers, no logic.**
   - forge/FACTORY.md:316 still calls `test_timeout_s` a knowledge key.
   - free/brief.go, comment of Unavailable: "the executable's start warning" is now the warning of every store command.
   - dashboard/page_test.go, TestPageNamesNoDocumentLanguage pins an absence; it is the weakest new row and can go.

## Seam and class notes

- Printed once: yes for every command except `knowledge`, which prints the reason again as its own refusal. Leave it: hiding one needs a branch.
- A pending mark that no schema field names is no longer reported (walkPending's `ghost` row). The draft ordered it, and both marks are named by fields today.
- Exclusion that stays: `ticketPrefix = "LOCAL"` in journal/tickets.go. Carrier: W-693IMT F6 (a); door: `--story`, `--ticket`.
- No AR-n is named in the commits; the draft's section 1 names the touched rules by heading, and I found no starved reader.

## Spot-checks

- Old binary, 19 rows over all removed keys, then `work_root` added by hand: the old binary refuses the file, this head reads it. Upgrade by `install`: exit 0. After five more writes the first 21 events are equal.
- Planner brief of a new request: 10 answered rows whole (docs_place, evidence_place, doc_language, caps among them), 19 project rows in the index, the area row counted.
- Found rows KN-11 and KN-20 end by id, no longer by key; an answered row is refused at the command line (ruling on K1).
- Rules that stay: secret patterns gate in TestFileDoors, 1 MiB in TestStoreReadBound, table checks in TestKeyTable.
- Removed names: grep over factory, measure/tools and forge finds only tests, `stages.yaml` parallel_max (another field) and FACTORY.md:316. Positive control: the same grep finds those.

## Trail

- Read: the diff whole; the knowledge and install packages, cmd/factory's project, record_cli, exit_cli; parts of tickets, brief, save, run; the draft's sections 1 and 3; the rulings; RULES.md headings the diff touches.
- CI, read only: run 50970929269 on 576d81ff, success.
- Control on a clone of 576d81ff: `go vet` ok; cmd/factory, knowledge, install, rows ok. journal: TestStoriesAndUnwritable fails on "symlink ... A required privilege is not held by the client", on d901a771 too: this machine.
- Probe (forge/tools/mutate_once.py --root, clone clean before and after): installRedactor to nil `outcome: survived`; `&& records` in prepare `outcome: survived`; the secret gate off `outcome: killed`.
- Fixes 1, 2, 4 (the line) and 5 tried together in the copy: cmd/factory ok; the diff is scratchpad/t-10802IMT-1/fix.diff.
- The write guard refused `git add` twice in my scratch copy, so the probe tree is a plain clone; nothing was staged.

## The Lead's walk of the fixes (22.12.2026, over 576d81ff)

- fixed 1, 2, 4, 5: the review's own tried diff as it stands (record_cli.go::recordCommand, project.go::prepare and installPackage, project_test.go).
- fixed 3: the four sentences of assignments.yaml and the briefs' golden: a key row is for another `commands`, `stand`, `areas` or `secret_patterns` key the brief carries. secret_patterns is named too: a text row would mask nothing.
- fixed 6: FACTORY.md's timeout row names the unbuilt tool's card; brief.go's comment; TestPageNamesNoDocumentLanguage is gone.
- The one piece of logic (finding 1, three lines) was written and tried by the critic; nothing is added to it.
- Decided by the Lead, until the owner's word: over a broken knowledge file every command goes on with one warning line about the person's own secret patterns, `record` alone refuses.
