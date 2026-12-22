# Re-review t-10755IMT: the N2 fix round (1361001e..e5b14552) against the code review and the Architect's rulings

Tree: C:/QAFactory/forge2-wt/t-10755IMT (read only; `git status --porcelain` empty). Probes on a byte copy (git archive of e5b14552, own git init) in scratchpad/t-10755IMT-2/tree. New findings are numbered from 12 on, after the first review's 1-11.

## Verdict
- fixes matched to the verdict: fit -- findings 1, 3-10 fixed as their `fixes` lines state, each with its row; finding 2 fixed otherwise by the ruling (judged fit below)
- the rulings: fit_with_fixes -- 12, 13, 15 (rows owed for the junction helper's dangling and Find edges; "nothing else resolves links" still has one second resolver)
- direction of error: fit_with_fixes -- 14, 15 (both fail closed; no open-on-unsure found)
- tests: fit_with_fixes -- 12, 13 (probe 1 and probe 3 killed; probe 2 survived on the junction test)
- new logic beyond the fixes: fit -- every new function serves a fix or a ruling (list below)
- duplication and consistency: fit_with_fixes -- 15 (grepped `EvalSymlinks|os.Readlink|ModeIrregular` over factory non-test: one more resolver, cmd/factory/main.go)
- code quality: fit_with_fixes -- 16 (unread Fprintf results); resolveLinks 17 lines, stillLink 17, openedNote 25, nesting at most 3; no dead branch except the ruled relative-target join (see below)
- variety: fit -- an unknown HEAD at ask is refused with its door (ruled); an unusable row is skipped and counted by status
- one road: fit -- one resolver in paths (resolveLinks), one row judge (usable), one reader of what stands (Standing, used by Allows and status), one ban row reader (banRow)
- factory node (project differs, free agent, harness): fit -- answers unchanged; no harness field read
- class completeness: surface = a path's identity through links. Walked: junction below/at the path, to a drive root, chain 39/40/41, loop, dangling, new file under one, case of the tail, no-link paths (9 inputs, byte-for-byte), every caller of Find/Canon/Resolve and every paths.Rel caller with a raw side (finding 15). Not measurable here: symlink mixes (no privilege), a volume mount point (needs admin), a relative junction target (mklink always stores an absolute one)
- probe: 3 runs via mutate_once.py --root on the byte copy: 1 killed, 2 survived, 3 killed

## Per finding
- finding 1: fixed: opened/branch.go::refName (used in headOf), row TestBranch "reftable"
- finding 2: fixed otherwise: paths.go::resolveLinks and stillLink (junction replaced root-down, then EvalSymlinks, then looked at again), called by Find, Canon, Resolve; rows TestJunctions (new file under a junction, Canon through a junction, loop); fit, with 12, 13, 14
- finding 3: fixed: TestResolve and TestCount wrap their link rows in `t.Run("links")` with `t.Skip(err)`; the run shows `--- SKIP: TestResolve/links`, `--- SKIP: TestCount/links`
- finding 4 (a): fixed: free/ask.go::banPart refuses `opened.Unknown` with the ruled text, row in TestBanRefusalsAndKeepClosed (HEAD removed: error, no question file)
- finding 4 (b): fixed: TestStore row (HEAD removed, `.git/x`, a `src/**` Unknown row: Allows false); probe 1 killed
- finding 5: fixed: opened.go::Allows first line `paths.Rel(s.Project, abs)` with `r != rel`; TestStore sets Project and asserts outside, other-file and `tests/../src` false; worktree rows moved inside the project, the outside one asserts false
- finding 6: fixed: match.go::Count skips `paths.IsMarker`, row TestCount (`.light-factory/free/x/a_test.go` not counted)
- finding 7 (a): fixed: ask.go::saidQuestion calls opened.Add before saidWrite, row in TestBanRefusalsAndKeepClosed (store made a folder: Add fails, question stays open; retry opens)
- finding 7 (b): fixed: optionOffered's refusal names `factory free said --task <id> --question <n>`, row asserts the door
- finding 8: fixed: ban_question text ends with the options and the answer line; lines 2-4 hold "none yet", the cap words and the no-repository words; banPart and branchWords only slot them; row asserts "first ones: none yet"
- finding 9: fixed: match.go::Refuse splits on `/`; `a..b/**` moved to the passing side, `src/..` added
- finding 10: fixed: optionOffered requires Glob and Branch; opened.go::usable shared by Add and Read; the old comment is back; row in TestAskKeyFlagsGoneOldFileReads (`--option true` on an old file: "offers no option")
- finding 11 (ruling): fixed: keep_closed appends a row; opened.go::Standing (last usable row per glob and branch, file order) is read by Allows and by free.go::openedNote; rows in TestStore (allow; keep_closed on dev leaves main open; keep_closed closes; allow reopens) and TestBanOptionOpensARowForItsBranch ("open place: src/** on branch main")
- ruling, sentinels: fixed: `None = ":none"`, `Unknown = ":unknown"`; the question shows lines[4] for None and refuses Unknown, so a constant is never shown
- ruling, the ask door: fixed: as finding 4 (a)
- ruling, finding 2: built as ruled with the order changed (junction first, then EvalSymlinks), justified by measurement; three ruled rows present

## Judgement of the builder's deviation on finding 2 (measured, Go 1.26.12, this machine)
- Claim reproduced: `EvalSymlinks(J)` = `...\J` (left in place); `EvalSymlinks(J\docs)` and `(J\docs\f.txt)` = "The system cannot find the path specified." So "EvalSymlinks first" as ruled would fail on every existing path below a junction; looking for the junction first is right.
- No junction: resolveLinks = EvalSymlinks byte for byte on 9 inputs (temp dir, upper-cased temp path and file, `C:\PROGRA~1` -> `C:\Program Files`, `c:\windows\system32` -> `C:\Windows\System32`, `C:\`, `C:\Windows\..\Windows`). Canon's callers see no change.
- Junction to `C:\`: Canon(`J\Windows`) = `C:\Windows`; Resolve of a new file under it = `C:\Windows\nonexist\a.go`.
- Dangling junction: Resolve(`dang`), (`dang\x.go`), (`dang\a\b.go`) all refused "cannot be resolved"; Canon refused. Untested (12).
- New file under a junction: resolved to the target (TestJunctions and my run).
- Chains: 39 junctions resolve, 40 and 41 refuse; 39 with the tail written `DOCS` refuses while `docs` resolves (14).
- Loop: "too many links" (TestJunctions).
- Not measured: junction to a folder holding a symlink and the reverse (os.Symlink refused here; by trace, stillLink skips a symlink, which Lstat reports as ModeSymlink, and EvalSymlinks resolves it after the junction is replaced, estimate, not verified); a volume mount point (needs admin; Readlink may give a `\\?\Volume{..}` form whose Rel against a drive-letter project reads outside, i.e. closed; estimate, not verified); a relative junction target (mklink /J stores an absolute target, so the ruled relative join is unreachable through mklink; it is the ruling's, not a finding).
- Cost: per round one Lstat per component plus EvalSymlinks, two rounds when EvalSymlinks changes the spelling. Measured at depth 28: EvalSymlinks 8.2 ms / 5.9 ms, resolveLinks 13.2 ms / 5.5 ms per call. Hot callers (grep `paths\.(Canon|Resolve|Find)\(` non-test): host_adapter/transcript.go::inside (two Canon per glob match, in a loop), install.go and state.go (once), cmd/factory/project.go Find (once). No problem.
- Find calling resolveLinks: right by the ruling ("nothing else resolves links"). Measured: before the fix Find from `J\src` failed (EvalSymlinks error); now Project = the target. Find, Canon, Resolve now agree; paths.Rel is lexical, so a comparison whose other side is a raw `filepath.Abs` or an env path can still differ (15).

## New logic beyond the fixes
resolveLinks, stillLink, maxLinkRounds (ruling 2); Standing (ruling 11); banRow (shared by banPart and status, ruling 11 plus finding 8); branchWords (finding 8 and sentinels); openedNote (ruling 11's status lines, in code like the existing status lines; the keep_closed option line lives in data). All needed; none adds a write path beyond the ruled keep_closed row.

## Snags
- (a) Find under a junction: a row is owed in this round (13): Find's behaviour changed from an error to the target.
- (b) `r != rel` closes on a different case only when a caller builds rel from another path than abs. N1b's order (Resolve, then Rel, then Allows) passes rel = Rel(Project, abs) of the same abs; measured: Resolve of an upper-cased path keeps the case only of the non-existing tail, and Rel of that one abs gives the rel, so r == rel by construction. Safe direction, does not close ordinary use; no fix. Seam note for N1b: pass rel from Rel of the same abs.

## Finding 11's way out (item 6)
Closed only for the same glob string and branch (Standing compares both exactly; a keep_closed on dev left main open, TestStore step 2). Last usable row in file order (Read returns file order; Standing walks it). A torn or unusable line is skipped and cannot read as an `allow` (truncated JSON does not parse), so it cannot flip a closed place open; a torn keep_closed leaves the earlier allow standing, but then Add failed or the process died before saidWrite, so the question stays open for the retry and status names the skipped line and the open place. Over 1 MiB: Read errors, nothing opens.

## New findings
12. Tests. `paths_test.go::TestJunctions` has no dangling-junction row; the dangling refusal is reachable here by junction without privilege, but only TestResolve/links (skipped here) covers it. Probe 2 (`lerr == nil ||` -> `lerr == nil && false ||`) survived on TestJunctions. Fix before merge, not blocking.
   fixes: append to TestJunctions: `if err := os.Mkdir(filepath.Join(base, "gone"), 0o700); err != nil { t.Fatal(err) }; junction(filepath.Join(base, "dang"), filepath.Join(base, "gone")); if err := os.Remove(filepath.Join(base, "gone")); err != nil { t.Fatal(err) }; if _, err := Resolve(filepath.Join(base, "dang", "x.go")); err == nil { t.Error("a new file under a dangling junction passed") }`. Test row only.
13. Tests (snag a). `paths.go::Find` changed behaviour (error -> target) with no row. Failing input: start `J\docs` with the marker in `outside`; on 1361001e the result is "The system cannot find the path specified". Fix before merge, not blocking.
   fixes: in TestJunctions: `os.MkdirAll(filepath.Join(base, "outside", Marker), 0o700)`, then `if r, err := Find(filepath.Join(base, "J", "docs")); err != nil || r.Project != filepath.Join(base, "outside") { t.Errorf("Find under a junction: %+v %v", r, err) }`. Test row only.
14. `paths.go::resolveLinks` spends a round on EvalSymlinks' respelling, so the bound depends on how the path is written: a chain of 39 junctions resolves for `...\docs` and is refused "too many links" for `...\DOCS` (measured); 40 is refused although the comment says "as the system bounds a symlink chain". Fails closed. Fix before merge, not blocking.
   fixes: count only replacements: `links := 0` before the loop, `for range 2*maxLinkRounds + 1`, and in the junction branch `if links++; links > maxLinkRounds { return "", fmt.Errorf("too many links in %s", p) }`. Adds one counter and one condition (product logic, small).
15. Class sibling of finding 2 (one resolver, both sides resolved). (a) `cmd/factory/main.go::main` still calls `filepath.EvalSymlinks(exe)`: measured, EvalSymlinks fails on an existing file below a junction, so the factory exits 2 when launched by a path below one; the ruling says nothing else resolves links. (b) `free/ask.go::questionFile` compares `filepath.Abs(file)` (cwd form) with rec.Dir under Find's now-resolved Project: measured `Rel(Find.Project, <junction form>)` = outside, so `--file` is refused "must be a file inside the request's folder" when the cwd is the junction form (Getwd keeps that form: estimate, not verified). Both fail closed. (c) `cmd/factory/project.go::openStore` compares FACTORY_SAFE_COPY raw; its refusal asks for the physical path, so it stays (named, no change). Fix before merge, not blocking.
   fixes: main.go `exe, err = paths.Canon(exe)`; ask.go::questionFile `abs, err := paths.Resolve(file)`. A call replaced each, no new logic. main.go is outside N2's owns: the Lead widens this round or opens the node with an id.
16. Code quality. `free/free.go::openedNote` drops the results of `fmt.Fprintf` for the skipped-lines line and each open-place line; the code it replaced read them. Fix before merge, not blocking.
   fixes: `if _, err := fmt.Fprintf(...); err != nil { return err }` on both. Error return only, no new logic.

## Trail
- Read: the code review; seams "Rulings on N2's code review" (4 bullets); the fix diff whole; paths.go whole; ask.go::questionFile; project.go::openStore; grant.go, adapter.go, gates.go, knowledge.go Rel sites; transcript.go::inside; state.go::Verify; main.go::main; N1b draft line on outward_write.
- `go -C factory test -count=1 -v ./tools/opened/ ./tools/paths/`: `--- SKIP: TestCount/links`, `ok factory/tools/opened 6.547s`, `--- PASS: TestResolve`, `--- SKIP: TestResolve/links`, `--- PASS: TestJunctions (0.19s)`, `ok factory/tools/paths 1.797s`.
- Measurement module (byte copy of paths.go, sha256 f280259d... equal to the tree's) with measure_test.go and chain_test.go: outputs quoted above; `ok m/paths 17.027s`, `ok m/paths 5.479s`.
- CRLF: paths.go, opened.go, ask.go, assignments.yaml have 0 CR before and after.
- Probes (control green first each time):
  - 1: opened.go `if here != Unknown && r.Branch == here` -> `if r.Branch == here`, TestStore: `opened_test.go:139: an unknown branch opens`, `outcome: killed`
  - 2: paths.go `lerr == nil ||` -> `lerr == nil && false ||`, TestJunctions: `outcome: survived` (symlink rows unreachable here: os.Symlink needs a privilege this machine lacks; finding 12)
  - 3: paths.go `stillLink(p); link != ""` -> `stillLink(p); false && link != ""`, TestJunctions: three FAIL lines (new file, Canon, loop), `outcome: killed`
- The byte copy's `git status --porcelain` was empty after each probe.
