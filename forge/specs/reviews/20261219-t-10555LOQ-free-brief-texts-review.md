# Review t-10560LOQ: free brief texts Q3, Q4, Q5 (t-10555LOQ)

critic: t-10560LOQ, 19.12.2026. Tree /home/user/wt/t-10555LOQ, branch w/t-10555LOQ, HEAD 2fc5b4fe, base c084bc71; commits fa5f769a (Q3), b513bac2 (Q4), 2fc5b4fe (Q5). Judged against the builder dispatch b56 (scratchpad pk-1/b56.brief.md) and the draft `forge/specs/20261219-free-request-quality-draft.md` (nodes Q3-Q5, rulings R5, R6).

## Verdict lines

- verdict: blocker -- 2 blocking findings (F1, F2), both in `factory/tools/rows/brief_test.go`; failure_class: capability. The three brief texts are fit.
- Q3 (fa5f769a, free_plan `risks`): fit -- the inserted text equals the node's line word for word; golden changes only the 3 PLAN cases.
- Q4 (b513bac2, free_execute step 1 and `not_done.why`): fit -- both insertions equal the node word for word; golden changes only the 3 EXECUTE cases; `stand.md` (Craft, "A step that fails twice ... is inconclusive") holds the repeat the sentence cites.
- Q5 text (2fc5b4fe, free_final step 2): fit -- equals the node with R6 applied; the only difference from the node is R6's own: "the decision itself stays with whoever the request or the project names" -> "the decision stays with the person". The R6 sentence is verbatim. `report.md` has "What counts as proven" (heading) and the delivery-word line; `report.md` is unchanged.
- Q5 R5 row `TestPagePathsAreIndexIds`: blocker -- F1: the regex is narrower than the id domain and only `Text` is scanned, so a wrong id outside `[a-z0-9-]` passes (mutant 3 survived).
- golden.json scope: fit -- 7 cases change (3 PLAN, 3 EXECUTE, 1 FINAL), each only by its node's insertion; no other case, name or slot changed.
- Tests (Q5 review): blocker -- F1 (killing power), F2 (the source of expected values for the golden is stale); no duplicate row (none found: grep `pages/` over `*_test.go`).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3: the test builds its own id set from `pagescheck.ReadIndex`; `rows/pages.go:16` `readPages` is the package's reader over that same index and asserts `base(file) == id+".md"`, the premise this row rests on. Reuse it in F1's edit. Not a second reader of the file: `ReadIndex` is the one reader.
- CODE QUALITY: fit -- the new function is 23 lines at nesting depth 3 (for/for/if). There is no dead branch and no unread result. The regex is compiled inside the outer loop, which is not a defect; fix it with F1's edit.
- one road: fit -- no language, project or case branch. Q4 names the project's practice beside the page. Q5's "the person" is the page's default: `craft-pages.yaml::common.rule` orders "the person's word, then the project's practice found, then the default" for every page, so a project's sign-off practice reaches the stage the same way it reaches any other page form.
- factory node (`project differs:` / `free agent:`): fit -- the draft's Q3, Q4 and Q5 each carry both answers. R6 leaves Q5's `project differs:` answered through `common.rule` (above).
- VARIETY: fit -- no code reads a variety axis. The test reads package-internal literals (`%(task)s`), and an unknown value blocks nothing at run time.
- architecture: fit_with_fixes -- F4: AR-11 (start load) is touched by all three commits and named by none. No reader is starved, so F4 does not block.
- RULES pass, start load (F4 of the draft): fit -- measured `wc -c` 43617 -> 43799 -> 44046 -> 44542 (+182, +247, +496; draft estimates +170, +200, +560), equal to the commit lines. The Lead's call F4 (b) covers it, and the owner's text decides.
- no tuning to the measured project: fit -- I walked U3's key (`measure/free-path/U3/key.yaml`: an unused token not deleted, a token's purpose not checked, the confirmation hidden after 2 s). The added text names no token, link, purpose, mail or timing. The risk examples ("a retry, a call to another service, data others share") come verbatim from the accepted node and are generic classes. Q5's release sentence answers any verdict ask.
- similar: / friction: -- not checked: the builder's hand-back was not attached to this dispatch (see Requests).
- class completeness: walked: (a) every field `ReadAssignments` returns (`Text`, `Lines`, `HostUnproven`) against R5's "every literal in assignments.yaml" (F1); (b) the id domain against the regex (F1); (c) the expected-from comment of every golden kind touched (F2); (d) the siblings of the dispatch (other briefs with the same kind of sentence), below.
- probe: 3 mutants through `forge/tools/mutate_once.py --root /home/user/wt/t-10555LOQ`, each with a green control in the same run: M1 killed, M2 killed (by the count guard), M3 survived (F1).

## Findings

F1 (blocks merge; `factory/tools/rows/brief_test.go:91`, function 79-101). SURFACE: the literal scan of R5's row. (i) `[a-z0-9-]+` is narrower than the page-id domain: `pages_check.go::validatePageMetadata` refuses only empty and repeated ids, so no shape is enforced. A literal `%(task)s/pages/deep_look.md` (a typo of the index id `deep-look`) is not matched, and the row passes. Witness: M3 survived. The same holds for a capital letter, an underscore or a dot. The `seen >= 3` guard catches this only when the wrong literal replaces one of today's three (M2). Beside them it is blind. (ii) Only `a.Text` is scanned. `Assignment.Lines` and `HostUnproven` are also text of `assignments.yaml` (`assignments.go:20-23`), so a page literal placed there is never checked. Today none exists, and R5 says "every ... literal in assignments.yaml". Fix: match any id up to `.md` that is not the placeholder, e.g. `%\(task\)s/pages/([^<\s/]+)\.md`, scan `Text`, `Lines` and `HostUnproven` (or the raw bytes of the file), and look the id up in `readPages` (F3). Error direction: an unmatched shape must fail, not pass.

