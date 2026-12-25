# Re-review t-10994AQF: foreign_write.py, main-checkout rule (L-642XKW), 42223649 on head 4c3c72f1

verdict: blocker -- every command of the first review is fixed, but `&&` lists still reach main four ways the old hook refused (findings 1-4). failure_class: spec: the first review's rule B itself has holes 1 and 2; the builder built it as written.

A: fit_with_fixes -- segments and the `)` event carry the operator; the `)` part is a right addition (`(true) || cd ...`). Missing: `&` must act on the whole `&&`/`||` list (finding 2)
B: blocker -- `cd -` and popd inside the hold (1), `cd P && x &` (2), bare pushd and Push-Location (5)
C: blocker -- base and track are both judged, but a path pattern (`cd ../m*`, `git -C ../m*`) is judged by its parent and passes (4)
D: fit -- the door is printed only when the track alone refuses and the base is absent; row R6 holds it
E: fit -- letter, dirt check and hint read the existing directory; R8, P12 and `git add ../sub` behave as asked
docs: fit_with_fixes -- the residuals asked for are in both docstrings; the comment residual understates its effect, and shell words, backticks and a failing cd to an existing directory are not named (6)
rows: fit_with_fixes -- all 18 rows of the first review are present with its cwd, command and want; one mutant survived (`cd P & CI` has no row); 14 rows to add
q1: fit_with_fixes -- the invariant wins: the refusal is wrong and is fixed in this round at no cost in safety (3)
q2: blocker -- both forms really commit to main, both are new against d1848f6e (refused there); fix in the tokenizer, not in the track (3b)
safety: blocker -- yes: findings 1, 2, 3b, 4 and 5; beyond those, the forms of finding 6 and the subcommands that have no letter

Notation: M = main checkout, X = its parent, P = a plain directory, W = a linked worktree, CI = `git commit --allow-empty -m x`. "Real" = run by bash in a throwaway world, M compared before and after. Every command under 1-4 really commits to M, passes at 4c3c72f1 and was refused at d1848f6e, except where noted.

## Findings

1. **A `cd -` or popd while the track is held. Blocks. Surface: the hold.** The held track is not judged, and the base ignores `cd -` and popd, so nobody sees the return. From M:
   - `mkdir -p P/k && cd P/k && cd - && CI`
   - `mkdir -p P/k && pushd P/k && popd && CI`
   - from W: `cd M && mkdir P/k && cd P/k; cd -; CI`
   - PowerShell, by the hook only: `cd P/n && chdir M && git commit -m x`
2. **`&` puts the whole list in the background, not its last command. Blocks. Surface: operators.** `step` looks only at the operator right after the cd. From M: `cd P && true & CI`, `cd P && sleep 0 &` newline `CI`, `cd P && (true) & CI`. A server start followed by a commit has this shape.
3. **q1, the `)`. Fix before merge. Errs red.** These are refused with door D and never touch M: `mkdir -p P/k && cd P/k && git init -q && X=$(date) && CI`; `cd /nonexistent && (true) && CI`; `mkdir -p P/k && cd P/k && (git init -q; CI)`. The reason to end the hold at `)` is gone, because the `)` event now carries the next operator: `&&` and `|` keep the hold, anything else ends it. `cd /nonexistent && X=$(date); CI`, the same with `||`, `&`, a newline, `>f;` and `2>&1;`, all really commit and all stay refused under the fix.
3b. **q2, comments. Blocks.**
   - new: from P, `cd M # text` newline `CI`; from M, `cd /nonexistent && true # x &&` newline `CI`; from M, `true # ; cd P` newline `CI`
   - not new, but the likeliest of all: from M, `# don't` newline `CI`. The apostrophe opens a quote and the rest of the call is not read. d1848f6e passes it too.

   A track-only fix is not possible: after `tokens` the quotes are gone, so `git commit -m "#12"` and a comment look alike. The fix belongs in `tokens`, which `targets` also uses, so the protected-roots judgment changes on commented text: `# don't` newline `rm <root>/x` is now seen, and `rm x # <root>` is no longer refused. That crosses the builder round's non-goal, so **the Lead decides**. I propose taking it. Otherwise the docstring must say that an apostrophe in a comment hides the rest of the call, and S5-S8 are dropped.
