verdict: blocker

# t-11118NCK plan review: revision r3 (25f86604) of 20261226-retro-destructive.md

failure_class: spec. Neither rule is right yet. I3 looks inside one word, but a secret can stand in the words after it, which belong to another command. M6 reads every brace as a possible block, but a brace pair glued inside a word is an operand, so ordinary PowerShell removals that 82e9cc1e counts drop to 0. Both corrected rules and their texts are below. They were run together: DoD `162 passed, 293 deselected`.

## Per changed section

- 1 M6: blocker -- P1, P2
- 1 I3: blocker -- P3, P4, P5
- residuals: fit_with_fixes -- P6
- E10: fit_with_fixes -- it restates I3; P7
- 3.1: blocker -- `SECRET`, `USERINFO`: P4, P5
- 3.2 item 6: blocker -- `blocks`: P1, P2
- 3.2 item 10: blocker -- `hidden`, `shown`: P3, P4, P5
- 3.5: fit_with_fixes -- the r3 rows are right, but none holds the forms of P1-P5; P8

## Findings

**P1 (blocks). A count falls below 82e9cc1e.** `blocks` splits at a brace that is part of an operand, and the whole reading cannot start inside a glued block. One removal, no second command, so no residual names it. Counts on 82e9cc1e -> r3:
- `if (Test-Path $k) {Remove-Item "HKCU:\CLSID\{12-34}" -Recurse}`: 1 -> 0
- `gci | %{ri "${d}/$_" -r}`: 1 -> 0
- `if ($x) { ls } else { ri "${d}/x" -r }`: 1 -> 0. The residual's own example says 1.
- `if ($x) { ri ${a} -r } else { ri ${b} -r }`: 2 -> 1

In 20,000 generated block forms, 1,043 count lower on r3 than on 82e9cc1e. With the corrected text: 0 lower than 82e9cc1e, 0 lower than r3.

**P2 (blocks). The tie rule picks a reading that hides an operand.** `ri -r /tmp/t9/x "{b}/c"` (1 -> 0): the split reading loses `{b}/c`, sees only the temp path and grants the scratch exemption. `ri -r "/tmp/t9/{a}/../../../work"` does the same.

**P3 (blocks). Words of another command are shown.** They are not "a bare word of the destroying command itself", so the residual does not cover them. Each of these prints SEKRET on r3:
- `rm -rf "$(curl -H "Authorization: SEKRET" u)"`: the inner quotes end the word, the secret is in the next one. An ordinary bash form.
- ``git push -f `./url --token SEKRET` x``: the tokenizer splits unquoted backticks at spaces.
- `find l -exec curl -H 'Authorization: Bearer SEKRET' -T {} u ';' -delete`: D21 says the rule covers the r2 critic's cut after `-exec`. It does not for a bare word.
- PS `if ($x) { ri ${a}/b -Recurse } else { curl -u SEKRET u }`: the whole reading carries the `else` block into the line.
- `rm -rf b # pw SEKRET; rm -rf c`: the reading with the comment read wins.

**P4 (blocks). User-info is found only when its `@` is in the same word with no space before it.** These print SEKRET:
- `git push -f https://u:SEKRET$(cat t)@h/r x`, quoted or not
- PS `git push -f "https://u:SEKRET{x@h/r" x`: the split drops the `@`
- `git -C https://u:SEKRET@h/r reset --hard`: `path_form` turns `://` into `:/`, so the pattern misses the directory

**P5 (blocks). The directory holds the tail of a substitution.** `cd "$(./where "a SEKRET")"; rm -rf b` prints `/work/repo/SEKRET): rm -rf b`. ``cd `./where SEKRET`; rm -rf b`` and ``git -C "`x/../SEKRET y`" reset --hard`` do the same (`..` eats the first backtick). `moved` checks only the last word of the `cd`, so it also calls that directory certain, which can grant a wrong scratch exemption.

**P6 (fix, not blocking). Residual lists.** Unnamed on r3:
- red: `if ($x) { ri b } else { gci c -r }` is 1, because the whole reading takes a later command's option; `ri -r $f.Where{ $_ } -WhatIf` is 1.
- green: `cd /tmp/t9; %{cd /work/repo; ri b -r}` is 0, because `moved` does not see a glued `cd`. Older than r3. Fixed below, not listed.

## The right rules (replacement texts)

**M6**, from "Split:" to "a case of `switch`).":
> Split: a brace ends a command, opening or closing, so what a block holds stands at command position (`if ($x) { ls } else { git reset --hard }`, `%{ri $_ -r}`, `try{git stash drop}catch{git clean -fd}`, a block after an option, a case of `switch`); except a pair that opens and closes inside one word beside other text: it is that word's (`"${d}/x"`, `"HKCU:\a\{1-2}"`, `x{0}`).