F2 (blocks merge, a stale source of expected values; `brief_test.go:28-32`). The `Expected from:` comment of `TestGoldenBriefs` says each case "must equal the mock's text" and lists every later edit by spec (W-630LOQ, W-631LOQ/W-632LOQ, L-502LOQ, L-504LOQ). The free_plan, free_execute and free_final cases now also carry this draft's Q3, Q4 and Q5 edits, which go unnamed. Every earlier edit was added there (precedent in the same lines). Fix: append "and spec 20261219-free-request-quality-draft's Q3-Q5 edits (L-433ROH)".

F3 (fix with F1; `brief_test.go:80-87` vs `rows/pages.go:16`). Use `readPages("../..")` for the id set. It is the package's own reading of the index and carries the id == file-name check that makes `pages/<id>.md` the path code writes (`free/record.go:87`).

F4 (non-blocking; commit messages fa5f769a, b513bac2, 2fc5b4fe). AR-11 (start load, draft section 1, Architecture rows) is not named. Fix: name it in the fix commit or the squash message.

## Seam and class notes

- Siblings (dispatch `siblings:`). I scanned every row of `assignments.yaml` for release/decision, repeat, `not_done`/`why`, `risks`, verdict and withdrawal sentences. `free_onboard`'s `why` already has a `tried` field. No story row holds a release-decision, repeat or risks sentence. One analog sits outside the nodes: the `free_check` row (`factory/data/assignments.yaml`, performer/free_check) also works on the product and carries no stop rule for a failed look repeated unchanged. Q4 scoped its rule to `free_execute` by the draft. The scope belongs to the spec, so this is named for the Lead and is not a builder finding.
- `measure/free-path/road/stages.py` still holds the old sentences. It is the mock outside READER_ROOTS and is unchanged by design (spec 20261217-plan-test-field names the precedent). It is not a reader.
- Readers: the old and new sentences are pinned nowhere else (grep of the worktree, below). `rows` and `free` rerun green. `./cmd/factory` and `pages_check` are the builder's DoD layer (not attached).
- The golden "update path": the package keeps none (`brief_test.go:30`: "written by a one-off script and not kept"). The diff was read instead, and only the node cases change.

## Spot-checks

- Word for word: for each pair of consecutive commits, a difflib opcode diff of every row's `text` and every golden `want` (script `d.py` in the scratch folder): 1 row and 3/3/1 cases change, inserts only, and each insert equals the node string (or R6). Positive control: the same script prints the free_plan insert.
- No Cyrillic: Python `[\u0400-\u04ff]` over the diff and the messages gave 0 and 0. The control `тест` gave 4.
- CRLF: 0 CR in all three files at both base and head.
- Ids: 21 index ids, all within `[a-z0-9-]`, and `stand`, `report` and `red-analysis` are present. So the current data passes for the right reason, and F1 is about future literals.

## Requests

- The builder's hand-back (DoD tails, red-before per node, `similar:`/`friction:`) was not attached to this dispatch. The mechanical layer is the builder's to attach, so I ran none of it beyond the brief's own test.
- The branch is not pushed, so no CI run exists to read for the ratchets. `universality.py` here printed "not judged here: python 3.13, basis 3.12 ... CI judges it on push".

## Trail

- Read: brief c61; b56; the draft (rulings, sections 0-1, Q3-Q5, sections 3-4, Forks, Small choices); rereview t-10546LOQ (R6 lines); `factory/RULES.md` (Writing factory code, Universality); `brief_test.go` 24-101; `rows/pages.go` whole; `pages_check.go` 20-66 and 290-320; `assignments.go` 1-50 and 113; `record.go` 62-87; `craft/stand.md` (grep), `craft/report.md` (grep); `U3/key.yaml` head and `prompt.md` head; `mutate_once.py`.
- `git log --oneline c084bc71..HEAD` -> 3 commits; `git diff --stat` -> 3 files, +39 -10; `git status --porcelain` empty before each probe and after.
- `go -C factory test ./tools/rows ./tools/free -count=1` -> `ok factory/tools/rows 0.894s`, `ok factory/tools/free 50.673s`.
- M1 `--target factory/tools/rows/assignments.go --old 'Text: row.Text,' --new 'Text: strings.Replace(row.Text, "pages/stand.md", "pages/stand-x.md", 1),' --package tools/rows --test TestPagePathsAreIndexIds` -> control PASS; mutant "performer/free_execute names pages/stand-x.md, not an index id"; `outcome: killed`.
- M2 the same with `"pages/Stand_x.md"` -> control PASS; mutant "2 page paths found, want at least 3"; `outcome: killed` (by the guard, not the id check).
- M3 the same with `"pages/stand.md and %(task)s/pages/deep_look.md"` -> control PASS; mutant PASS; `outcome: survived`.
- grep `person who asked>`, `everything known now`, `<why>` (old sentences): only the draft, `stages.py`, assignments and golden (the last is the base count, 1 -> 0 in assignments).