4. **A path pattern. Blocks. Surface: words the hook cannot resolve.** `existing_dir("X/m*")` is X, a plain directory, so the rule passes: `cd ../m* && CI` and `git -C ../m* commit` from M, `cd X/m* && CI` and `git -C X/m* commit` from P.
5. **Bare pushd. Fix before merge.** From M, `pushd P; pushd; CI` (Bash swaps back) and `pushd -n P; CI` (does not move) pass. PowerShell `Push-Location; cd P; Pop-Location; git commit`, a common idiom, also passes: read from the code and run through the hook, not in PowerShell.
6. **Docstrings. Fix before merge.** Green forms not named:
   - new against d1848f6e: `{ cd M; CI; }`, `if cd M; then`, `time cd M` from P; a cd in backticks; `pushd +1`; a cd to an existing directory that fails (`rm -rf P/d; cd P/d; CI`)
   - old: `{ CI; }`, `! CI`, `if true; then CI; fi` from M; `<<\EOF`, and `<<` inside `$((1<<2))`, after which nothing is read
   - by design, no letter: `git reset HEAD~1`, `git branch -f`, `git update-ref`. The letters are outside this review; one clause should say the rule covers only the listed subcommands.

   Do not close the shell words in the track: reading `then cd P` would open `if ...; then cd P; fi; CI` from M, refused today.

## The fix

File forge/hooks/foreign_write.py. Working diff with docstrings and rows, against 4c3c72f1: `/tmp/claude-0/s/045743435767/scratchpad/t-10994AQF-c2/proto2.diff` (sha256 adfc350c...). The words bind; the diff is an aid.

