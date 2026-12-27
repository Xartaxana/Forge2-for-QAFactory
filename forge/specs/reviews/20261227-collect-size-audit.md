# Size audit: factory/ part of PR 319 (collect skill, phases 1-2) at 2a6523ca

task: t-11149JHC, role: critic. Tree: `C:/QAFactory/forge2-wt/collect-319`, branch `w/t-collect-319`, base dcb4e5b5 (= origin/main: yes).
Scope by the dispatch: cuts only (duplicates, code the spec does not ask for, over-wide handling, test rows that pin no spec row or repeat one); no behaviour finding beyond what a cut changes; measure/ and forge/ out of scope.

## Verdict lines

- size of the factory/ diff: fit_with_fixes -- the code overrun (680 Go lines written against 290 + 40 estimated) is the spec's own growth, not unasked code: no code cut is proposed; three test cuts free 47 nonblank lines (F1-F3, none blocks the merge).
- duplication and consistency (Q6): fit_with_fixes -- one in-package test duplicate (two git runners, F2); outside the branch two analogs named for a convergence node (S2); none found among factory/tools helpers that the diff should have reused (greps in Spot-checks).
- code quality (Q7): fit -- no new function over 60 lines or 3 nesting levels (longest: `print` pack.go:261-297, 37 lines; `take` pack.go:155-191, 37 lines); no dead branch or unread result found among the cut candidates.
- tests (Q5): fit_with_fixes -- `TestPackHidesChangedForms` is a table over I/O doors (forge/TESTING.md rule 2) whose load-bearing rows move into the listed table `collect.hider.text` (F1); one repeated world row (F3); volume rule 5 holds on added lines (660 test vs 700 code) and fails on net lines (647 vs 631) until F1-F3 land.
- class completeness: the class "a test row repeating another" walked over every row of pack_test.go, hide_test.go, collect_test.go (branch part), adapter_test.go, run_test.go, pages_check_test.go; the class "a helper re-implemented" walked over the sibling places named in critic.md (tokenizer, refusal text, path resolver) plus JSON encoder, plural, rune clip, folder look, ignore-file writer, user lookup, fixed point, percent form.
- otherwise: n/a -- a size audit; no choice of the factory is changed by a cut.
- probe: 3 mutant runs, all through mutate_once.py with `--root`, each with its control (Trail).
- replacement texts: F1, F2 re-read; not re-read: none. F1 traced on the four kept inputs (below); F2 traced on both callers.

## Findings

F1. pack_test.go:107-143 `TestPackHidesChangedForms` (37 nonblank lines, plus the `fmt` import at pack_test.go:8 used only at :136) -> 6 lines in hide_test.go `TestHideNames`. Not a blocker; fix before merge.
- Why: it is a table of six rows, each building a whole world (fixture, `finding`, `Path`, `pack`) -- TESTING rule 2 refuses a table over a function that does I/O, and hider.text is the listed layer-3 function for exactly this combinatorics. Two rows repeat a class: soft hyphen = zero width (both dropped by `zeroWidth`, store.go:128); line separator has no killing power (probe 2: the row stayed green under the mutant; `spell` treats U+2028 as white space, and hide_test.go:66 already holds `Wumble\nShop`). The writer half (a kind over 40 characters cleaned before the cut, spec 3.1 item 7) is held by `TestPackHidesPeopleAndPlaces` pack_test.go:85-88 (probe 3: killed).
- What still covers: the place second form (spec 3.3, "each rule is built twice") is today held ONLY by this test (probe 1: `TestHideNames` survives the mutant; probe 2: this test kills it), so the cut must carry these rows into the pure table. Replacement, after hide_test.go:68:

```go
	// A place's second form is what Plain, the first cleaning and the trim leave of it (3.3); the text holds that form.
	for _, folder := range []string{"Wum" + string(rune(0x200B)) + "ble Shop", "Wumble Shop ", "Wumble anna" + "@" + "acme.io", "Wumble sensitive-" + "value"} {
		redact := func(v string) string { return strings.ReplaceAll(v, "sensitive-value", "<secret>") }
		if got := newHider(local.Store{Project: "/srv/" + folder, Redact: redact}, person{}, nil).text(strings.TrimSpace("/srv/" + folder)); got != "<project>" {
			t.Errorf("a folder %q: %q", folder, got)
		}
	}
```

- Traced (expected from spec 3.3, not from a run): zero width -> `Plain` gives `/srv/Wumble Shop`, the second place rule ends at `$` -> `<project>`; under probe 1's mutant the name rule leaves `/srv/<project>` (killed). Trailing space -> input is the trimmed text, the raw rule needs the final space, the second form matches -> `<project>`; mutant `/srv/<project>`. Mail -> `clean` gives `/srv/Wumble [masked]`, second place form -> `<project>`; mutant leaves `/srv/Wumble [masked]` (as probe 2 printed). Secret -> `/srv/Wumble <secret>` the same way. The trailing-space row now runs on Windows too (the I/O row skipped there, Trail probe 2 line `no such folder on this system`).
- Frees 32 nonblank lines (37 + 1 import - 6).