In the next sentence "whose operands carry no brace" becomes "whose operands carry no brace of a block".

**I3**, from "Of each of its words" to the end:
> The line ends where the words of another command may begin: at the first substitution (`$(` or a backtick), at what a `find` runs, at a word that starts with `#`, at a PowerShell brace that is no part of a word. Of each word before that, and of the directory, it shows nothing after the first `=` and nothing after the scheme of a URL (a user-info cannot be told from a host once its `@` is cut off). A directory that is not certain (`lost`, or a backtick in git's own options) is `?`. Named residual, shown: a secret that is a bare word of the destroying command itself (a path's component, the separate value of an option, `${T:-secret}`), and text the tokenizer joins to it through broken quoting (`rm -rf $'a\'b'; curl -u u:x 'y'`).

**E10**, decision cell (P7):
> per shown word and for the directory: what follows the first `=` or a URL's scheme becomes `<cut>`, BEFORE the cut to 100; the line ends at a substitution, at what a find runs, at a comment and at a PowerShell block's brace; an uncertain directory is `?`; a wrapper, an interpreter and `VAR=` prefixes are not printed

**Residuals, green, the M6 bullet**, its last clause (from "a segment with two commands") becomes:
> a segment with two commands of which one has an operand that holds a script block (`try { ri a -r } catch { ri $f.Where{ $_ } -r }` is 1: one reading stands for the whole segment); a statement on the same line after a block glued to its word (`else{ls} git reset --hard`); a quoted lone brace that starts an operand beside a temp path (`ri -r /tmp/t9/x "}b"`).

The last form is 1 on 82e9cc1e and 0 here (and on r3): named, as the edge asks.

**Residuals, red**, append:
> ; in PowerShell a removal whose option stands in a later block (`if ($x) { ri b } else { gci c -r }`) or whose `-WhatIf` stands after a script block (`ri -r $f.Where{ $_ } -WhatIf`)

**Section 8**, the row "a word of the detail line":
> shown up to its first `=` or URL scheme; the line ends where another command's words may begin; a secret that is a bare word of the destroying command is shown (I3's residual)

**3.1**: `USERINFO` is removed (r2's F6 line stays as history); `SECRET` is replaced, `PIECE` is new:
```python
SECRET = re.compile(r"(?s)(?<==).*|(?<=://).*|(?<=\w\w:/).*|\$\(.*|`.*")  # of a shown word: what follows an `=` or a URL scheme, a substitution
PIECE = re.compile(r"(?!\{[^{}]*\}\Z)(?:\{[^{}]*\}|[^{}])+|[{}]")  # a brace, or text with the {pairs} glued into it ("${d}/x")
```

**3.2 item 6**: `command_of` and the lines of `programs` stay as r3 has them; `blocks` becomes:
```python
def blocks(fw, c):
    """The commands of a PowerShell segment when every brace ends one, save a pair glued into a word ("${d}/x"): what a
    block holds stands at command position ({ls} else {git stash drop}, %{ri $_ -r}, a case of switch)."""
    parts = [[]]
    for x in [x for w in [c.head] + c.args for x in PIECE.findall(w)]:
        if x in ("{", "}"):
            parts.append([])
        else:
            parts[-1].append(x)
    return [t for t in (fw.parse(words, c.cwd, c.ps, c.env) for words in parts) if t]
```

**3.2 item 7**: "some word ... lower-cased" gains "or a piece of it between braces"; "the last `fw.positional(c.args)` word is `literal`" becomes "every `fw.positional(c.args)` word is `literal`, at least one":
```python
def moved(fw, c):
    """True when c leaves the directory uncertain: a cd, pushd or popd that is not a plain `cd <literal>`."""
    if not any(p in fw.SHELL_CD + fw.BACK for w in [c.head] + c.args for p in re.split("[{}]", w.lower())):
        return False
    to = fw.positional(c.args)
    return not (c.head in fw.CD and to and all(literal(fw, p) for p in to))
```

**3.2 item 10**: `hidden` and `shown` become the text below; item 11 calls `shown(fw, c, lost)`. The paragraph after the code becomes: "The head is a name of the table, never hidden. The order (hide, then cut) is I3: a cut first could drop the mark that hides. `clip` also turns a lone surrogate into ASCII, which would otherwise stop the write of the file."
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

**3.5 (P8).** The r3 rows of T1 stay. One new T1 row, count 4, relation `no`:
```python
    ("PS:if ($k) {ls} else {ri \"HKCU:/a/{1-2}\" -r}; gci | %{ri \"${d}/$_\" -r}; ri -r /tmp/t9/x \"{b}/c\"; "
     "cd /tmp/t9; %{cd /work/repo; ri b -r}", 4, "no"),
```
T2: the G3 `result({}, "x"),` stays. After the `use("ps", ...)` call stands the first line; the `env` call becomes the rest; the total is 12:
```python
            use("pw", "if ($x) { ri $f.Where{ $_.y } -r } else { curl -u u:tok9 h }", 3, tool="PowerShell"),

            use("env", "env -i T=tok4 find b -delete -exec env T=tok6 x {} +; rm -rf \"$(./where -H \"A: tok5\" u)\"; "
                "cd \"$(./where \"a tok7\")\"; git push -f o x --exec 'T=tok8 y' `./url tok8`", 9),
            use("c", "rm -r c # tok10; git -C \"`a/../tok11 b`\" clean -fd", 9)]