- **Two shells, one walker.** `tracks` carries `ok` (every cd works) and `fail` (a cd to an absent directory fails). Both follow `cd -`, pushd, popd, chdir and Push-Location. `walk` and its base do not change.
- **Judged places** in `main_rule`: the base and `ok` always; `fail` unless held. Door D only when `fail` alone refuses and the base is absent.
- **Hold.** Starts as now. `&&` and `|` keep it, any other operator ends it. `(` and `)` do neither: after `)` the next operator decides. A subshell opened under the hold runs only where `ok` stands, so inside it `fail` is `ok`; `)` restores the outer state.
- **`&`** restores both shells to where they stood at the head of the list. A list starts at `;`, a newline, `&` or `(`.
- **pushd** with no argument swaps in Bash; Push-Location with no argument remembers the current directory. With `-n` neither pushd nor popd moves.
- **Pattern.** In `main_refusal`, an absent tree whose path holds one of `*?[{` is judged as itself, as at d1848f6e: git's error, so refused.
- **Comments** (Lead's decision). In `tokens`, an unquoted `#` where a word would start is skipped to its line end, PowerShell `<# ... #>` to its close. Use a helper: inline, `tokens` has complexity 22, over the limit of 20.

Rows for test_main_checkout_rule_tree_not_there, strongest first:

| row | cwd | command | want |
|---|---|---|---|
| S1 | M | `mkdir -p P/n && cd P/n && cd - && CI` | c |
| S3 | M | `cd P && true & CI` | c |
| S5 | P | `cd M # text` newline `CI` | c |
| S6 | M | `# don't` newline `CI` | c |
| S9 | P | `cd <M less its last letter>* && CI` | c |
| S11 | M | `mkdir -p P/n && cd P/n && git init -q && X=$(date) && CI` | 0 |
| S13 | M | `cd /nonexistent && X=$(date); CI` | c |
| S7 | M | `cd /nonexistent && true # x &&` newline `CI` | c |
| S2 | M | `mkdir -p P/n && pushd P/n && popd && CI` | c |
| S4 | M | `cd P & CI` | c |
| S10 | M | `pushd P; pushd; CI` | c |
| S12 | M | `mkdir -p P/n && cd P/n && (git init -q; CI)` | 0 |
| S14 | M | `cd /nonexistent && (true) \|\| CI` | c |
| S8 | M | `true # ; cd P` newline `CI` | c |

S4, S13 and S14 are green before the fix: S4 kills the surviving mutant, S13 and S14 guard the q1 change. The other 11 are red before (matrix column `new`). If the budget binds, cut from the end.

**Read against the same question, by running it.** 182 commands in real bash:

| version | changes M but passes | leaves M alone but refused |
|---|---|---|
| 4c3c72f1 | 46 | 19 |
| proposed | 24 | 12 |

The set was picked to hit weak spots; the counts are not rates. All 24 left are named above or in the first review, except `cd P P/d` (Bash: too many arguments), which counts as a cd that fails, and `git commit -- a.py`, allowed by design. No command refused at 4c3c72f1 that changes M passes under the proposal. One safe command is newly refused, `cd X/{m,} && CI`, as at d1848f6e. On the first 74 commands both versions give 8 and 8. The prototype passes the header's test selection plus test_dispatch_checks (86 passed). Highest complexity: `tokens` 19, `move` 16, `main_rule` 16. PowerShell was never run, only judged by the hook.

Proposed node, for the coordinator to open with an id, executor a builder: the older tokenizer and parser gaps shared with the protected roots (`<<\EOF`, `<<` in `$((...))`, a git command after `then`, `{`, `!`, `do`).

## Seam and class notes

class completeness: walked cd, `cd -`, pushd and popd (bare, -n, +N), chdir, Push-Location, subshell, `$(...)`, backticks, braces, `if`, `!`, `time`, all separators and `|&`, redirects, comment, here-document, line continuation, `&&` before a newline, patterns, escaped character. Continuations and plain here-documents are right.
readers: dispatch.py `script_args` and retro.py `store_tools` read only `ev[0]` and `ev[1]`, unaffected by the operator; with the comment fix they stop counting commented-out runs. test_hooks.py reads walk's base last: unchanged.
builder's deviations: the `)` operator: right; `walk` as a view of `tracks`: right, one walker; `refusal_at` split: right; P6-P8: as asked; PowerShell words with no row: accepted, S1 and S10 cover the same code apart from the bare Push-Location branch
one road: fit -- no project, language or case name in the mechanism
factory node: none -- a forge hook
otherwise: blocker -- tried an unread word per choice: a pattern passes (4); a variable stays put; an unlisted operator ends the hold
VARIETY: fit -- a refusal costs one call and names a door
architecture: AR-27 touched and named in the commit message; findings 1, 2 and 4 breach it
tests: fit_with_fixes -- see rows; expected values come from the first review, no duplicate row, one world
DUPLICATION AND CONSISTENCY: none found: grepped `fw.events`, `fw.walk`, `fw.tracks` over forge/*.py; one tokenizer, one walker
CODE QUALITY: fit -- no function over 60 lines; complexity as the builder reported, under 20
ratchet raises: none in the fix diff (two files)
builder's `similar:` and `friction:`: not attached, not checked. CI run of the branch: not read

## Spot-checks

- Header DoD, first command, rerun at 4c3c72f1: `79 passed, 335 deselected in 6.45s`. `ci.py --local` not rerun, taken from the Lead.
- First review's 74 commands: 8 change M but pass, 8 are refused for nothing. Reproduced.
- `git diff 42223649 HEAD` over the two files is empty: the merge changed neither.

probe 1: `op in ("|", "&")` -> `op in ("|",)` in `step`: outcome: survived (row S4)
probe 2: `held=s.held and op in ("&&", "|")` -> `held=s.held`: outcome: killed
probe 3: `cd -` leaves the track where it is: outcome: killed

All by `forge/tools/mutate_once.py --root /home/user/wt/t-10994AQF`, test_main_checkout_rule_tree_not_there; control 1 passed; `git status --porcelain` empty before and after.

## Trail

Read: the fix diff, first review, header, foreign_write.py whole, test_hooks.py 1880-1960, dispatch.py 660-690, retro.py 150-180, `path_form` in _io.py. In `/tmp/claude-0/s/045743435767/scratchpad/t-10994AQF-c2`: `matrix.py` with `q.py`, output `o3.txt` (columns: real, d1848f6e, 53a1a4a2, 4c3c72f1, proposed); `ps.py` for PowerShell; `cl` holds the prototype.
