# Fix re-review t-10756IMT: the shell reader, fix commit 2dac6366 on 0cc3643b

critic: t-10756IMT (re-review). Scope: `git diff 0cc3643b..2dac6366` (6 files) against review 20261221-t-10756IMT-n1b1-code-review.md and the seams file's rulings on it. shell.go was read whole as it now stands.

## Verdict lines
- fixes matched to the verdict: fit_with_fixes -- 13 (one part not done)
- the rulings: fit -- four-argument signature, seven data fields, `flag` a list, finding 7 dropped, finding 14 reworded with no name rows
- direction of error: fit_with_fixes -- 18, 19, 20, 21, 22
- tests: fit_with_fixes -- 13, 24
- size and code quality: fit_with_fixes -- 23, 25
- new logic beyond the fixes: fit -- every new function maps to a finding (list under Size)
- builder's deviation (`flag` on an `all` row): fit -- see Deviation
- data and validation: fit -- see Data
- duplication and consistency: fit -- none found: Grep `func (drive|isOption|assign|cluster|isDrive|isFlag)\b|VolumeName\(` -i over factory/ hits only shell.go (that hit is the positive control) and an unrelated test helper; Grep `\[1\] == ':'` over factory/: shell.go::drive only
- one road / universality: fit_with_fixes -- 23
- factory node, architecture and VARIETY: fit -- unchanged from the first review; an unknown dialect is still unjudged
- class completeness: surface = command text through lexer/scanner. Walked: chdir (pipeline, background, popd, `--`, `-P`, `~`, empty cwd, `/` cwd, trailing slash, drive), prefixes with chdir, comments in heredocs and quotes, `--` with flags, flag value forms (cluster, glued, long), sinks spelled four ways, root rows after a chdir and with an empty root. Findings 18-22 are the siblings found.
- probe: 3 mutants, 3 killed (trail)

## The verdict's findings
- 1: fixed: shell.go::Positions (four arguments) and scanner.apply root branch, row TestPositionsRoot. `git checkout .` cwd /p/free/t-1/docs root /p -> ["/p"]; root "" -> unjudged.
- 2: fixed: scanner.chdir, data `chdir`, rows `cd moves the base`, `cd to a variable`, `cd with no operand`. `cd /p/src && touch x` cwd /p/free/t-1/docs -> ["/p/src/x"]; `cd $D; rm a` -> unjudged.
- 3: fixed: scanner.unwrap and assign, data `prefixes`, rows `prefix *`, `prefix with an option`. All eight inputs -> ["/p/a"]; `sudo -u x rm a` -> unjudged.
- 4: fixed: carries, data `flag` list, mv split into its own row, rows `cluster target`, `long target *`. `cp -rt dir a`, `cp --target-directory=dir a`, `cp --target-directory dir a` -> ["/p/dir"]; `mv --target-directory=dir a` -> ["/p/dir","/p/a"]. (The glued form is finding 18.)
- 5: fixed: lexer.step comment case, data `comment`, rows `comment *`. `cp a b # x` -> ["/p/b"]; `# it's step one\ntouch a` -> ["/p/a"].
- 6: fixed: scanner.parse, data `end_of_options`, row `end of options`. `rm -- -a` -> ["/p/-a"]; `touch -- -x` -> ["/p/-x"].
- 8: fixed: flagged and scanner.option, data `script_flags`, rows `sed *`. All four -> ["/p/f"].
- 9: fixed: scanner.resolve and drive, rows `tilde`, `colon is not a drive`, `drive stays`. `rm ~/x` -> unjudged; `rm a:b` -> ["/p/a:b"].
- 10: fixed: data `redirects` and `reads`, lexer.redirect, five rows. `>&f`, `>| f`, `&>> f`, `cat <<< x > f` -> ["/p/f"]; `tee f1 f2 < in` -> ["/p/f1","/p/f2"].
- 11: fixed: lexer.escape and guards, two rows. `rm a\<newline>b` -> ["/p/ab"]; `touch "a\$b"` -> ["/p/a$b"]. As the fix line asked, `dynamic` is guarded in quotes, so `touch "a\*b"` -> ["/p/a*b"] where bash writes `a\*b`: same directory, no verdict change, not a finding.
- 12: fixed: lexer and scanner types; measured under Size.
- 13: not fixed (part): the five rows were added; the `empty marks` row still asserts nothing (`name != "empty marks" &&` in TestPositionsUnjudged) and has no comment. Since Dialect.valid now refuses an empty entry, the row guards nothing. Fix: delete the `"empty marks": {...}` line and the `name != "empty marks" &&` condition. Test only; does not block.
- 14: fixed: forge/mechanisms.json row `factory/tools/hook`, detector and protects as the review said; the name rows dropped by ruling.
- 15: fixed: Positions doc says "command-string operand", fits doc says "a `root` verb". A sibling remains: finding 23.
- 16: fixed otherwise: Writer.valid refuses `when`/`skip` outside `all`, `verbs` outside `root`, `flag` on `last`/`root`; `flag` is also allowed on `all`. Fit (Deviation).
- 17: fixed: data `sinks`, scanner.add, row `dev null is a sink`. `echo hi 2>/dev/null` -> [].