F2. Two git runners in one test package: pack_test.go:147-165 and collect_test.go:133-140 + :150-158. Not a blocker; fix before merge.
- Why: same shape (LookPath + skip, `-C dir`, CombinedOutput, Fatal), two ways of dropping GIT_ keys (process env cleared by `t.Setenv`/`Unsetenv` at pack_test.go:151-156; `cmd.Env` at collect_test.go:138-140). The process-env clear is not needed for the code under test: `changes.git` already drops every inherited GIT_ key but GIT_CONFIG_* (changes.go:55-59).
- Replacement, one helper in collect_test.go; `TestTrackedRecords` calls `git := gitIn(t, s.Project)` after `packStore`, each subtest of `TestCollectStaysOutOfGit` after `fixture`; pack_test.go drops its `os/exec` import:

```go
// gitIn is git in dir for a test: no inherited GIT_ key (a hook's GIT_DIR would reach the live repository), no excludes
// file of the machine (git ignores an absent one, while git on Windows refuses NUL), a fixed author; no git skips the test.
func gitIn(t *testing.T, dir string) func(args ...string) string {
	t.Helper()
	bin, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is absent:", err)
	}
	env := slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "GIT_") })
	excludes := filepath.Join(t.TempDir(), "no-excludes")
	return func(args ...string) string {
		cmd := exec.Command(bin, append([]string{"-C", dir, "-c", "core.excludesFile=" + excludes, "-c", "user.name=t", "-c", "user.email=t@t.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(args, string(out), err)
		}
		return string(out)
	}
}
```

- Traced: `TestTrackedRecords` -- the first pack still runs in a folder with no repository (the helper runs nothing when made), `init`, `add -f`, `commit` (author and gpgsign set), `ls-files -s`, `diff --cached` as before. `TestCollectStaysOutOfGit` -- the same `init`, `add`, `status --porcelain -uall` with the same absent excludes file; the author flags are inert there. One difference, named: `changes.Tracked` now sees a harness's GIT_CONFIG_* as production does (W-698IMT) instead of none.
- What still covers: every row of both tests is unchanged.
- Frees 14 nonblank lines (pack_test.go: 18 setup lines and the `os/exec` import out, 1 call in; collect_test.go: 17 setup lines out, 1 call and the 20-line helper in).

F3. collect_test.go:145 row `"root read-only": {".gitignore": "x\n"}` of `TestCollectStaysOutOfGit`. Not a blocker; fix before merge.
- Why: every planted file of that table is written 0o400 (collect_test.go:163, `os.WriteFile(path, []byte(text), 0o400)`), so the row `root negates` (collect_test.go:144) already plants a read-only root `.gitignore`, and one that also negates; `x\n` adds no class. If E1's "one where it is read-only" means the folder's OWN ignore file (`collect/.gitignore`), neither row holds it -- that reading is the Lead's; this audit only says the row as written repeats :145.
- What still covers: `root negates`, collect_test.go:144.
- Frees 1 line.

Expected nonblank added lines after F1-F3: code 700 unchanged (Go 680, craft-pages.yaml 18, START.md 2); tests 660 -> 613 (pack_test.go 281, hide_test.go 85, collect_test.go 107, testdata/pack.json 62, adapter_test.go 35, run_test.go 23, verbs_test.go 9, pages_check_test.go 6, project_test.go 5). Net of removed lines: tests 647 -> 600 against code 631.

## Seam and class notes

S1. Why the code is over the estimate, per file (no cut): the 290-line estimate stands unchanged since the first draft 2634b9a6; the spec was revised six times after it (0ac715a7 to 04070610). Its 3.3 grew from "a space also matches %20" to every character in its percent form of either case, the rest of a home's name within 64 characters, two forms of every rule, labels stepped over, the white-space model and the known limits -- hide.go 223 vs 85 follows that text line for line (`spell`, `placeRule`, `anyHome`, `nameRule`, `outside`, `forms`). pack.go 274 vs 165: the closed field table of section 2 (six structs, ~45 lines), the print of 3.4 with its eight line forms (37), the project number under the lock (20). collect.go 103 vs +25: 3.1 items 2-7 (`list` 25, `ignore` 17, `mask` 5, `cut` 7, item 7 in `word` 3, `kinds`/`gaps` 5) against a removal of 47 old lines. CS2 (adapter.go 37, selfcheck.go 31) vs 40 Go lines: `chosenCommand` and the `Command` reader of 4.1 items 2-4. The estimate, not the code, is what missed.

