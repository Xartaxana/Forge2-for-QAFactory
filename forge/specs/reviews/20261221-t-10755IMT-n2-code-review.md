# Code review t-10755IMT: N2, her option at the ban opens a scope (1361001e on ad0c59dd)

Spec: card N2 of forge/specs/20261219-free-road-safety-hook-draft.md with its section 1. Tree: C:/QAFactory/forge2-wt/t-10755IMT (read only; probes on a byte copy).

## Verdict
- spec fit (card N2): blocker -- 1, 2, 4
- direction of error (Allows, Resolve, Branch): blocker -- 1, 2, 5
- tests (Q5): fit_with_fixes -- 3, 4, 5, 6
- variety: fit_with_fixes -- 1, 4
- text shown to a person (RULES): fit_with_fixes -- 7, 8
- duplication and consistency: fit_with_fixes -- 9, 10
- code quality: fit -- none found: banPart 42, saidQuestion 42, ask 47 lines, nesting at most 3; no dead branch; grepped `refs/heads|gitdir|"HEAD"`, `filepath.Match|path.Match|"\*\*"`, `io.LimitReader` over factory non-test (controls: hits in tools/opened, secret_rows, local)
- continuity and state exits: fit_with_fixes -- 10, 11
- one road: fit -- one matcher (Match), one reader (Read, also used by `free status`), one name comparison (paths.Same); no project, language or harness branch
- factory node (project differs, free agent, harness): fit -- the card answers both; N2 reads no harness field
- builder decisions and snags: fit_with_fixes -- 7, 9 (decisions 4 and 6 change; 1, 2, 3, 5, 7 kept; both snag fixes agreed)
- mechanisms.json row: fit -- id, protects, origin, cost, pays, detector, skip present; detector claim reproduced (probe 3 killed)
- class completeness: surface = a path's and a branch's identity read from the file system. Walked: symlink, Windows junction (finding 2), dangling link, link loop, long path (500 chars resolved), `..` forms incl. `.. ` and `...` (measured: not collapsed on Windows, the write fails), case fold, HEAD forms (ref, commit id, BOM/CRLF, gitdir file, reftable stub: finding 1), `.git` as a link (Lstat not a dir -> read as a file -> unknown, closed). Sibling in the same file: paths.go::Canon (and Find through it) leaves junctions unresolved the same way; it is in this node's owns, so finding 2's helper is applied there in this round or the Lead moves it with an id.
- probe: 3 runs via mutate_once.py --root on a byte copy (git archive of 1361001e, own git init, clean): 1 survived, 2 survived (machine), 3 killed

## Findings

1. Blocker (failure_class: recon). `factory/tools/opened/branch.go::headOf` reads the reftable stub as a branch. Measured: `git init --ref-format=reftable -b main`, then `symbolic-ref HEAD refs/heads/feature`: `.git/HEAD` reads `ref: refs/heads/.invalid` both times (git 2.56). So Branch is `.invalid` on every branch of a reftable repository, and a row asked on `main` opens on `feature`: the card's "a row stands for its glob and branch" fails open.
   fixes: in headOf, `ok && found && b != ""` becomes `ok && found && refName(b)`, with
   `// refName: a branch name git's ref format allows; the reftable stub .invalid and every refused form read as Unknown.`
   `func refName(b string) bool { return b != "" && !strings.ContainsAny(b, ": ~^?*[\\") && !slices.ContainsFunc(strings.Split(b, "/"), func(c string) bool { return c == "" || strings.HasPrefix(c, ".") || strings.HasSuffix(c, ".lock") }) }`
   test row in opened_test.go::TestBranch: `"reftable": {"ref: refs/heads/.invalid\n", Unknown}`. Adds product logic: one function, one condition.

2. Blocker (failure_class: capability). `factory/tools/paths/paths.go::Resolve` does not resolve a Windows junction. Since Go 1.23, EvalSymlinks leaves mount points in place. Probe (Go 1.26.12, this machine, `mklink /J proj/src/J outside`): `Resolve(proj/src/J/x_test.go)` = `proj\src\J\x_test.go`, nil. `Branch(proj/src/J)` = `main`. So N1b's `paths.Rel` sees a path inside the project and `Allows` opens it, but the write lands in `outside`. This is question 2's "a link out of the tree". A junction needs no privilege, and pnpm makes them under node_modules.
   fixes: in Resolve, the success branch becomes `if j := passesLink(real); j != "" { return "", fmt.Errorf("the path %q passes %s, a link this system does not resolve; name the path by its target", path, j) }; return filepath.Join(real, rest), nil`, with
   `// passesLink is the first component of an existing path that is still a link after EvalSymlinks (a Windows junction or mount point: Lstat irregular, Readlink gives its target), or "".`
   `func passesLink(p string) string { for d := p; d != filepath.Dir(d); d = filepath.Dir(d) { if info, err := os.Lstat(d); err == nil && info.Mode()&fs.ModeIrregular != 0 { if _, err := os.Readlink(d); err == nil { return d } } }; return "" }`.
   Measured here: Readlink returns a junction's target and fails on a plain folder. A placeholder that is not a link (a cloud file) is not refused. Test row in paths_test.go::TestResolve: Windows only, made by `mklink /J`, else `t.Skip`. Run universality.py on it. Adds product logic: one function, one branch.