## Deviation
`flag` on an `all` row: fit. mv needs its sources and its target, and the first row that fits wins, so no data-only shape gives both. The code cost is nil: apply adds `p.vals` for every row, so a `flag` row is "values only" and an `all` row "values and operands". The only extra is one condition in Writer.valid, which has the row `all row with flag`. Nothing simpler.

## Builder's unread forms
- `-tdir`: inside the reach: a miss (finding 18).
- `>&-` -> ["/p/-"]: acceptable false red. Closing a descriptor is rare in agent calls, and the position stays inside the cwd.
- `<&3` -> unjudged: acceptable false red. A read duplicate is rare in agent calls.
- `cd` in a pipeline or background: inside the reach (separators are the dialect's): a miss (finding 19).
- `-e`/`-f` only on a `skip` row: correct, not a defect. On a row with no script operand, `-f` is an ordinary flag (`rm -f a` -> ["/p/a"]).

## New findings
18. **A flag row's value is not read in two forms** (shell.go::carries, scanner.option, scanner.parse). `cp -tdir a` -> ["/p/a"], unjudged false; the real write is under /p/dir. `mv -ftdir a` -> ["/p/a"]. `cp -- -t a` -> [], unjudged false; the real target is a. fixes: in carries replace the cluster case with
`case len(f) == 2 && cluster(a.text) && strings.Contains(a.text, f[1:]):` / `return v, strings.HasSuffix(a.text, f[1:]), true`.
In option add before `case !next:`: `case !next && v.text == "":` / `p.bad = true`.
At the end of parse, before `return p`: `p.bad = p.bad || w.At == "flag" && len(p.vals) == 0`.
Rows in TestPositionsUnjudged: `"glued flag value": "cp -tdir a"`, `"flag after end of options": "cp -- -t a"`. `install -oroot a b` becomes unjudged too: a rare false red. Adds product logic (two branches). Blocks: no.
19. **A chdir that runs apart still moves the base** (shell.go::Positions, scanner.command). `cd sub | true; rm a` -> ["/p/sub/a"] and `cd /x & rm a` -> ["/x/a"], unjudged false; bash writes /p/a in both. fixes: data `"apart": ["|", "&"]`. In adapter.go::Dialect add `Apart []string \`json:"apart,omitempty"\``, and add `d.Apart` to the Concat in valid. In scanner add `apart bool`. In the Positions loop keep `prev`, the text of the previous sep, and before each `s.command(cmd)` set `s.apart = slices.Contains(d.Apart, prev) || slices.Contains(d.Apart, t.text)`; for the last command use `prev` only. In command the chdir branch becomes: `if s.apart { s.bad = true } else { s.chdir(args) }`. Row: `"cd in a pipeline": "cd sub | true; rm a"`. Adds product logic (a field, state, a branch). Blocks: no.
20. **`popd` is not a chdir** (data `chdir`). `pushd sub && rm a && popd && rm b` -> ["/p/sub/a","/p/sub/b"], unjudged false; b is /p/b. fixes: `"chdir": ["cd", "pushd", "popd"]`. A bare `popd` then has no operand, so the text is unjudged. Row: `"popd": "pushd sub && popd && rm b"`. Data and a test row only. Blocks: no.
21. **`ln -t` is read as `last`** (data writers). `ln -t dir a` and `ln -st dir a` -> ["/p/a"], unjudged false; the link is made under /p/dir. fixes: `{"cmd":["cp","install","ln"],"at":"flag",...}`. Row: `{"ln target", "ln -st dir a", "/p", []string{"/p/dir"}}`. Data and a test row only. Blocks: no.
22. **Stream devices are positions** (data `sinks`). `echo x | tee /dev/stderr` and `echo x > /dev/stderr` -> ["/dev/stderr"]. This is outside the project, so N1b-2 refuses an ordinary pipeline. fixes: `"sinks": ["/dev/null", "/dev/stdout", "/dev/stderr"]`. Data only (the sink branch has its row). Blocks: no.
23. **The head comment names tools** (shell.go package comment). "a size in `truncate -s 0 f` gives "0", a date in `touch -d 2020 f` gives "2020"" contradicts the same comment's "no shell, tool or harness name lives here" (sibling of 15). fixes: replace with "(a size or a date given to an option)". Wording only. Blocks: no.
24. **Test rows that assert the same branch** (shell_test.go::TestPositions). Mutant 3 turned `prefix then`, `prefix in grammar` and `prefix sudo` red together. `long target equals` and `mv long target keeps sources` both take carries' `--f=` case. `sed cluster` and `sed -n cluster` both take flagged's letter case. `sed -e attached` and `sed --expression=` both take option's prefix case with no value word. fixes: delete rows `prefix then`, `prefix sudo`, `long target equals`, `sed -n cluster`, `sed --expression=`. Test only. Blocks: no.
25. **Small cuts** (shell.go). `type op` is `token` without `lit`; use `token` in operators and match, and delete `op`. `b2i` has one caller; in option write `if slices.Contains(s.d.ScriptFlags, a.text) { return 1 }` / `return 0` and delete b2i. `lexer.stop` exists only for the trailing escape; in escape write `l.bad, l.i = true, len(l.s)` and drop the field and `&& !l.stop`. About 12 lines go; no logic changes. Blocks: no.

## Size
Script count (scratchpad t-10756IMT-2/funcs.py over shell.go): 464 non-blank lines, 414 without comments. The longest function is scanner.apply (28 lines). The deepest brace nesting in a body is 3 (targets, fits, carries, skipBodies). Every function is under the ruling's 40 lines. Rough cognitive count: apply 13, then targets 7, unwrap 7, step 6 (estimate, not verified; gocognit not installed). apply is the function I would bet on against the ceiling of 15. That is why finding 18's third line goes into parse, not into apply. If go-cognitive is red, move the `root` branch out of apply into its own method. What each group serves: lexer (step, char, escape, guards, plain, operator, redirect, skipBodies) serves 5, 10, 11 and 12. scanner.command, targets, unwrap, assign and chdir serve 2, 3 and 10. parse, option, carries, cluster, flagged and isOption serve 4, 6 and 8. resolve, add, join and drive serve 9 and 17. apply and fits serve the card and 1. Writer.valid serves 16. No other cuts beyond 24 and 25.

## Data
The point rows of factory/data/hook-points.yaml are byte-equal to 5ee7dc93. `git diff 5ee7dc93 2dac6366 -- factory/data/hook-points.yaml` removes only the line `  ]` (now `  ],`) and adds only `dialects`. The list fields `chdir`, `prefixes`, `script_flags`, `reads` and `sinks` are checked in Dialect.valid by one Concat that refuses an empty entry. TestHookDialects samples it with `empty prefix` and `empty sink`, and accepts `chdir and reads valid`. `comment` and `end_of_options` are strings, and empty means off. A bad row is refused naming `data/hook-points.yaml`: the test asserts the file in every refusal, and `flag as a string` is one such refusal.

## Trail
- Read: the review and the seams rulings; the diff of all six files; shell.go whole; shell_test.go TestPositionsUnjudged; adapter.go::readHook; the TestHookDialects tail; base shell.go function list (`git show 0cc3643b:...`).
- Probe: scratchpad t-10756IMT-2/probe (`replace factory => worktree`), 137 inputs: 42 of the first review, 7 of the builder's forms, 88 new. Misses and reds are quoted in findings 18-22. Also: `rm a 1>&2` -> ["/p/a","/p/1"] (rare false red); `cd -P sub`, `cd -- sub`, `sudo -- rm a` -> unjudged (rare false reds). Correct: `env FOO=1 cd sub && rm a` -> ["/p/sub/a"]; `cat <<EOF # it's\nbody\nEOF\ntouch c` -> ["/p/c"]; `cat <<EOF > f\n# not a comment 'x\nEOF\nrm a` -> ["/p/f","/p/a"]; `cd /dev && echo x > null` -> []; `cd sub && rm a` with cwd "" -> ["sub/a"]; `cd sub && git checkout .` -> ["/p"]; `git status` with root "" -> [] judged; `cd sub\r\nrm a\r\n` -> ["/p/sub/a"].
- Mutants via `python -B forge/tools/mutate_once.py --root <scratch clone of w/t-10756IMT at 2dac636, status empty, shell.go sha256 4c598ab0d8337ef2 = worktree> --package tools/hook --test TestPositions`. Control: `ok factory/tools/hook`. (a) chdir `s.cwd = p` -> `_ = p`: killed (`cd moves the base`). (b) comment case prefixed with `false &&`: killed (`comment ends the command`, `comment with a quote mark`). (c) `listed := false`: killed (`prefix then`, `prefix in grammar`, `prefix sudo`). Status was empty after each run, and shell.go hashed 4c598ab0d8337ef2 again.
- `go -C factory test -count=1 ./tools/hook/ ./tools/host_adapter/ ./tools/rows/`: `ok factory/tools/hook`, `--- FAIL: TestProfileNotRegular ... symlink ... A required privilege is not held by the client.`, `FAIL factory/tools/host_adapter`, `ok factory/tools/rows`. That is the only red, and it is red on the base too (first review). `gofmt -l factory/tools/hook factory/tools/host_adapter`: empty. Worktree `git status --porcelain`: empty. universality.py was not re-run.