```
```python
    for line in ("main: /work/repo: git reset --hard", "sub: /work/repo: rm -rf build", "main: ?: rm -r b", "main: /work/repo: ri <cut>",
                 "main: /work/repo: git -c http.extraheader=<cut> push -f https:/<cut>",
                 "main: /work/repo: find b -delete <cut>", "main: /work/repo: rm -rf <cut>", "main: /work/repo: rm -r c <cut>",
                 "main: ?: git -C <cut>",
                 "main: ?: git push -f o x --exec T=<cut> <cut>"):
```

Cost for the Lead to weigh: a URL no longer shows its host, and what a find runs is not named. I3's own direction allows both.

replacement texts: P1-P8 re-read; not re-read: none. Code run together; prose texts checked against the measured outputs. Inputs traced: the Lead's 40 secret forms (0 shown), my 21 (0 shown), the Lead's 22 PowerShell forms (none below 82e9cc1e, the same 6 higher), all rows of the r3 test table (counts held).

## Plan questions

- Q1 fit to the spec: blocker -- P1 breaks the dispatch edge on counts, P3-P5 break I3
- Q2 silent points: fit_with_fixes -- P2, the tie went the green way
- Q3 seams: fit -- `shown` has one caller, `found`; `foreign_write` untouched
- Q4 class completeness: blocker as drafted -- walked quoting, nesting, glued words, comments, directory, git's tree, URL forms, block forms
- Q5 tests: fit_with_fixes -- P8. Test file 156 nonblank lines (cap 170); `retro.py` 994, so 310 over main's 684, against an estimate of 230. No row to cut
- Q6 duplication: fit -- none found: one hiding place, `fw.parse` and `git_target` reused
- Q7 code quality: fit -- each function under 20 lines; `crap` not measured, CI reads it
- Q8, Q9: n/a -- no package file, no baseline row
- Q10 architecture and VARIETY: fit -- nothing is stopped on an unknown value
- Q11: fit -- no role judgment moved into code
- Q12 one road: fit -- PowerShell is told by the tool's name; no project name
- factory node: n/a -- nothing under `factory/`
- otherwise: fit_with_fixes -- tried: an operand's brace pair (P1), a substitution over several words (P3), a URL with no `@` left (P4), a cd of several words (P5)
- premises: the Lead's `160 passed` clone equals the spec's texts (diff empty); "40 forms, 0 shown" and "22 forms, none lower" reproduce. The second holds for its sample only (P1)
- class completeness: siblings axis 1 holds, still one road

PowerShell is absent here. That `${d}` is a variable and `{GUID}` in a string is an operand is my knowledge of its grammar: estimate, not verified.

## Probes

Control green (37 passed), byte copy restored, `cmp` equal. By script in my clone, as the dispatch allows, not `mutate_once.py`: that needs a clean tree and the scratch commit was refused by `foreign_write`, so none was made. 13 mutants of the corrected text, each 1 failed: the pair read as a block; tie to the whole reading; no find cut; no PowerShell brace cut; no cut after a backtick; none after `$(`; comment shown; uncertain directory shown; only the last cd word checked; no glued cd; no scheme rule; no `=` rule; no backtick rule for `-C`. The corrected tests on r3's code: 2 failed, on assertions.

Cost: longest line 34,000 characters 0.06 s; `iex` three deep over 1,000 blocks 0.09 s (0.03 s on 82e9cc1e); 40,000 characters of `{a` 0.12 s. The bound of r3 holds.

## Trail

Read: the spec whole; D20-D23; the r2 verdict; the test file; `retro.py` 393-605; `foreign_write.py` 92-380 and 416-563; `_io.py` `path_form`, `clip`; the Lead's `probe.py`. The first code verdict was not opened.

Runs, in `/tmp/claude-0/s/250294773223/scratchpad/t-11118NCK-critic-3`: `old` (82e9cc1e), `r` (r3 applied from the spec by `apply.py`), `fix` (the corrected text), `a1.py` and `a2.py` (forms), `fz.py` (generated forms, timing), `mut.py`. DoD on `fix`: `162 passed, 293 deselected in 28.31s`. No state changed in the main checkout or the builder's worktree.

questions: none