3. Tests. `paths_test.go::TestResolve` (new file under a link, dangling) and `opened_test.go::TestCount` (link loop) wrap their link rows in `if os.Symlink(...) == nil`. Here os.Symlink fails ("A required privilege is not held by the client", probe output in the trail), so the rows are skipped with no SKIP line and the run reads green. Probe 2 shows the result: the dangling-link refusal deleted, TestResolve still passes on this machine. On Linux CI the rows run. On go-windows they run only if the runner holds the privilege: estimate, not verified. As written, a skipped row leaves the card's link edges unproven on any Windows machine without the privilege, the owner's included.
   fixes: put each link block in `t.Run("links", func(t *testing.T) { ...; if err := os.Symlink(...); err != nil { t.Skip(err) } ... })`, as TestMarkerWalk does. Test rows only.

4. `opened.go::Allows`: the `here != Unknown` guard has no test. Probe 1 deleted it and TestStore stayed green. The case is reachable: an ask with an unreadable HEAD records `branch: unknown` (snag 1), and a later unreadable HEAD would then open it.
   fixes: (a) the Lead's snag fix in `free/ask.go::banPart`, after `branch := opened.Branch(s.Project)`: `if branch == opened.Unknown { return "", nil, errors.New("free: the repository's HEAD here cannot be read, so no branch can be opened; keep the patch under the work root") }`, with a row in ask_test.go::TestBanRefusalsAndKeepClosed. (b) A row in TestStore: HEAD removed (`.git/x` only), a row with `Branch: Unknown`, then `Allows` is false. (a) adds one product branch, (b) is a test row.

5. `opened.go::Allows` checks a pair that is not scoped: the glob against `rel`, the branch against `abs`. Nothing ties the two to one path. The builder's own row asserts true for `Allows(s, "src/a_test.go", <TempDir>/wt/src/a_test.go)` (`ask_test.go::TestBanOptionOpensARowForItsBranch`, the `same` worktree), where abs lies outside the project. N1b's spec runs `paths.Rel` first, so no live hole today. The contract is still wrong, and `**` also matches `..` segments (probe: `Match("tests/**", "tests/../../etc/x")` = true).
   fixes: first line of Allows: `if r, in, err := paths.Rel(s.Project, abs); err != nil || !in || r != rel { return false }`. TestStore sets `Project: proj`. The worktree rows put the other-branch worktree inside the project (`src/wt`, rel `src/wt/src/a_test.go`) so the branch alone closes it; the outside worktree asserts false. One product branch.

6. `match.go::Count` walks the work root. Probe: `Count(proj, "**/*_test.go")` = `{N:1 First:[.light-factory/free/t-1/a_test.go]}`. Patches kept under the work root are exactly such files, so she is shown factory files as "files that match now" in her product.
   fixes: `case d.IsDir() && (paths.Same(d.Name(), ".git") || paths.IsMarker(d.Name())): return fs.SkipDir`, plus a `.light-factory/x/a_test.go` row in TestCount. This extends an existing case and adds no new branch.

7. `free/ask.go::saidQuestion` and `optionOffered` (decisions 1 and 6). The reply is written before the row. If `opened.Add` fails (ErrBusy says "retry the operation"), the question is already answered, and the retry is refused with "her first option stands", but nothing stands. The same refusal also follows her free words and names no door (P15).
   fixes: (a) call `opened.Add` before `saidWrite`. A retry then re-adds the row, and a duplicate is harmless. The row exists only after her offered `allow`, so this does not fail open. (b) The refusal becomes `fmt.Errorf("free: question %d is answered already and its first answer stands; pass her new words with factory free said --task %s --question %d (her words on stdin) and the stage asks again", q.N, id, q.N)`, with `id` passed in. A reorder and wording; no new logic.

8. Text shown to a person (RULES "Text shown to a person"; "Closed variety lives in data"). The `ban_question` text puts the how-to-answer command above the options, but the rule puts it at the bottom. Code also writes words she reads: `"none"`, `"%d in the first %d entries (more than %d entries in the tree)"`, the token-plus-colon option lines, and the bare sentinel shown as "on branch none".
   fixes: the row's text ends `The options:\nallow: %(allow)s\nkeep_closed: %(keep_closed)s\nChoose one option and answer with its name: factory free said --task %(task_id)s --question <n> --option allow  (or --option keep_closed)`, filled from `lines[0..1]`. Add `lines[2]` "none yet", `lines[3]` " (the walk stopped at its cap of entries; more may match)" and `lines[4]` "this folder, which is not a git repository" (the branch slot for None). banPart only slots them. Data and wording; no new branch.

9. `match.go::Refuse` (decision 4) refuses `..` as a substring, while the card and `paths.Resolve` read a `..` segment. Two forms of one test.
   fixes: `strings.Contains(glob, "..")` becomes `slices.Contains(strings.Split(glob, "/"), "..")`. The `a..b/**` row moves to the passing side. One condition changed.