S2. Considered and NOT proposed as cuts:
- hide.go:88-89, `spell`'s punctuation case (`o.lane` matches `o-lane`), with its only row hide_test.go:45: not asked by spec 3.3 (white space matches a mark, not a mark another mark), 3 lines; it widens the mask, the allowed direction. Proposal: keep it and name it in 3.3 (the Lead's call); cutting it narrows the mask to save 3 lines.
- Analogs outside the branch, for a convergence node the Lead may open: a folder's own `*` ignore file is written in three places -- collect.go:398 `ignore` (spec 3.1 item 3, with the 0-byte refill of E3), dashboard/page.go:92 `place` (no 0-byte refill), install/swap.go:122 `ignoreFile`; the one-folder link look is dashboard/page.go:76 `folderState` beside collect.go:205 `list`. A shared door would live in factory/tools/local and is not a cut of this branch (spec 3.1 places `ignore` in collect.go). `plain` (collect.go:105) repeats the first test of `Store.Check` (store.go:37) in one line; nothing to free.
- T2 forms that repeat hide_test rows (pack_test.go:68-70 vs hide_test.go:25-30): about 2 lines; T2 runs them on the real temp path of the OS (drive forms on Windows), the hide table on a fixed path -- kept.
- `TestPackLeavesOut` rows per kind of "required field absent" (pack_test.go:293, 298-300): each pins its own kind's predicate (pack.go:145-151, spec 3.4 step 3 lists each kind's field), so no repeat.

## Spot-checks (claims verified with their carriers)

- Lead's per-file counts reproduced (script in Trail): pack.go 274, hide.go 223, collect.go 103 (+47 removed), adapter.go 37 (+20 removed), selfcheck.go 31, changes.go 9, store.go 3, yaml 18; tests 337/104/79/62/35/23/9/6/5 = 660.
- No duplicate helper in factory/tools, each grep with its positive control on the diff's own line: `SetEscapeHTML` -> pack.go:247 (control) and knowledge.go:1033 (unexported, no indent: no reuse); plural `one += "s"|func plural|func count(` -> pack.go:253-255 only (control); rune clip -> collect.go:129 (control), dashboard/testing.go:144 (adds "...") and knowledge.go:1125 (its own limit): no reuse; `user.Current|UserHomeDir` -> hide.go:28-34 (control), stop.go:177 `accountName` (one name, `unknown` on failure: other semantics); volume root -> paths.go:233 `segments` (OS separators via `filepath.Abs`; hide needs both separators on every OS): no reuse; percent form `%2f|%5c|% x|PathEscape` -> hide.go only (control); fixed point `next != v` -> hide.go:108 only (control).
- `changes.git` drops GIT_ keys itself: changes.go:55-59 (`slices.DeleteFunc(os.Environ(), ... HasPrefix(k, "GIT_") && !HasPrefix(k, "GIT_CONFIG_")`).
- Spec 3.6 lists no `TestPackHidesChangedForms`; its source is the 3.3 paragraph "The text a rule reads is not the text that was written" (added in 365900bd).

## Trail

- Read: CLAUDE.md; .claude/agents/critic.md; forge/TESTING.md; spec 20261226-collect-skill-spec.md sections 2 (table), 3, 6 and its history (`git log`, first draft's 3.3 via `git show 2634b9a6:`); spec-b section 4; diff `git diff dcb4e5b5 HEAD -- factory/` whole; pack.go, hide.go, pack_test.go, hide_test.go whole; collect_test.go:20-43, 132-212, 320-398; changes.go:45-70; store.go:25-60, 340-470; dashboard/page.go:66-100; install/swap.go:115-135; stop.go:80-100, 177-186; paths.go:228-240; knowledge.go:1025-1045.
- Counts: per-file loop `git diff -U0 dcb4e5b5 HEAD -- <f> | grep '^+' | grep -v '^+++' | grep -v '^+[[:space:]]*$' | wc -l` (and the same for `^-`).
- `git status --porcelain` printed nothing before each probe and after the last.
- DoD run, `go test -count=1 ./tools/collect/...` in factory/ (go1.26.12 windows/amd64): `ok  	factory/tools/collect	7.324s`.
- Probe 1: `mutate_once.py --root C:/QAFactory/forge2-wt/collect-319 --target factory/tools/collect/hide.go --old 'for _, form := range forms(s, at[0], false) {' --new 'for _, form := range []string{at[0]} {' --package tools/collect --test TestHideNames` -> control `--- PASS: TestHideNames`, mutant `--- PASS: TestHideNames`, `outcome: survived` (the place second form is not held by the hide table: the reason F1 moves rows, not drops them).
- Probe 2: same mutant, `--test TestPackHidesChangedForms` -> control PASS (with `pack_test.go:119: no such folder on this system: ... Wumble Shop \.light-factory`), mutant FAIL on rows mail address, secret, zero width, soft hyphen (`text "<home>/.../srv/Wumble [masked]/a.go, ..."`), line separator green, `outcome: killed`.
- Probe 3: `--target factory/tools/collect/collect.go --old 'if cut(v) != v { // a path' --new 'if false { // a path' --test TestPackHidesPeopleAndPlaces` -> control PASS, mutant `pack_test.go:93: "wumble" left: ... "kind": "xxxxxxxxxxxxxxxxxxxxxxxxxxxx the wumble "`, `outcome: killed`.
