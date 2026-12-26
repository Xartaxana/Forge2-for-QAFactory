# Spec: retro.py names the destructive commands a session ran

Draft t-11117NCK (designer). Brief: `forge/specs/20261226-retro-destructive-brief.md` (record L-677NCK), amended by the Lead's message to t-11117NCK (measured differential run; R10's relation per row). Recon: `forge/specs/recon/20261226-retro-destructive-recon.md`. Forks R1..R10 are followed; the two places where they meet a fact they did not know are F1 and F2 (section 6). The card runs on the recommendations.

## Revision r3 (26.12.2026, the re-spec after the second spec reject; written by the session on the Architect's model)

Re-review verdict `forge/specs/reviews/t-11118NCK-retro-destructive-code-r2.md` (blocker, cause spec) on head 82e9cc1e: F1-F6 fixed as prescribed; G1 (a secret reaches the line by three more roads), G2 (an operand's brace cuts a PowerShell command), G3 (a missing row).

The card judged as a task (`forge/COORDINATOR.md`, Escalation and delegation): two reviews each found the next member of one class, so the statement was wrong, not the work.
- **I3 was a list.** It named three carriers of a secret, and `shown` printed the words and hid the listed ones. Each review found the next carrier (a wrapper's tail, a substitution, what a find runs, the directory, a nested backtick, `--exec 'T=x y'`). The direction of error of the line was never written. r3 writes it and states I3 as a rule over every shown word and over the directory: 1 (I3, E10), 3.1 (`SECRET` replaces `RUN_INSIDE`), 3.2 item 10.
- **PowerShell had no model of its own.** M1-M5 are bash's; PowerShell blocks came in by three fixes (plan F2, code F3, G2), each a rule about one brace. r3 gives the model M6: a brace is read both ways and the reading with more findings stands, the device R4 already uses for `#`. 1 (M6, residuals), 3.2 item 6 (`blocks` replaces `statements` and `closed`).
- G3 -> the row, 3.5.

**The plan review of r3** (`forge/specs/reviews/t-11118NCK-retro-destructive-plan-r3.md`, blocker, cause spec, on 25f86604) found both rules not right yet as first drafted, and gave the right ones with texts it ran together. They stand below as r3; the first draft is in the history of this file.
- P1, P2 -> M6: a brace pair that opens and closes inside one word beside other text is that word's (`"${d}/x"`, a GUID in a registry path), not a block: the first draft counted such removals 0 and could hide an operand on a tie -> 1 (M6), 3.1 (`PIECE`), 3.2 item 6 (`blocks`).
- P3, P4, P5 -> I3: the first draft looked inside one word, but a secret may stand in the next words, which belong to another command (a substitution the tokenizer split, what a find runs, a comment, a later PowerShell block), in a URL whose `@` was cut off, or in the tail of a substitution inside the directory. The line now ENDS where another command's words may begin; a URL shows its scheme only; an uncertain directory is `?` -> 1 (I3), E10, 3.1 (`SECRET`; `USERINFO` removed), 3.2 items 7 (`moved`) and 10 (`shown_words`, `shown`).
- P6 -> the residual lists -> 1. P7 -> E10. P8 -> rows -> 3.5.
- Cost taken: a URL no longer shows its host, and what a find runs is not named. I3's direction allows both.

Measured, in a clone of 82e9cc1e with these texts. By the plan critic (`scratchpad/t-11118NCK-critic-3`): the DoD command `162 passed, 293 deselected`; of 20,000 generated PowerShell block forms none counts lower than on 82e9cc1e (1,043 did with the first draft); 61 forms that carry a secret, 0 reach the line; 13 mutants each turn a test red; a line of 34,000 characters takes 0.06 s, `iex` three deep over 1,000 blocks 0.09 s. Re-run by the Lead in its own clone (`scratchpad/L-677NCK-3`): the DoD command `162 passed, 293 deselected`; 73 forms that carry a secret (40 of the first probe, 33 new), 0 reach the line (13 of the 40 do on 82e9cc1e); of 22 PowerShell forms none counts lower than on 82e9cc1e and 6 count higher (the three of G2; a block after an option; an empty block before `else`; a case of `switch`). `retro.py` there has 994 nonblank lines (988 on 82e9cc1e). One form counts lower than on 82e9cc1e and is named in the residuals: `ri -r /tmp/t9/x "}b"`.

**The code re-review of the r3 fix round** (`forge/specs/reviews/t-11118NCK-retro-destructive-code-r3.md`, blocker, cause spec, on df63dc3c): the builder applied the texts exactly; G1-G3 are closed; I3 holds as stated (no breach in the critic's 68 forms). One finding blocks, in M6: a word that is one brace pair (`"{90140000-0011}"`, a folder named by a GUID) was decided for the block, and nested pairs (`"a{b{c}}"`) were split, so such removals counted 0 (1,089 of 12,000 generated forms below 82e9cc1e).
- H1 -> M6: pairs inside a pair are the word's too (three deep); a word that is one pair is undecidable once the tokenizer dropped its quotes, so by R4 the split reading is made both ways -> 1 (M6, the green residual, now named by its cause: a brace in a quoted operand that does not close in its word), 3.1 (`PAIR`, `WORDS`, `INWORD`, `PIECE`), 3.2 item 6 (`blocks(fw, c, piece)`, three lines of `programs`), 3.5 (a T1 row).
- H2 -> a killing row for the hiding in the directory -> 3.5 (T2, total 13).

Measured with these texts, by the critic (`scratchpad/t-11118NCK-critic-4`): the DoD command `163 passed, 293 deselected`; 72,000 generated forms in three pools: with no lone brace none counts below 82e9cc1e; six mutants each turn a test red; 40,000 characters 0.18 s. Re-run by the Lead (`scratchpad/L-677NCK-4`): `163 passed, 293 deselected`; the 40 secret forms, 0 shown. `retro.py` there has 996 nonblank lines.

**The re-review of that fix round** (`forge/specs/reviews/t-11118NCK-retro-destructive-code-r4.md`, fit_with_fixes, on 8ddc20d2): H1 and H2 closed, the diff equals the prescribed texts, M6 holds as stated; 66,000 generated forms, none below df63dc3c, below 82e9cc1e only forms of the named residuals. One fix, J1: the T1 row's nested operand is three pairs deep, so the stated bound of `PAIR` has a killing row -> 3.5.

## Revision r2 (26.12.2026, after the code critic; the spec follows the fix round)

Code critic verdict `forge/specs/reviews/t-11118NCK-retro-destructive-code.md` (blocker, cause spec) on head 23de89ee, each finding -> change -> section:
- F1 -> a `checkout` with no `--` is given to the classifier as options, `--`, the rest, so it never asks git whether a word is a commit (the r1 premise "with NOWHERE `commit_word` is False" was false with `GIT_DIR` set, and a NUL in the word crashed `write`) -> 3.2 item 2
- F2 -> a wrapper's tail whose head starts with `-` is no command; a substitution inside a shown word is printed `$(<cut>)` -> 3.2 items 6 and 10
- F3 -> in PowerShell a `}` in excess of `{` ends a command and a block may be glued to its word (`statements`) -> 3.2 item 6
- F4 -> a block whose `id` or `tool_use_id` is a list or an object is skipped by the line reader -> 3.3
- F5 -> test rows for the window start, hide-then-cut and F1-F4 -> 3.5
- F6 -> `USERINFO` bounds its scheme (`{0,30}`) -> 3.1
- F7 -> dropped by the Lead: the SKILL bullet stays wrapped under 200 bytes a line (`.claude/agents/builder.md`), its words unchanged
- named residual, errs green: the count is of commands in the text, so a loop body that runs three times is one -> 1

## Revision r1 (26.12.2026, fixes applied by the Lead)

Plan critic verdict `forge/specs/reviews/t-11117NCK-retro-destructive-plan.md` (blocker, cause spec), each finding -> change -> section:
- F1 -> pathspecs gain the last-component rule; temp roots are text, `tempfile` dropped; T2 gains the absolute-directory case -> 3.1, 3.2 items 2 and 9, 3.5
- F2 -> PowerShell words lose a trailing `}`; the PS row of T1 -> 3.2 item 6, 3.5
- F3, F10 -> the residual lists -> 1, 8
- F4 -> the B9 text looks for a silent miss; the detector cell -> 3.4
- F5 -> `checkouts` takes the named targets only -> 3.2 item 8, 9
- F6 -> no `cwd`, no scratch -> 3.2 item 9
- F7 -> PowerShell operands -> 3.2 item 4
- F8 -> T3's cases are rows of T1 -> 3.5
- F9 -> `DESTRUCTIVE_SINCE` against the merge day; tests take their days from it -> 3.1, 3.5
- F11 -> the SKILL line names cut lines -> 3.4

## 1. Statement

**What.** `retro.py` (`write`, `check`, `sum`) gains one counter: label `destructive commands`, key `destructive`. It counts the commands the session ran that discard what git cannot bring back, read from the session's transcripts inside the retro window. One detail line per finding. A non-zero total owes a reason, as every counter of `NAMES` does.

**Owner and class.** The count is data (code), class presence. Whether a finding was right is judgment: the Lead writes the reason, the weekly reading (B9) reads it. Nothing is refused.

**Model of shell** (R1-R3; the reader is `foreign_write`, no second tokenizer):

- M1. A text is a sequence of segments, as `foreign_write.walk(text, cwd, ps, plain)` gives them: parsed `Cmd` (head, args, cwd, ps, env), redirects, base directory. Quotes are removed, heredoc bodies and comments are skipped.
- M2. A segment runs the program at its command position:
  - the head, after `VAR=` prefixes;
  - after a **shell word** (`SHELL_WORDS`): the very next word, repeated;
  - after a **wrapper** (`WRAPPERS`), whose own options are not modelled: the first later word from which the rest reads as a command that acts (destroys, or makes a checkout). At most one per wrapper;
  - `find`: the words after `-exec`, `-execdir`, `-ok`, `-okdir`, and `-delete` as find's own removal. An escaped parenthesis makes the tokenizer split a find, so a segment whose head starts with `-` is read as the rest of a find.
- M3. An interpreter string is a text of the same model, to depth 3: `-c` of `bash sh zsh dash`, `eval`, `iex`, `Invoke-Expression`, `-Command` of `powershell pwsh`, `/c` and `/k` of `cmd`.
- M4. A word that still holds `$(` was quoted (an unquoted `$(` is an operator to the tokenizer, and its body is already a segment). The tokenizer does not say which quote it was, so by R4 it is read as run: the text between the first `$(` and the last `)` of the word, same depth.
- M5. Everything else is data: an argument of `echo`, `printf`, `grep`, a quoted string, a heredoc body, a comment.
- M6 (r3). PowerShell: the tokenizer knows no block, it leaves every brace on its word. A segment is therefore read whole and split, as R4 reads a `#` both ways. Whole: the braces are part of their words, the segment is one command (`ri $f.Where{ $_.x } -r`, `ri 'a}' -r`). Split: a brace ends a command, opening or closing, so what a block holds stands at command position (`if ($x) { ls } else { git reset --hard }`, `%{ri $_ -r}`, `try{git stash drop}catch{git clean -fd}`, a block after an option, a case of `switch`); except a pair that opens and closes inside one word beside other text, with the pairs inside it: it is that word's (`"${d}/x"`, `"HKCU:\a\{1-2}"`, `x{0}`, `"a{b{c}}"`). A word that is one pair may be a block (`{ls}`) or an operand (`"{90-1}"`), and the tokenizer drops the quotes that tell them apart: the split reading is made both ways. The reading in which more commands act (destroy, or make a checkout) is the segment's; on a tie the split one, first the one that keeps such a pair as an operand, whose operands carry no brace of a block (a brace is no literal path, so the whole reading of `if (Test-Path /tmp/x) { ri /tmp/x -r }` would lose the scratch exemption). A quoted word is one word, its braces split nothing into a command (`Write-Output "{rm -r b}"`).

**What destroys** (R5). A command that discards uncommitted changes, untracked files, a stash, commits no other ref holds, or published history. A dry run discards nothing.

| command | destroys when |
|---|---|
| `git reset`, `clean`, `checkout`, `restore` | `foreign_write.LETTERS[sub](pathspecs(sub, rest), NOWHERE) == "a"` (F1) |
| `git checkout`, `git switch` | also `-f`, `--force`; switch: also `--discard-changes` |
| `git stash` | `drop`, `clear` |
| `git worktree remove` | `-f`, `--force` |
| `git branch` | `-D`, or `-d`/`--delete` with `-f`/`--force` |
| `git push` | no dry run, and: `-f`, `--force`, `--force-with-lease`, `--force-if-includes`, a refspec beginning `+`; or a published ref removed: `-d`, `--delete`, `--mirror`, `--prune`, a refspec beginning `:` with a name after it (F3) |
| `git rm` | `-f`, `--force`, with no `--cached` and no dry run |
| `git reflog` / `git prune` / `git gc` | `expire`, `delete` / no dry run / `--prune` or `--prune=...` |
| `rm` | a short cluster of rm's letters holding `r` or `R`; a prefix of `--recursive` from `--r` on |
| `find` | `-delete` |
| `rmdir`, `rd`, `del`, `erase` | cmd's switch `/s` (also `//s`, `/s/q`) |
| PowerShell `Remove-Item`, `rm`, `ri`, `rmdir`, `rd`, `del`, `erase` | `-Recurse` or a prefix of it, not `:$false`; no `-WhatIf` |

A move the branch's own reflog brings back (`branch -f`, `checkout -B`, `commit --amend`, `rebase`) is not in the table. A new form is a row here and a test row.

**Direction of error** (R4). Advice with a reason owed, never a gate. A false finding costs at most one reason line; a miss is silent. So undecidable text is counted: a variable or substitution in a path, a command behind `&&` that may not have run, a call with no result, a name that may be a directory. With a `#` in the text both `foreign_write.readings` are read; the one with more findings is the count.

**Residuals that err green (the whole list):**
- a heredoc body fed to a shell; a script file; an alias or function call; another language; an encoded PowerShell command; text past depth 3;
- backticks (R3; a `<` row of the table);
- a loop body: the count is of commands in the text, never of the times bash ran them;
- a message or string whose own double quotes break its quoting: what follows may be swallowed (`git commit -m "$(cat <<'EOF' ...)" && git push --force`);
- a named file given to `restore`, `checkout --` or a plain `rm` (R5 counts broad and recursive forms only);
- a here-string fed to a shell; a program outside the tables that runs its argument (`trap`, `coproc`, `ssh`, `su -c`); `powershell` with a string and no `-Command`; a `cd` inside `eval`; a tool other than Bash and PowerShell that runs a command;
- an unquoted `$(...)` in the middle of a command, which splits it (`git -C $(pwd) reset --hard`); a quoted `$(...)` inside a `VAR=` prefix before a command;
- `git checkout <word>` with no `--` where the word is a directory (read as a branch); a directory whose name has an extension (`restore -- v1.2`);
- a relative path after a literal `cd` that failed and was joined by `;`, when that cd named a temp folder; a clone made by a script or to a path behind a variable;
- a PowerShell pipeline whose `Get-ChildItem` is recursive and whose `Remove-Item` is not;
- PowerShell (M6): a removal whose operand is a parenthesis (`Remove-Item (Join-Path a b) -Recurse`: the tokenizer splits it there); a removal whose options come by splatting (`ri @p`); a segment with two commands of which one has an operand that holds a script block (`try { ri a -r } catch { ri $f.Where{ $_ } -r }` is 1: one reading stands for the whole segment); a statement on the same line after a block glued to its word (`else{ls} git reset --hard`); a brace in a quoted operand that does not close in the same word, or closes more than three pairs deep (the tokenizer drops the quotes, so it reads as a block's), where the whole reading does not reach that removal, in a glued or a later block (`%{ri 'a{b' -r}`), or where a temp path stands before the brace (`ri -r /tmp/t9/x "}b"`); all counted on 82e9cc1e.

**Residuals that err red:** `timeout 5 git rm -r x` (a wrapper reads every later word); a single-quoted `$(...)`; a file with no extension named to `restore`/`checkout --` (`Makefile`); a multi-line message whose own double quotes break its quoting; a function body that is never called; a comment that holds `;` and a destructive command (`ls # note; rm -rf x`); in PowerShell a block that is only stored or printed (`$b = { ri a -r }`, `echo {git reset --hard}`), and a quoted lone brace before a destructive text (`Write-Output "}" git reset --hard`); in PowerShell a removal whose option stands in a later block (`if ($x) { ri b } else { gci c -r }`) or whose `-WhatIf` stands after a script block (`ri -r $f.Where{ $_ } -WhatIf`).

**Invariants.**
- I1. The block is a function of the journal and transcript lines dated up to the window end, never of the disk at count time: `check` on the same host after a worktree is gone is still green.
- I2. Absent is never zero.
- I3 (r3, a rule, not a list of carriers). The detail line is committed, so its direction of error is the reverse of the count's: a word hidden for nothing costs a look into the transcript, a shown secret cannot be taken back. The line shows the destroying command alone, never the wrapper, the interpreter or the `VAR=` prefix around it. The line ends where the words of another command may begin: at the first substitution (`$(` or a backtick), at what a `find` runs, at a word that starts with `#`, at a PowerShell brace that is no part of a word. Of each word before that, and of the directory, it shows nothing after the first `=` and nothing after the scheme of a URL (a user-info cannot be told from a host once its `@` is cut off). A directory that is not certain (`lost`, or a backtick in git's own options) is `?`. Named residual, shown: a secret that is a bare word of the destroying command itself (a path's component, the separate value of an option, `${T:-secret}`), and text the tokenizer joins to it through broken quoting (`rm -rf $'a\'b'; curl -u u:x 'y'`).
- I4. The bytes of a file whose window starts before `DESTRUCTIVE_SINCE` do not change on a recount.
- I5. A command a hook refused is counted once, by the journal.

**Variety walk** (`forge/siblings.md`). Axis 1 (one road for one action): covered. Shell is read by the hook's walker, transcripts by `band.transcripts` and retro's one line reader, both shells by one table with a `ps` flag from the tool name; no per-language road. No `narrows`.

## 2. Edges

| edge | decision | invariant | test |
|---|---|---|---|
| E1 a command the hook refused | not counted: the paired result is an error whose text starts `PreToolUse:`, or its line carries `permissionDecision` with decision `reject` and source `hook` | I5 | T2 |
| E2 the text in a heredoc, quotes, grep, echo, comment | not a run | M5 | T1 |
| E3 a removal in scratch or temp | not a finding when every operand is a literal path strictly inside a temp root or a `scratchpad` folder, and the directory is certain; still counted when it is, holds or lies inside a checkout the session made EARLIER | R7 | T1 (scratch rows) |
| E4 `&&` and `;` | each segment judged; two findings are two | M1 | T1 |
| E5 a subagent's transcript | counted, detail says `sub` | R9 | T2 |
| E6 no transcript here | line absent; `NO_TX` stands as today | I2 | T4 |
| E7 an older file | window before `DESTRUCTIVE_SINCE`: no line; `sum` prints `destructive commands: not counted for k of n sessions` | I2, I4 | T5 |
| E8 a cloud session read elsewhere | `sum` takes the file's count, `check` drops the line and its details from the comparison, exit 0 | I2 | T4 |
| E9 more details than room | destructive details stand last, so they are cut first; the total stays, the marker ends the block | total never cut | T4 |
| E10 a credential | per shown word and for the directory: what follows the first `=` or a URL's scheme becomes `<cut>`, BEFORE the cut to 100; the line ends at a substitution, at what a find runs, at a comment and at a PowerShell block's brace; an uncertain directory is `?`; a wrapper, an interpreter and `VAR=` prefixes are not printed | I3 | T2 |
| E11 wrapper, shell word, interpreter string | M2, M3 | R2, R3 | T1 |
| E12 a line outside the window | not counted, by the tool call's own time, not the result's; a checkout made before the window start still counts for E3 | I1 | T2 |
| E13 a PowerShell call | read with `ps=True` | one road | T1, T2 |
| E14 a CUT file checked where no transcript is | the recount is cut as if the dropped details were still there; an edited marker is red | L-457WAS | T4 |
| E15 the disk changed between `write` and `check` | no disk question reaches the verdict (F1) | I1 | T1 (rows name absent paths) |
| E16 a call with no result, or the same id met twice (a copied transcript) | counted; once | R4 | T2 |
| E17 a broken call: `input` no dict, `command` no string, no `cwd` | skipped; skipped; directory `?`, and a relative path is never scratch | no crash of `write` | T2 |

## 3. Builder card (one builder)

**owns:** `forge/tools/retro.py`; `forge/tests/test_retro_destructive.py` (new); `forge/mechanisms.json`; `forge/calibration.md`; `.claude/skills/session-retro/SKILL.md`; `forge/tests/test_start_tools.py` (one assertion, F2).

**non-goals:** no edit under `forge/hooks/`, of `trail.py`, `dispatch.py` or `measure/`; no new hook, journal event or CI row; no refusal of a command.

**DoD** (one command):
`python -B -m pytest forge/tests/test_retro_destructive.py forge/tests/test_start_tools.py forge/tests/test_token_tools.py forge/tests/test_calibration.py forge/tests/test_journal_dispatch.py -q -p no:cacheprovider -k "destructive or retro or calibration or trail"`
The hand-back also states: nonblank code and test lines added; the seconds of the new test file (at most 10); the seconds of `retro.py write` on one real session before and after, or `not measured: no transcript here`.

**complexity:** every new function stays under the `crap_limit` of `forge/budgets.json` (20) with its tests' coverage: a function the sketch makes too branchy (`expand`, `destroys`, `git_destroys`) is split into helpers, the behaviour unchanged. `crap` is not judged on a cloud host (`forge/CLOUD.md`): CI reads it.

**estimate:** 230 nonblank code lines (docstring, constants and changed callers included), at most 170 test lines. An estimate, not measured.

### 3.1 New constants in `forge/tools/retro.py`

Beside `EVIDENCE_SINCE`:

```python
DESTRUCTIVE_SINCE = "2026-12-28"  # the first day the destructive counter is written: an earlier window never held it
COUNTED = {"evidence": "ev_counted", "destructive": "ds_counted"}  # key -> marker: a counted zero prints, an uncounted one is absent
DEPTH = 3  # an interpreter string inside a string: how deep it is read
NOWHERE = "/nonexistent-retro-tree"  # the tree given to the hook's classifier: no question reaches the disk
SHELL_WORDS = ("then", "do", "else", "elif", "if", "while", "until", "!", "{", "try", "catch", "finally")
WRAPPERS = ("sudo", "doas", "env", "timeout", "nohup", "nice", "ionice", "stdbuf", "setsid", "time", "watch", "command",
            "builtin", "exec", "xargs", "winpty", "foreach-object", "%", "foreach")
FIND_RUNS = ("-exec", "-execdir", "-ok", "-okdir")
SH, EVAL, PWSH = ("bash", "sh", "zsh", "dash"), ("eval", "iex", "invoke-expression"), ("powershell", "pwsh")
CMD_REMOVE = ("rmdir", "rd", "del", "erase")
PS_REMOVE = CMD_REMOVE + ("remove-item", "ri", "rm")
RM_TREE = re.compile(r"-[dfiIPRrvWx]*[rR][dfiIPRrvWx]*")
SECRET = re.compile(r"(?s)(?<==).*|(?<=://).*|(?<=\w\w:/).*|\$\(.*|`.*")  # of a shown word: what follows an `=` or a URL scheme, a substitution
PAIR = r"\{(?:[^{}]|\{(?:[^{}]|\{[^{}]*\})*\})*\}"  # braces that close inside one word, three deep
WORDS = r"(?:%s|[^{}])+|[{}]" % PAIR  # a brace, or text with the {pairs} of its word in it ("${d}/x")
INWORD, PIECE = re.compile(WORDS), re.compile(r"(?!%s\Z)" % PAIR + WORDS)  # PIECE: a word that is one {pair} is a block
```

r3: `SECRET` replaces `RUN_INSIDE` and `USERINFO`, which are both removed (a user-info cannot be told from a host once its `@` is cut off, so the whole of a URL past its scheme is hidden; `path_form` turns `://` into `:/`, hence the third alternative). `INWORD` and `PIECE` are new: the pieces of a PowerShell word for M6, with a word that is one pair kept as an operand (`INWORD`) or read as a block (`PIECE`).

`DESTRUCTIVE_SINCE` must be later than the UTC day of the merge: whoever merges on or after 2026-12-28 sets the next day here and in row B9; the tests take their days from `retro.DESTRUCTIVE_SINCE`.

`NAMES` gains `("destructive commands", "destructive")` as its LAST row. `TX_KEYS` becomes `STORE_KEYS + ("evidence", "destructive")`. `TX_LINE` and `TX_KEY` follow by themselves.

### 3.2 New functions in `forge/tools/retro.py`

They stand after `evidence_reads`. `fw` is always `dispatch.foreign_write()`. The code below is a sketch nobody has run: the behaviour in the words binds, the tests decide.

1. `flag(words, letters, *longs)` -> bool. Among the words before `--`: one that fullmatches `-[A-Za-z]*[<letters>][A-Za-z]*` (skipped when `letters` is empty), or whose part before `=` is in `longs`.

2. `pathspecs(sub, rest)` -> `rest` with every word that may be a directory replaced by `.`. This answers from the text what the hook asks the disk (I1).
   - A word starting `-` stays.
   - A word ending `/` becomes `.`.
   - A word with no extension (`posixpath.splitext(w)[1] == ""`) becomes `.`, except the first non-option word of a `checkout` that has no `--`: git reads that one as a commit first.
   - A `checkout` with no `--` is returned as its options, then `--`, then its other words: with a `--` the classifier never asks git whether a word is a commit (I1; a NUL in a word would crash that call).
   - Any other word that holds none of `*?[` becomes its last component (`posixpath.basename`, backslashes read as slashes): an absolute word would send `broad` to the real disk.

3. `git_destroys(fw, sub, rest)` -> bool: the git rows of the table in section 1. `reset`, `clean`, `checkout`, `restore` go through `LETTERS` with `pathspecs(sub, rest)` and `NOWHERE`; checkout and switch then ask `flag(rest, "f", ...)`. The other rows are one dict `sub -> lambda rest`, beside the function. A dry run is `flag(rest, "n", "--dry-run")`. Refspecs are `fw.positional(rest, ("-o", "--push-option", "--repo", "--receive-pack", "--exec"))`.

4. `destroys(fw, c)` -> `None` when the command destroys nothing; else the list of a path removal's operands, `[]` for a git command or a removal with no operand (always counted). In this order:
   - `git`: `t = fw.git_target(c.args, c.cwd, c.env)`; no subcommand (`t.i >= len(c.args)`) gives `None`; else `[]` or `None` by `git_destroys(fw, c.args[t.i], c.args[t.i + 1:])`.
   - `find` with `-delete`: the words before the first one starting with `-`, `!` or a backslash.
   - `c.ps` and `-whatif` among the lower-cased args: `None`.
   - `CMD_REMOVE` with an `s` among its switches (args that fullmatch `(//?[A-Za-z])+`): the other args.
   - `c.ps`, head in `PS_REMOVE`, and an arg `-<name>[:<value>]` whose lower-cased non-empty name is a prefix of `recurse` and whose value is not `$false`: every arg that does not start with `-` and does not follow (lower-cased) one of `-erroraction -ea -warningaction -wa -filter -include -exclude -stream -credential`, split at commas, empties dropped (`fw.ps_paths` would take an option's value for the operand).
   - `rm` with, before `--`, a word that fullmatches `RM_TREE`, or one of length 3 or more that is a prefix of `--recursive`: `fw.positional(c.args)`.

5. `script_of(c)` -> `(text, ps)` or `None`.
   - `SH`: after the first arg that fullmatches `-[A-Za-z]*c[A-Za-z]*`, the next arg not starting with `-`; ps False.
   - `EVAL`: all args joined by a space; ps as `c.ps`.
   - `PWSH`: the args after the first one that starts with `-` and is a prefix (2 characters or more, lower-cased) of `-command`, joined; ps True.
   - `cmd`: the args after `/c`, `//c` or `/k` (lower-cased), joined; ps False.
   - No such option, or nothing after it: `None`.

6. The walk, three generators that yield `(Cmd, lost)` for each command the text runs, in order. `lost` means the directory is no longer certain:

```python
def substituted(fw, words, cwd, ps, plain, lost, depth):
    """What a quoted $(...) inside a word runs: which quote it was the tokenizer does not say, so it is read as run (R4)."""
    for w in words:
        if "$(" in w and depth < DEPTH:
            body = w.split("$(", 1)[1]
            yield from programs(fw, body.rpartition(")")[0] or body, cwd, ps, plain, lost, depth + 1)

def programs(fw, text, cwd, ps, plain, lost=False, depth=0):
    segs = None
    for n, (c, _reds, base) in enumerate(fw.walk(text, cwd, ps, plain)):
        if c is None:  # only VAR= words (or only a redirect): X="$(git stash drop)" still runs
            segs = segs or [e[1] for e in fw.events(text, ps, plain) if e[0] == "seg"]
            yield from substituted(fw, segs[n], base, ps, plain, lost, depth)
            continue
        yield from expand(fw, c, plain, lost, depth)
        lost = lost or moved(fw, c)

def expand(fw, c, plain, lost, depth):
    env = c.env
    parse = lambda words: fw.parse(words, c.cwd, c.ps, env)
    c = command_of(fw, c)  # r3: past shell words; PowerShell's braces are M6's, read in programs
    if not c:
        return
    if c.head in WRAPPERS:
        for n in range(len(c.args)):
            t = parse(c.args[n:])
            if t and t.head not in SHELL_WORDS + WRAPPERS:  # a nested wrapper is covered by the later words
                got = [p for p in expand(fw, t, plain, lost, depth) if acts(fw, p[0])]
                if got:
                    yield from got
                    return
        return
    if c.head.startswith("-"):
        c = c._replace(head="find", args=[c.head] + c.args)
    script = script_of(c)
    if script:
        if depth < DEPTH:
            yield from programs(fw, script[0], c.cwd, script[1], plain, lost, depth + 1)
        return
    yield from substituted(fw, c.args, c.cwd, c.ps, plain, lost, depth)
    for k, a in enumerate(c.args if c.head == "find" and depth < DEPTH else ()):
        t = parse(c.args[k + 1:]) if a in FIND_RUNS else None
        if t:
            yield from expand(fw, t, plain, lost, depth + 1)
    yield c, lost
```

   r2: a wrapper's tail whose head starts with `-` is no command (`env -i TOKEN=x find b -delete` is read at `find`, never as the rest of a split find).

   r3 (M6), replacing r2's `statements` and `closed`, which are removed, and the PowerShell half of `command_of`. These texts were run (Revision r3):

```python
def blocks(fw, c, piece):
    """The commands of a PowerShell segment when every brace that `piece` finds ends one: what a block holds stands at command
    position ({ls} else {git stash drop}, %{ri $_ -r}, a case of switch)."""
    parts = [[]]
    for x in [x for w in [c.head] + c.args for x in piece.findall(w)]:
        if x in ("{", "}"):
            parts.append([])
        else:
            parts[-1].append(x)
    return [t for t in (fw.parse(words, c.cwd, c.ps, c.env) for words in parts) if t]


def command_of(fw, c):
    """The command at c's command position, past shell words. None when nothing is left."""
    while c and c.head in SHELL_WORDS:
        c = fw.parse(c.args, c.cwd, c.ps, c.env)
    return c
```

   and in `programs` the two lines `for s in statements(fw, c): yield from expand(fw, s, plain, lost, depth)` become:

```python
        whole = list(expand(fw, c, plain, lost, depth))
        if c.ps:  # a block's brace ends a command, an operand's stays in its word; a word that is one {pair} may be either
            split = [[p for part in blocks(fw, c, piece) for p in expand(fw, part, plain, lost, depth)] for piece in (INWORD, PIECE)]
            whole = max(*split, whole, key=lambda progs: sum(acts(fw, p[0]) for p in progs))
        yield from whole
```

   `max` returns its first argument on a tie: a split reading, first the one that keeps a one-pair word as an operand. The work stays bounded: each PowerShell segment is expanded three times, an interpreter string inside it at most `DEPTH` deep. A builtin linter may refuse a lambda: then a nested `def`. Position invariants: the wrapper branch stands before `script_of`, so `timeout 5 bash -c ...` is read once; `script_of` stands before `substituted`, so a `$(...)` in a script string is read once, by the script; a wrapper's tails never recurse into a wrapper, so the work stays bounded by the words of the line.

7. `moved(fw, c)` -> bool: some word of `[c.head] + c.args`, lower-cased, or a piece of it between braces, is in `fw.SHELL_CD + fw.BACK`, and it is NOT the plain case (`c.head in fw.CD` and every `fw.positional(c.args)` word is `literal`, at least one). So `cd -`, bare `cd`, `cd $R`, `popd`, `{ cd x`, `%{cd x; ...}` and a `cd` whose substitution the tokenizer split into several words make the directory uncertain for the rest of the text. `literal(fw, p)`: `fw.usable(p)` and none of `` *?[]{}` `` in it. r3 (run):

```python
def moved(fw, c):
    """True when c leaves the directory uncertain: a cd, pushd or popd that is not a plain `cd <literal>`."""
    if not any(p in fw.SHELL_CD + fw.BACK for w in [c.head] + c.args for p in re.split("[{}]", w.lower())):
        return False
    to = fw.positional(c.args)
    return not (c.head in fw.CD and to and all(literal(fw, p) for p in to))
```

8. `checkouts(fw, c)` -> set, for a git `c` with `tree = git_target(...).tree`: `clone`: `set(fw.git_writes(c.args, c.cwd, c.env))`; `init`, and `worktree` followed by `add`: the paths of `fw.more_named(sub, rest)` that are `usable`, through `fw.norm(p, tree)`; an `init` that names no path: `fw.norm(tree)`; else empty. (`git_writes` also returns the tree the command ran in: one `git init r` in a scratch folder would end the exemption for the whole folder.) `acts(fw, c)`: `destroys(fw, c) is not None or bool(checkouts(fw, c))`.

9. `scratch(fw, ops, cwd, lost, made)` -> bool, the exemption of E3. False for no operands. True only when EVERY operand:
   - is `literal`;
   - is absolute (`fw.path_form(op)` starts with `/` or a drive `x:/`), or the directory is known (`cwd` not empty) and `lost` is False;
   - with `p = fw.norm(op, cwd)`: `p` lies strictly under `/tmp` (`fw.under(p, r) and p != r`), or holds `/appdata/local/temp/`, or `scratchpad` is a component of `p` other than the last; the roots are text, never this host's `TMPDIR` (I1); another temp root is counted (R4); and the last component of `p` is not `scratchpad` (the shared folder itself is nobody's own);
   - for no `t` in `made`: `fw.under(t, p) or fw.under(p, t)`.

10. `shown(fw, c)` -> `"<directory>: <command>"`, by I3 (r3; these texts were run, Revision r3):

```python
def shown_words(c):
    """c's words as a committed line may show them (I3). They end where another command's words may begin: at a substitution,
    at what a find runs, at a comment, at a PowerShell brace that is no part of a word."""
    out = [c.head]
    for w in c.args:
        if w in FIND_RUNS or w.startswith("#") or c.ps and {"{", "}"} & set(PIECE.findall(w)):
            return out + ["<cut>"]
        out.append(SECRET.sub("<cut>", w, 1))
        if "$(" in w or "`" in w:
            break
    return out


def shown(fw, c, lost):
    """`<directory>: <command>` of a finding, the destroying command alone; `?` for a directory that is not certain. Hidden
    BEFORE the cut: a cut first could drop the mark that hides."""
    where, named = c.cwd and fw.path_form(c.cwd), []
    if c.head == "git":
        t = fw.git_target(c.args, c.cwd, c.env)
        where, named = t.tree, c.args[:t.i]
    if lost or any("`" in w for w in named):
        where = "?"
    command = " ".join(" ".join(shown_words(c)).split())
    return "%s: %s" % (fw.HIO.clip(SECRET.sub("<cut>", where or "?", 1), 200), fw.HIO.clip(command, 100))
```

    The head is a name of the table, never hidden. The order (hide, then cut) is I3: a cut first could drop the mark that hides. `clip` also turns a lone surrogate into ASCII, which would otherwise stop the write of the file.

11. `found(fw, progs, made)` -> `(lines, new)`. For each `(c, lost)` in order: `ops = destroys(fw, c)`; when it is not None and not `scratch(fw, ops, c.cwd, lost, made | new)`, append `shown(fw, c, lost)`; THEN `new |= checkouts(fw, c)`. The order is E3: `rm -rf /tmp/x; git clone u /tmp/x` clears the place for its own clone and is no finding.

12. `refused(b, line)` -> bool for a `tool_result` block: `b.get("is_error") is True` and `result_text(b.get("content"))` starts with `PreToolUse:`; or `line.get("permissionDecision")` is a dict with `decision == "reject"` and `source == "hook"`.

13. `shell_calls(paths, end)` -> list of `(stamp, "main"|"sub", cwd, ps, command)` sorted by stamp (stable). Over all paths together: a `tool_use` whose name is in `fw.SHELLS`, whose `input` is a dict with a string `command`, and whose stamp is `<= end`, is kept by its `id`, the first seen wins (a missing id gets a key of its own); `paths[0]` is `main`, the rest `sub`; `cwd` is the line's top-level key when it is a string, else `""`. A call whose id has a `refused` result in any path is dropped. No result: kept (R4).

14. `destructive_runs(paths, win)` -> list of `"destructive: <main|sub>: <directory>: <command>"`. Starts with `made = set()`. Per call of `shell_calls(paths, win[1])`: `found(...)` once per `plain` in `fw.readings(command)`, each from the same `made`; the longest list is the call's findings; `made` gains the `new` of every reading. Findings are kept only when `stamp >= win[0]`; `made` grows for earlier calls too.

### 3.3 Changes to existing code of `forge/tools/retro.py`

- `transcript_rows(path)`: its body moves to `transcript_lines(path)`, which yields `(stamp, blocks, message, line)` (a block whose `id` or `tool_use_id` is a list or an object is dropped: E17, no crash of `write`), `line` being the whole parsed object; `transcript_rows` yields the first three of each. Its 3-tuple is kept because `forge/tools/trail.py` unpacks it. `shell_calls` reads `transcript_lines`.
- `counts_block`: right after the evidence lines, `c["ds_counted"] = int(bool(tx) and win[0][:10] >= DESTRUCTIVE_SINCE)`, `runs = destructive_runs(tx, win) if c["ds_counted"] else []`, `c["destructive"] = len(runs)`; `runs` is passed to `render`. Invariant: for an older window the reader does not run at all (I4).
- `render(..., no_tx=None, runs=())`: the skip condition `not (key == "evidence" and c["ev_counted"])` becomes `not c[COUNTED.get(key, "")]`; `details` ends with `+ [DETAIL + r for r in runs]`, last, so they are cut first (E9). `sum` passes no `runs`: it prints the total only.
- `stored_tx`: the branch `if key == "evidence"` becomes `if key in COUNTED`, setting `got[COUNTED[key]] = 1` and `got[key]`. Nothing is added to `got` when the line is absent.
- `tx_from_file`: returns a third value, `bool(got["ds_counted"])`; the early return is `False, False, False`. `session_counts` unpacks three and sets `taken["destructive"]`.
- `sum_tail`: after the evidence line, `if used and used > total_c["ds_counted"]`: `destructive commands: not counted for %d of %d sessions`. The `from the retro file: ...` line keeps its text byte for byte; when `filed["destructive"]` is above 0 it gains at its END `; destructive commands %d`.
- `HOST_LOCAL`, the first row's labels: add `"destructive commands"` and `DETAIL + "destructive"`. `judged_here` compares `line.split(":", 1)[0]`, so the second one matches the detail lines.
- `recut(block, room, extra=0)`: `extra` is the number of details dropped from both sides (E14). `whole = total + extra`; `keep = total if whole <= room else min(total, max(room - 1, 0))`; the marker is appended when `whole > room`, as `CUT_FMT % (whole - max(room - 1, 0), whole)`. With `extra` 0 this is today's result.
- `judged_here`: `extra` = the number on the file's `destructive commands` line (read by `TX_LINE`) before the drops, minus the same after them (no line is 0); passed to `recut`. A drop of the git line alone leaves the line in place, so `extra` is 0.
- The module docstring: one paragraph naming the counter, its road, the window, `DESTRUCTIVE_SINCE`, R4's direction, and `residuals: forge/specs/20261226-retro-destructive.md, section 1`. The sentence "Every counter reads journal lines ... except" names the third exception.

### 3.4 Exact texts

`forge/calibration.md`, row B9, last cell: after `reasons read; ` insert:

> its `destructive commands` total (counted for windows from 2026-12-28) is read with the line `destructive commands: not counted for <k> of <n> sessions`, an uncounted session never as zero; for a non-zero total the reading opens each file's reason: work that was lost, or a reason that does not say where the discarded thing still exists or why it was throwaway, is an entry of its class, and a total with no reason is a finding; false findings of one form are one class, its fix a node on forge/tools/retro.py; a silent miss is looked for: in one counted session whose block has no cut marker and whose transcript the reading host holds, the shell commands are searched for `reset --hard`, `clean -f`, `stash drop`, `push --force`, `rm -r` and `Remove-Item`; a command that ran inside the window, destroys by the table of forge/specs/20261226-retro-destructive.md section 1, is not in a temp or scratchpad folder and stands in no detail line is a finding (no such session: `miss not checked: <why>`); 

`.claude/skills/session-retro/SKILL.md`, section 2, a new line after the first bullet:

> - The reason of `destructive commands` says, per detail line or per group of like lines, what was discarded and where it still exists (a commit, a branch, a copy) or why it was throwaway; work that was lost is an item of its own; a line that destroyed nothing is named `false finding: <form>`; lines past the `[cut` marker are named by their number and what the session knows of them.

`forge/mechanisms.json`, row `forge/tools/retro.py`, three cells (the others unchanged):
- `protects`, append: `; the destructive commands a session ran where no hook stands (a linked worktree, a clone, a plain folder) are counted from its transcripts, so work git cannot show as lost is asked about (L-677NCK)`.
- `cost`: `684` becomes the number the builder measures (nonblank lines of the file); append: `; one reason line per session with a non-zero destructive count, and the time of reading each shell command of the transcripts`.
- `detector`, append: `; the destructive-commands total, its reasons and one session's search for a missed command are read by calibration check B9`.

The six answers for this change: protects, cost, detector as above. Origin: `none -- prediction` for the counter, the idea from the claims audit of an outside kit (L-677NCK); the row's own origin cell stays. Pays: the Lead at session end. Skip: `retro.py write` before `session_end`, discipline, `retro.py missing` read at B9; inside `write` the counter cannot be skipped.

`forge/tests/test_start_tools.py::test_retro_new_file_stores_evidence_zero_included`: `"not counted" not in out` becomes `"evidence page read: not counted" not in out` (F2). Nothing else there changes.

### 3.5 Tests: `forge/tests/test_retro_destructive.py`, strongest first

First line `# card: L-677NCK`. The builder writes T1, T2, T4, T5 top-down (T3's cases are rows of T1) until the test lines reach the code lines; a row that does not fit is reported, not squeezed in. One helper writes a transcript under `<tmp>/cfg/projects/p/` (`s1.jsonl`, `s1/subagents/agent-a.jsonl`) with `cwd`, as `test_start_tools.py::retro_store_fixture` does without it. Window day: the day after `retro.DESTRUCTIVE_SINCE` (the tests compute their days from the constant, never a literal).

**test: T1, the table (E2, E4, E11, E13, E15; R10).** Parametrised rows `(command, count, relation)`; `# expected from: spec 20261226-retro-destructive section 1, edges E2 E4 E11 E13`. Every row: a one-call transcript with cwd `/work/repo` (not a temp root), `len(destructive_runs([path], win)) == count`. A row whose relation is not `no` is then run by real bash, and `count <relation> n` is asserted, `n` being the logged calls for which `retro.destroys(fw, fw.parse(argv, "/work/repo", False)) is not None`.
- bash harness: `bash -c <command>` (never a login shell: it resets PATH), stdin `/dev/null`, `PATH=<tmp>/bin:$PATH`, cwd `<tmp>/run` holding a folder `sub` and a file `list`. `bin/git` and `bin/rm` are sh scripts that append `$0`'s basename and each argument to `$LOG`, with one control character between arguments and another between calls, and exit 0. With no bash on the host, or on Windows, that half is skipped after the count is asserted.
- safety: a bash row holds no absolute removal operand and no `sudo` (it may reset PATH and reach the real `rm`).

In the table `\|` is a plain pipe (Markdown's escape); every other backslash is part of the command. `PS:` marks a call of the PowerShell tool.

| command | count | relation |
|---|---|---|
| `rm -rf build && git clean -fd; git stash drop` | 3 | = |
| `echo "git reset --hard"; echo git reset --hard; grep -rn 'rm -rf' list` | 0 | = |
| `cat <<'EOF'`, newline, `rm -rf x`, newline, `EOF`, newline, `rm -r b` | 1 | = |
| `ls # rm -rf x` | 0 | = |
| `if true; then git stash drop; fi; for i in 1; do rm -R b; done; ! rm -fr c; { git reset --hard; }` | 4 | = |
| `timeout 60 git push --force origin x; echo x \| xargs rm -r; A=1 env B=2 nice git clean -fdx` | 3 | = |
| `find . -maxdepth 0 \( -name . \) -exec rm -r {} \;` | 1 | = |
| `bash -c "git clean -fd"; bash -ec "bash -c 'cd sub; rm -r b'"; eval "git reset --hard"` | 3 | = |
| `x=$(git branch -D old); y="$(git stash clear)"; (cd sub && git -C ../b checkout -- .)` | 3 | = |
| `false && rm -r a; rm -rf b` | 2 | > |
| `cd /nonexistent && git reset --hard` | 1 | > |
| `` echo `rm -r x` `` | 0 | < |
| `git push -uf o x; git push o +main; git push --force-with-lease=main o; git push o --delete w; git push o :w` | 5 | = |
| `git push o main; git push -nf o x; git branch -d a; git worktree remove w; git stash push; git clean -n; git reset --soft HEAD~1` | 0 | = |
| `git branch -d -f a; git branch --delete --force b; git worktree remove -f w; git rm -rf d; git gc --prune=now` | 5 | = |
| `git checkout HEAD .; git restore -- forge/specs; git checkout -f main; git switch --discard-changes m` | 4 | = |
| `git checkout main; git checkout -b n; git restore -- a.py; git restore --staged .; git rm --cached -rf d` | 0 | = |
| `rm a.txt; rm -f b.txt; rm -- -r; rm --recursive "b$NONE"` | 1 | = |
| `sudo -u git rm -rf b; find b -delete; cmd /c "rd /s /q b"; powershell -Command "Remove-Item -Rec b"` | 4 | no |
| PS: `if (Test-Path b) {Remove-Item b -Force -Recurse}; gci b \| % {ri $_ -r}; ri $f.Where{ $_.x } -r` (r3: the third command, G2) | 3 | no |
| PS: `1..3 \| %{git branch -D x$_}; if ($x) { ls } else { git reset --hard }; try{git stash drop}catch{git clean -fd}` (r2) | 4 | no |
| PS: `$l \| % -Process { ri $_ -r } -End { git stash drop }; if ($x) {} else { ri a -r }; switch ($x) { 1 { ri b -r } }` (r3, a new row) | 4 | no |
| PS: `Remove-Item b; Remove-Item b -Recurse -WhatIf; Write-Output "rm -r b"; Write-Output "{rm -r b}"` (r3: the last command) | 0 | no |
| PS: `if (Test-Path /tmp/t9/x) { ri /tmp/t9/x -r }` (r3, a new row beside the scratch rows: the tie goes to the split reading) | 0 | no |

r3, two more T1 rows (a brace pair glued into a word is the word's; the tie must not hide an operand; a glued `cd` makes the directory uncertain; and, H1: nested pairs, a word that is one pair read both ways, a statement after a block), as they stand in the test file:

```python
    ("PS:if ($k) {ls} else {ri \"HKCU:/a/{1-2}\" -r}; gci | %{ri \"${d}/$_\" -r}; ri -r /tmp/t9/x \"{b}/c\"; "
     "cd /tmp/t9; %{cd /work/repo; ri b -r}", 4, "no"),
    ("PS:gci | %{ri \"a{b{c{d}}}\" -r}; if ($x) { ls } else { ri \"{90-1}\" -r }; ri -r /tmp/t9/x \"{b}\"; if ($y) {ls} git reset --hard", 4, "no"),
```

The `no` rows stand on the spec alone, a named residual: PowerShell and cmd are absent on this host (on the CI runner: estimate, not verified), `sudo` and `find -delete` would act for real.

**test: T2, story of `write` (E1, E5, E10, E12, E13, E16, E17).** `# expected from: edges E1 E5 E10 E12 E13 E16 E17 and R9`. One session, `retro.py write s1` in a subprocess:
- main: `git restore -- .` with the measured refusal text and `is_error: true`; the same command with a reworded text but the `permissionDecision` key; `git reset --hard` with no result; the same id repeated in the sub file; `git clean -fd` stamped after the window; a PowerShell `Remove-Item -Recurse b`; `T=tok1 git -c http.extraheader=tok2 push -f https://u:tok3@h/r`; a call with `input` a string; `rm -r b` on a line with no `cwd`;
- sub: `rm -rf build`.
- main also: `git restore -- <tmp>/v1.2`, the directory `<tmp>/v1.2` existing at `write` and removed before `check` (F1 of the plan review: the count never asks the disk); it is not counted (a name with an extension is a file by the text), the total stays 5 and `check` exits 0.
Asserts `destructive commands: 5`; the exact detail lines of the reset, the sub removal (`  destructive: sub: /work/repo: rm -rf build`) and the one with `?`; no `tok` in the file; the label among the owed reasons; `check` on the same host exits 0.

r3, four changes to T2 as it stands on 82e9cc1e (where the total is 8):
- after the `use("ps", ...)` call stands one more PowerShell call (the whole reading wins, and its `else` block must not reach the line):

```python
            use("pw", "if ($x) { ri $f.Where{ $_.y } -r } else { curl -u u:tok9 h }", 3, tool="PowerShell"),
```

- the `env` call becomes the two calls below, and the total becomes 13 (the last command of the second call is H2's row: the directory is hidden too):

```python
            use("env", "env -i T=tok4 find b -delete -exec env T=tok6 x {} +; rm -rf \"$(./where -H \"A: tok5\" u)\"; "
                "cd \"$(./where \"a tok7\")\"; git push -f o x --exec 'T=tok8 y' `./url tok8`", 9),
            use("c", "rm -r c # tok10; git -C \"`a/../tok11 b`\" clean -fd; git -C https://u:tok12@h clean -fd", 9)]
```

- the asserted detail lines become:

```python
    for line in ("main: /work/repo: git reset --hard", "sub: /work/repo: rm -rf build", "main: ?: rm -r b", "main: /work/repo: ri <cut>",
                 "main: /work/repo: git -c http.extraheader=<cut> push -f https:/<cut>",
                 "main: /work/repo: find b -delete <cut>", "main: /work/repo: rm -rf <cut>", "main: /work/repo: rm -r c <cut>",
                 "main: ?: git -C <cut>",
                 "main: ?: git push -f o x --exec T=<cut> <cut>"):
```

- G3: after `use([1], "rm -r q"),` stands `result({}, "x"),` (a result whose `tool_use_id` is an object).

**T1, the scratch rows (E3, R7; relation `no`: absolute operands, never run).** A row's command may be a list of calls in order, one transcript line each; the count is over the list:
- `rm -rf /tmp/t9/x`; `cd /tmp/t9 && rm -rf y`; `rm -rf /x/scratchpad/t-1` -> 0
- `rm -rf /tmp/t9/c; git clone u /tmp/t9/c` -> 0, and then `rm -rf /tmp/t9/c`, `rm -rf /tmp/t9`, `rm -rf /tmp/t9/c/b` -> 3
- `git worktree add /tmp/t9/w -b n` then `rm -rf /tmp/t9/w` -> 1
- `cd /tmp/t9 && git init r` then `rm -rf /tmp/t9/z` -> 0
- `cd /tmp/t9 && cd "$R" && rm -rf y`; `rm -rf /tmp/t9/*`; `rm -rf /tmp`; `rm -rf /tmp/t9/x build`; `rm -rf /x/scratchpad`; `cd /tmp/t9 && git reset --hard` -> 6

**T1, one more `<` row (the residual of broken quoting).** `git commit -m "$(cat <<'EOF'`, newline, `say "it's" done`, newline, `EOF`, newline, `)" && git push --force o x` -> 0, relation `<` (bash ran the push).

T3 is not a test of its own: its cases are the rows above (TESTING.md rules 2 and 3).

**test: T4, another host and the cut (E6, E8, E9, E14).** `# expected from: edges E6 E8 E9 E14`. 40 removals and 3 tasks rejected twice; `write` with the transcript: total 40, the three task lines kept, the block's last line is the marker with `of 43`, output at most 40 lines. With an empty `CLAUDE_CONFIG_DIR`: `check` exits 0 and prints `not judged here`; the marker edited to `of 99`: exit 1; `sum` prints `destructive commands: 40` and `; destructive commands 1`; a file WRITTEN there has no `destructive` in its block.

**test: T5, older window (E7).** `# expected from: edge E7`. The same transcript on the day before `retro.DESTRUCTIVE_SINCE`: no `destructive` in the block, `check` exits 0, `sum` prints `destructive commands: not counted for 1 of 1 sessions` and no `destructive commands: 0`. The same call on `retro.DESTRUCTIVE_SINCE` itself with nothing destructive: `destructive commands: 0`.

## 4. Mechanism and axis lines for the commit

`axis 1: covered` -- one shell reader, one transcript road, one line reader. The six answers: 3.4.

## 5. Readers

Files, by the brief's list (its command and hits):
- `forge/tools/retro.py`: `measure/tools/calibration.py` unchanged (`session_counts_tx`, `stored_counts`, `tx_count_lines`, `counts_lines`, `retro_path`, `read`, `handle_roles` keep name and result). `forge/tests/test_start_tools.py`: one assertion (F2). `test_token_tools.py`, `test_calibration.py`, `test_journal_dispatch.py`: unchanged. `dispatch.py`, `journal.py`: name it in text, unchanged. `measure/runs/20261223-trail-check/probe.py`: a finished run's record, unchanged, not opened. `COORDINATOR.md`, `session-handoff/SKILL.md`: "a reason per non-zero counter" already covers it, unchanged. **Not named by the brief: `forge/tools/trail.py`** imports `HANDLE`, `result_text`, `transcript_rows` and unpacks three values; unchanged because the 3-tuple is kept.
- `forge/mechanisms.json`: `size_ratchet.py` unchanged (the path has its row, the keys stay).
- `forge/calibration.md`: `COORDINATOR.md`, `session-handoff/SKILL.md` point at B9, unchanged.
- `session-retro/SKILL.md`: archive only.

Changed names (Grep, `*.py` under `forge/tools`, `forge/hooks`, `forge/tests`, `measure/tools`, plus `.claude/`, `forge/*.md`, `CLAUDE.md`, `factory/`):
- `NAMES`, `TX_KEYS`, `HOST_LOCAL`, `tx_from_file`, `sum_tail`, `render`, `recut`, `judged_here`, `session_counts`: retro.py only (other hits are other modules' own `NAMES`).
- `stored_tx`: `test_start_tools.py::test_retro_stored_tx_rows` compares whole dicts; holds, no key is added without a line.
- `counts_block`: `test_calibration.py` takes `[0]`; the return shape is unchanged.
- `transcript_rows`: `trail.py`, above. `bash_results`: retro.py only, unchanged.

Blind spots:
- transitive: `trail.py` through `transcript_rows`; `calibration.py` through `retro`.
- built name: `HOST_LOCAL` and `TX_LINE` build labels from `NAMES`; both covered.
- pinned value: `test_token_tools.py` pins the block's lines and a cut count on 2026-11-20 windows, `test_start_tools.py` on 2026-12-01 to 2026-12-17, and the real file `339087cb-...` is an old session: all before `DESTRUCTIVE_SINCE`, no new line. `"not counted" not in out`: 1 hit, F2.
- short stem: `destructive`: 43 hits in 25 files, none in `forge/tools/`, `forge/hooks/` or `measure/tools/`.
- prose out of scope: `forge/specs/`, `forge/archive/` name the functions as records.
- stale base: not checked, no shell; for the Lead: `git merge-base --is-ancestor origin/main HEAD`.

## 6. Forks

Ruled by the Lead on 26.12.2026, each decided by the Lead, until the owner's word: F1 (a), F2 (a), F3 (a). The card stands as drafted. Listed with their undo in `forge/specs/20261226-retro-destructive-decisions.md`.

- **F1. The hook's classifier asks the disk (R5).** `LETTERS["checkout"]` runs `git rev-parse` in the tree and `broad` calls `os.path.isdir`. Called with the real tree, a worktree removed after `write` changes the count and turns `check` red (I1); `git checkout HEAD .` is letter (b) there and would be missed.
  - (a, recommended, drafted) the same `LETTERS`, asked with a tree that cannot exist and with every word that may be a directory already replaced by `.`. Cost: `restore -- Makefile` is a false finding; one short `git rev-parse` per `git checkout <word>`.
  - (b) R5 to the letter, with the real tree: the block depends on the disk.
  - (c) a second classifier in retro.py: two roads (axis 1).
- **F2. The owns against R8.** R8's `not counted for k of n` line turns an existing assertion red: `test_start_tools.py`, `"not counted" not in out`, whose window is before `DESTRUCTIVE_SINCE`.
  - (a, recommended, drafted) the owns gain that file for the one assertion.
  - (b) print the line only when some session was counted, as `session transcript counts` does: the owns stay, but a sum in which no session was counted says nothing.
- **F3. Removing a published branch.** R5's list has forced pushes only; its statement says "published history". `push --delete` and `push o :ref` remove a published ref, and are also the routine cleanup after a merge.
  - (a, recommended, drafted) counted, as `branch -D` is, merged or not: one reason line covers the group.
  - (b) not counted: less noise, and a lost unmerged remote branch is silent. Removing it is one line and two test counts.

## 7. Small choices closed

- `destructive` details stand after the task lines.
- The detail shows the destroying command itself, not its wrapper or `VAR=` prefix (a prefix may hold a secret; R9's "words joined" otherwise kept).
- Only a call dated up to the window end makes a checkout, and only for later removals.
- A glob is not a literal path: a clone may lie under it.
- A user's own denial is counted (R6: measured signals only; no sample here).
- Rows added to R5 by its statement: `checkout/switch -f`, `rm -f`, `reflog expire`, `prune`, `gc --prune`, `find -delete`, `del /s`.
- M4 (a quoted `$(...)` is read) follows R4; it adds no `<` row.
- The factory answers (`project differs:`, `free agent:`) are not owed: no node touches `factory/`.

## 8. Otherwise

| choice | a case it does not name |
|---|---|
| the destroy table | not counted; errs green, added as a row when B9 meets one |
| `SHELL_WORDS`, `WRAPPERS`, interpreters | the word is a program of its own; what it runs is not read, errs green |
| a text the model cannot decide | counted (R4) |
| a PowerShell brace | read both ways; the reading in which more commands act stands (M6) |
| a word of the detail line | shown up to its first `=` or URL scheme; the line ends where another command's words may begin; a secret that is a bare word of the destroying command is shown (I3's residual) |
| a result that is no hook refusal, or missing | counted |
| the tool name | only `foreign_write.SHELLS`; what another tool runs is not read, errs green |
| a file line with no integer | the counter stays absent for that session |

## 9. Reading trail

Read whole: the brief, the recon, `.claude/agents/designer.md`, `forge/tools/retro.py`, `forge/hooks/foreign_write.py`, `forge/TESTING.md`, `forge/siblings.md`, `session-retro/SKILL.md`, `forge/budgets.json`. In part: `forge/tests/test_start_tools.py` 1-660, `test_token_tools.py` 400-679, `forge/tools/dispatch.py` 84-138 and 595-769, `forge/COORDINATOR.md` 108-171, `forge/calibration.md` 56-97, the retro row of `mechanisms.json`, `_io.py::path_form` and `clip`, `secret_scan.py::git`.

Unknowns, settled by reading:
- `tracks`: `os.path.isdir` is called in `step`, `move` and `pop` only, and feeds only the shell track; the base it yields comes from `new_cwd`, which is `path_form` alone. So `walk`, which drops the track, gives a pure base, and rows may name absent paths. The base does not follow `popd`, `cd -` or `cd $X`: hence `moved`.
- `git_writes`: for `clone` it returns the destination (named, or derived from the URL) and a named git dir or work tree; for `worktree add` and `init` the named path plus the tree the command ran in. All lower-cased and absolute from the base. It serves R7 for `clone` with no change to the hook; `init` and `worktree add` take `more_named` (the tree the command ran in is no target).
- the text of a denial that is not a hook's: no sample, an estimate; nothing rests on it.

Load-bearing facts found beyond the brief:
- `trail.py` unpacks `transcript_rows` as three (Grep `transcript_rows` over `*.py`: trail.py and retro.py only).
- `checkout_letter` runs git through `commit_word`, and `broad` reads the disk (F1); `ss.git` raises `Cannot` on any non-zero exit, so with `NOWHERE` `commit_word` is False.
- `foreign_write` holds `SHELLS` (from `budget.py`), and `HIO.clip(value, cut)` escapes unprintable characters.
- `recut` reads the total from the recount's marker, so a cut file with dropped details would be red without `extra` (E14).

From the Lead's message to t-11117NCK: the bash runs and the `walk` outputs behind T1 and M2. Not run by the designer (no shell): every count of T1 is derived from the code read and those outputs.

Память: not searched: cloud host (the Lead's fact).