10. `ask.go::readQuestion` now reads `options` from every question file. The r7-item-1 comment said old files' options are ignored. An old `raise_permission` file (`ask_test.go` row with `"options":["true","false"]`) now accepts `said --option true`. An `allow` on any question without a glob reaches `Add` with an empty glob, which Read later counts as unreadable. Add and Read also judge a row's shape twice.
   fixes: `optionOffered`'s first case becomes `q.Glob == "" || q.Branch == "" || !slices.Contains(q.Options, option)`. In opened.go, `func usable(r Row) bool { return r.Glob != "" && r.Branch != "" && r.Option == "allow" && r.Question >= 1 }` is used by both Add (refuse) and Read (skip). The old comment line comes back for files without a glob. Conditions only; one shared helper replaces two.

11. Spec finding (failure_class: spec; not blocking N2). An opened row has no way out. RULES "Identity and evidence" asks a new state to name its reversing command. Nothing closes a place she opened except a hand edit of a store. Proposed node "close an opened place" (e.g. `keep_closed` at a later ban on the same glob and branch writes a closing row that Read honours). Owner: the Lead, at the hook draft's tier.

## Seam and class notes
- N1b-1 (next) reuses `opened.Match` and `paths.Resolve`. Keep Resolve's error text "holds a .. segment" (the TestResolve pin). After fix 5, N1b's Rel-then-Allows order stays valid.
- Snag 2: agreed. `None = ":none"`, `Unknown = ":unknown"`; git refuses `:` in a ref name, and fix 1's `refName` refuses it too. The question shows finding 8's data words, never the constants.
- Decisions: 1 keep (text: finding 7); 2 keep (extend: finding 6); 3 keep (`src/**` matches the folder `src`, so counting folders would inflate); 4 change (finding 9); 5 keep; 6 change the order (finding 7); 7 keep (rows/brief_test.go lists every `part_*` kind).
- Question 8: nothing in the 355 lines can go without losing a card line. 225 of them are opened's non-comment nonblank lines (python count). The overrun is the bounded HEAD reader and the matcher's memo, both needed.

## Spot-checks
- Card trace: Delivers -> banPart, saidQuestion, opened.Add (TestBanOptionOpensARowForItsBranch). Matcher -> Match, Refuse (TestMatch, TestRefuse, refusal rows in TestBanRefusalsAndKeepClosed). Cap -> Count (TestCount). Branch -> Branch, headOf (TestBranch). Edges: comparison or night (TestBanRefusalsAndKeepClosed), rename (TestStore and the ask test), torn line named (TestStatusNamesATornOpenedLine), `..` path (TestResolve). Store over 1 MiB: Read errors, Allows is false, and status prints "is not read" (by code; no row). A torn tail before Add: `local.Store.Append` adds the newline first (store.go::Append).
- Case fold: `paths.folds` is false on Linux, so `Src/**` does not open `src/` there (TestMatch row).
- Line counts: free +115 / -15, paths 27, tests 369 nonblank: the claims hold.
- Builder's red-before: not re-run. Probe 3 independently kills a "words open a row" mutant.

## Trail
- Read: the draft, sections 1-2 and N2; the N1b part (grep: Allows, Resolve); factory/RULES.md whole; the diff ad0c59dd..1361001e whole; local/store.go::Store, Append; paths.go Rel..segments; free/ask.go saidQuestion, open, questionsOf; gates.go::strs; next.go::readReply; feed.go::replyProblem.
- `go -C factory test -count=1 -v ./tools/opened/ ./tools/paths/`: `ok factory/tools/opened 5.146s`, `ok factory/tools/paths 0.924s` (TestResolve PASS, link rows silent).
- Symlink probe: `dir link: ... A required privilege is not held by the client.` (dangling and loop the same).
- Junction probe: `Resolve under junction: ...\proj\src\J\x_test.go <nil>`, `Count: {N:1 First:[.light-factory/free/t-1/a_test.go] More:false}`, `Match tests/** vs tests/../../etc/x: true`, `Resolve long: 500 <nil>`. Junction mode: `?rw-rw-rw- true false`. Readlink of a junction gives its target, and fails on a plain folder.
- Dot segments: Abs keeps `.. `, `...`; writes there: "The system cannot find the path specified".
- Reftable: `git version 2.56.0.windows.2`, HEAD `ref: refs/heads/.invalid` before and after `symbolic-ref HEAD refs/heads/feature`.
- universality.py on the tree: tail `listed: 1 files not judged (binary)`, no finding on the diff's files.
- Probes (python -B forge/tools/mutate_once.py --root <scratch tree>; each control run green first):
  - 1: opened.go `here != Unknown && r.Branch == here` -> `r.Branch == here`, TestStore: `outcome: survived`
  - 2: paths.go `lerr == nil ||` -> `lerr == nil && false ||`, TestResolve: `outcome: survived` (link rows skipped here)
  - 3: ask.go words make an allow row, TestBanOptionOpensARowForItsBranch: `--- FAIL ... (1.11s)`, `outcome: killed`
- The worktree's `git status --porcelain` printed nothing before and after.
