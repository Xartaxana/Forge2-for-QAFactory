# Re-review t-10758IMT: N1b-2 The hook, fix round (diff efc10ee5..41916d4c, branch w/t-10758IMT)

Read against: the first review (20261221-t-10758IMT-n1b2-code-review.md), the seams file's two sections "Rulings on the hook command's hand-back" and "Rulings on the hook command's code review", the n1b card, factory/RULES.md.

## Verdict lines
- node N1b-2 the hook after the fix round: blocker -- 1 blocking finding (N1, a load-bearing branch of the finding-6 ruling has no row); failure_class: capability
- the 16 findings: fit -- all 16 fixed as their fix sentence and ruling say (lines below)
- hook command (hook.go, open.go, shell.go): fit_with_fixes -- N2, N3, N4 (not blocking)
- host_adapter (adapter.go): fit -- splits behaviour-neutral by reading, Ties as ruled
- knowledge / paths / testpkg: fit_with_fixes -- N2 (ProjectPlace repeats knowledge.Value), N8 (key rows' readers)
- tests: blocker -- N1; N5, N6 not blocking
- duplication and consistency: fit_with_fixes -- N2 (keys.go::Value), N3 (paths.Place); the three removed copies (tokenizer, redactor join, `..` split, hostIDs x3) are gone, controls below
- code quality: fit_with_fixes -- every touched function at or under 11 cyclomatic (counts below); N5 lying names
- one road: fit -- no harness, tool or shell name added to non-test code; the work-root name in assignments.yaml is the package constant paths.Marker (`.light-factory`, paths.go), not a project variable
- factory node (project differs / free agent / harness): fit -- unchanged from the first review; Ties makes a profile naming an absent dialect unreadable on every harness alike
- VARIETY: fit -- unknown dialect name -> exit 2 with the profile door (probe E); `unknown:` dialect row -> unjudged, ruled
- class completeness: tokenizer, place resolver, key reader, secret join, `..` split, test helper walked; leftovers N2, N3 named with file:line, fix in this round

## The 16 findings
1. fixed -- hook.go::personOnly/personal on shell.go::Commands; TestPersonOnlyWords (heredoc, quoted operand, comment -> 0; command word, after `time`, after `;`, after `&&` with a path -> 2); probe H, C, K exit 0, P1-P4 exit 2; mutant 1 killed.
2. fixed -- product door names `<work>/free/<task>/evidence/<name>.md`, assignments.yaml part_ask names the same place; cmd TestAskDoorWalked and TestStopDoorWalked walk both doors and rerun the refused call; probe A (task folder) 2, A2 (evidence) 0.
3. fixed -- TestBinding own vs other request's plan.json (globs() narrowing); not re-mutated (budget), killed by trace.
4. fixed -- Hook.check 5, checkFields 9, checkTools 5, keyed 3.
5. fixed -- readHook 8 + hookData.shape 8; the cyclomatic-21 function was Writer.valid (now 8: named 5, plain 3, rootShaped 5); Dialect.valid, untouched by the diff, counts 7, so the first review misnamed it -- the builder is right.
6. fixed with a gap -- hook.go::globs/places/placeGlob, knowledge.ProjectPlace; TestPlaces 12 rows; see N1 (outside branch untested), N2, N3.
7. fixed -- knowledge.JoinSecretPatterns, body and door verbatim project.go's; called by project.go::openStore and open.go::redactor; TestBadProjectPattern.
8. fixed -- RuleSet.Ties at open.go::open; TestUnreadableProfile; probe E posx bound and unbound exit 2 "names the dialect posx", control exit 2 product door.
9. fixed -- adapter_test.go::TestPersonOnlyInDeny.
10. fixed -- paths.ErrDotDot wrapped by Resolve, read by hook.go::refusal with errors.Is; paths_test asserts errors.Is plus the old text.
11. fixed -- testpkg/hosts.go::HostIDs (stdlib only, so host_adapter's own test uses it too: all three copies gone; grep `hostIDs` in *_test.go -> 0, control `testpkg.HostIDs` -> 5 call sites).
12. fixed -- TestAllowed records a knowledge entry before the refusal.
13. fixed -- cmd padded(): MaxEvent -> 0, MaxEvent+1 well-formed -> 2; probe I 1048576 -> 0, 1048577 -> 2.
14. fixed -- TestRefusedWithDoors three Edit rows.
15. fixed -- the fix commit names AR-1 and AR-4.
16. fixed -- journal_test.go::TestOpenRequest (open, unstarted, printed, broken line, path_end).

Complexity (go_metrics' rule, scratch counter): adapter.go Ties 4, readHook 8, shape 8, Dialect.valid 7, Writer.valid 8, plain 3, named 5, rootShaped 5, check 5, checkFields 9, checkTools 5, keyed 3; hook.go exec 8, personOnly 1, personal 5, path 7, refusal 2, workRoot 3, globs 3, places 3, placeGlob 7; open.go open 10, redactor 4; shell.go Positions 3, Commands 3, scan 3, command 6; none above 13. Cognitive by reading: none above 8.

## The builder's knowing change (`env -u FACTORY_KIND factory host_adapter grant`)
shell_test.go has no diff at all (stat empty), and scan/unwrap are unchanged, so Positions returns for that text what it did at efc10ee5 (unwrap marks it bad: `-u` after the listed `env`). The call still exits 2 (probe P6); the door "cannot be read ... write the file with Write or Edit, or name the command in your answer" is doable (name it, or drop the option). The honest `env -u GOFLAGS go test ./...` exits 2 with the same door (P11) -- unchanged by this diff (N1b-1's reading). Direction safe; accepted.

## Border
Every new name is explained by a finding or a ruling: Commands, Base, scan, texts (1); personal (1); globs, places, placeGlob, ProjectPlace (6); refusal(err), ErrDotDot (10); Ties (8); JoinSecretPatterns (7); HostIDs (11); splits (4, 5); test helpers know, place, padded, launchEnv, walkWorld (rows of 2, 6, 12, 13). Two small things no finding asked: ProjectPlace's `text == "none"` branch (no key default is `none`; harmless, goes away with N2), and `Base` exported though its only callers are in package hook (the sibling address check may use it; not a finding). No new write path or state.

## New findings
N1. **hook.go::placeGlob -- the "outside the work root joins nothing" branch has no row.** Blocking, inside the border (test row). TestPlaces' outside row (`qa/reports`, write `qa/reports/a.md`) writes outside the work root, where the product door refuses whatever placeGlob returns. Trace of the mutant `!paths.IsMarker(first) ||` removed: place `qa/requests` -> glob `requests/**` -> `.light-factory/requests/journal.jsonl` -> path() routes to workRoot(`requests/journal.jsonl`) -> Match -> allowed; every TestPlaces row still passes. (My run of that mutant was invalid -- it left `first` unused -- so this rests on the trace.) Fix: one row, place `qa/requests` (outside), write `.light-factory/requests/journal.jsonl` -> 2.

N2. **knowledge/patterns.go::ProjectPlace repeats knowledge/keys.go::Value (keys.go `func Value`).** Not blocking, fix in this round, inside the border. Value is the one reader of a key's project value (same selectValues); its `set` flag is exactly "absent joins nothing". The builder's "no reader existed" holds only for a docs_place-specific reader. Fix: ProjectPlace (or placeGlob) calls Value and uses the value only when set and err is nil.

N3. **hook.go::placeGlob joins the place to the project by concatenation beside paths.Place (paths.go, "the one resolver of a place a record names").** Not blocking, inside the border. Probe: docs_place = the project's absolute `.../proj/.light-factory/qa/docs` -> write below it exit 2; `/.light-factory/qa/docs` -> exit 0 (an absolute name read as relative; on Linux the same text names the filesystem root). Fix: `p, _, ok := paths.Place(j.s.Project, place)` then Resolve(p).

N4. **Person-only behind a wrapper outside `prefixes` now passes where efc10ee5 refused.** Not blocking, spec (the ruled design, the remainder). Probe env-bound: `timeout 5 factory free said --task t`, `nice -n 5 factory free said --task t`, `bash -c "factory free said --task t"` -> exit 0 (the old split found `factory` anywhere). Positions has the same gap (`timeout 5 cp a src/x.go` -> 0, unchanged). By the threat sentence this is the remainder, not a new rule. Fix in this round: the card's residual line F1 (n1b draft, Lead's text) names once that person-only is read at the command word, so a wrapper with an operand (`timeout N`, `nice -n`, `xargs`, `sh -c`) passes it as it passes positions; the launch's deny_argv is the other layer.

N5. **hook_test.go::TestBinding names the (tool, input) pair `own, other`.** Not blocking, fix before merge (lying name). `own, other := s.write(".../r-0a1b2c3d/plan.json")` then `s.call(..., own, other, ...)`: `other` is the input map of the own request. Fix: `tool, in =`.

N6. **hook_test.go::TestUnreadableProfile's bound call repeats the unbound one.** Not blocking. open() refuses the profile before any binding is read, so both calls run the same path; cut the bound call (weakest row).

N7. **The product door names one value two ways.** Not blocking, inside the border (door text). Env-bound: "write the question to `.light-factory/free/<task>/evidence/<name>.md` first, then run `factory free ask --task <id> ...`" -- `<task>` and `<id>` are the same request id. Fix: one placeholder in both slots (the `cmp.Or(j.b.request, ...)` default).

N8. **data/knowledge-keys.yaml docs_place and evidence_place list `readers: ["free"]`; the hook at `outward_write` now reads them.** Not blocking, data consistency. The table's pending_readers lists `outward_write: C4-5`. Fix: add `outward_write` to both rows' readers; whether the pending mark stays is the Lead's.

## Mutants (mutate_once.py, root = shallow clone of w/t-10758IMT at 41916d4 in scratch; status empty before and after)
- hook.go `base := Base(c[0])` -> `base := c[0]`, TestPersonOnlyWords: control PASS, mutant FAIL "after and, with a path: exit 0" -- killed.
- hook.go placeGlob `!paths.IsMarker(first) ||` removed, TestPlaces: control PASS -- invalid (`first` unused). Traced instead: survives (N1).
- adapter.go Ties `t.Kind == "exec" && !ok` -> `false`, TestUnreadableProfile: control PASS -- invalid (`ok` unused). Not traced as surviving: TestUnreadableProfile asserts exit 2 with "posx", which only Ties produces.

## Spot-checks
- JoinSecretPatterns: door text byte-equal to removed project.go text (diff read); knowledge and cmd/factory tests green.
- HostIDs reads hosts/*.yaml as JSON: the shipped files decode (tests green); with = hook starting `{`, a looser rule than HookOf but a broken object then fails loudly in HookOf.
- assignments.yaml: grep "task folder" -> 0 hits (control `--file` -> 1, the new line 284); paths.Marker is a const, so `.light-factory/free/%(task_id)s/evidence/<name>.md` is right on every project.
- Commands on "" -> the event is refused before (E0 "input key command is missing or not text", Call.read, unchanged); comment-only -> no command, exit 0 (E1); `env -u X cmd` -> command word `-u`, bad; `sudo -u u cmd` -> bad (P7); `nice -n 5 cmd`, `timeout 5 cmd` -> command word `nice`/`timeout`, not bad.
- Backslash place `.light-factory\qa\docs` -> joins on Windows (probe); on Linux the backslash is a name character, first segment is not the marker -> joins nothing (by reading).
- Cyrillic in diff and commit messages 0, CR 0.

## Trail
- Read: first review; seams rulings (two sections); n1b card lines on person_only and residual F1; full fix diff (14 files); shell.go command/unwrap; knowledge keys.go selectValues/Value/PackageReaders; knowledge.go PlaceProblem; paths.go Place, Marker; knowledge-keys.yaml rows 10-11, pending_readers; hook-points.yaml prefixes, performer_writes; opened/match.go Match; go_metrics main.go rule.
- `go -C factory test -count=1 ./tools/hook/ ./tools/paths/ ./tools/knowledge/ ./cmd/factory/` -> `ok factory/tools/hook 2.235s` / `ok factory/tools/paths 1.170s` / `ok factory/tools/knowledge 3.077s` / `ok factory/cmd/factory 16.406s`.
- `go -C factory test -count=1 ./tools/host_adapter/ ./tools/journal/` -> `--- FAIL: TestProfileNotRegular` / `FAIL factory/tools/host_adapter` / `--- FAIL: TestStoriesAndUnwritable` / `FAIL factory/tools/journal` (only the two known symlink reds).
- Binary: `go -C factory build -o <scratch>/proj/.light-factory/factory/bin/windows/factory.exe ./cmd/factory`; probe.py tails: `H heredoc answer naming it: exit 0`; `C commit message naming it: exit 0`; `K comment: exit 0`; `P1 plain: exit 2 ... the person's`; `P2 after sudo: exit 2`; `P3 after ;: exit 2`; `P4 path prefix: exit 2`; `P6 env -u: exit 2 ... cannot be read`; `P7 sudo -u: exit 2 ... cannot be read`; `P8 nice -n: exit 0`; `P9 timeout 5: exit 0`; `P10 bash -c: exit 0`; `P11 env -u go test (honest): exit 2`; `W1 timeout 5 cp to src: exit 0`; `A q in task folder: exit 2 ... written by its commands`; `A2 q in evidence: exit 0`; `PL '.light-factory/qa/docs': exit 0`; `PL '<abs>/proj/.light-factory/qa/docs': exit 2`; `PL '/.light-factory/qa/docs': exit 0`; `E posx dialect, bound: exit 2 ... names the dialect posx`; `E posx dialect, unbound: exit 2`; `E control shipped: exit 2 ... write a patch`; `I event of 1048576 bytes: exit 0`; `I event of 1048577 bytes: exit 2 ... not one JSON object under 1 MiB`.
- Complexity: scratch cyclo.exe (go_metrics' rule) over adapter.go, hook.go, open.go, shell.go, patterns.go, paths.go -> counts above.
- Mutants: outcome lines `killed`, `invalid`, `invalid`.
