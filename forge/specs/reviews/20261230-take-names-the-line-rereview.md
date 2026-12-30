# Re-review of `take` naming the unknown line (row F34), task t-11756QAK

Branch `w/t-11751QAK`, the fix `2456461df..1019a4b74`. Files: `forge/tools/talk_share.py` (T), `forge/tests/test_talk_share.py` (Q). Every input below is made up.

`w/t-11751QAK: blocker -- F1 and F2 are closed for the inputs the first review listed, not for their classes (G1, G2); the simpler form closes both (block below)`
failure_class: spec -- the dispatch asks for the first 80 masked characters of ANY line and also for no part of a secret and no address. No mask can promise that for free text. The first review's block, applied word for word, had the same limit.

How likely: small. The one unknown line met so far was a row's head, and the fix shows a head rightly. It blocks because the edges exclude the output and the tool's head promises it cannot happen.

## Findings

**G1, blocks. T:588 (`rows_of`), T:618-620 (`unknown_form`). A secret begun above the line is still shown in part.** Surface: what the mask is given is not what `send` gives it.
- The secret began on an older page: the page's first line is the key's last short line, indented or at the margin. Shown whole: `"Zk3tail9Q=="`. Nothing above it is on this page, so no joining of rows can cure it.
- A row with a private key's BEGIN line, a body line, a line in the form of a block header (`### 7 <stamp> user`), another body line; then the key's last line at the margin. Shown whole: `key_end` stops at the header. `text_of` indents such a line before `send` masks it, `rows_of` does not.
- An environment value holding `<Tag-`: the page writes `<\Tag-`, `text_of` undoes that, this road does not. The value is shown whole, with one backslash in it.

**G2, blocks. T:388-389 (`unaddressed`), T:621-622. Forms of an address still shown** (setting: `https://git.private.test/Owner/Repo-x.git`):
- `api.git.private.test/api/v1/repos/Owner/Repo-x` -> `api.git.private.test/api/v1/the repository`: only one word before the path goes, the host stays.
- `git.private.test` alone, and `other.private.test/team/plan` with no scheme: whole.
- `git.private.test/projects/Owner%2FRepo-x`: whole.
- `https://h.test/a)/team/plan` -> `the repository)/team/plan`.
- `bob:p!w@other.private.test/team/plan` -> `bob:p!the repository`: a part of a password.
- New with the fix: the cut at 4,000 comes BEFORE the address search. An address of 3,990 characters, then `Owner/Repo-x` across the cut -> `the repository Owner/Re`.

**G3, falls with the block. T:619. Another line's words are shown.** When a hidden place crosses the line end, the "last line" begins with the upper line's words: a row `my diary words: <the BEGIN line>` gives `"my diary words: <key>"`. No secret, but not the unknown line, and not what the new head sentence says.

**G4, falls with the block. T:618. No test holds the line on `values`** (read; no row of Q sets an environment value of several lines and calls `take`).

## Which form is better

The simpler one: only a head is shown, of any other line its page and number.
- The class closes by form, not by a longer list. The tool indents every line of a message by two, so a head at the margin is the tool's own word; and a kind made of words alone holds no dot, slash, colon, `@` or `%`, so no address with a host or a path fits. The mask still runs over it, for a secret of letters alone.
- The need is met: the row's case was a head, and a new head is shown whole with its stamp. For anything else the reader calls `list_events` with the named `before_id` and looks at the named line, where it stands unmasked and whole.
- It is smaller: 6 lines fewer than now, and `unknown_form` reads no setting and needs no `unaddressed`.
- Its price: a head with another form of stamp, or with a digit or a dot in its kind, is named by page and number only. Row F34 says "names the line (its first 80 characters, masked)": the Lead changes that wording, or keeps the present form with G1 and G2 known.

A left limit: a head whose kind is a short password of letters, which no mask knows, would be shown. A message's text cannot make such a line.

## Replacement text (G1 to G4, one block, against `1019a4b74`)

T, the head, the end of the paragraph:
```
mask ran, not that no secret is left. No line on screen holds a value or the address; of a page's line it does not know `take`
shows the number, and the line itself only when it is a head whose kind is words.
```
T, `class Unknown`, its docstring:
```python
    """A line of a page has no known form; its arguments: the line, its number on the page, the page's before_id."""
```
T, `rows_of`, the loop's line, and the last branch (the line `before = ...` goes):
```python
    for at, line in enumerate(page["body"], 2):  # line 1 of a page is its preamble
```
```python
        else:
            raise Unknown(line, at, page["before"])
```
T, `unknown_form`, whole:
```python
def unknown_form(root, line, at, before):
    """The refusal that names an unknown line by its number and its page. Only a head is shown, so that its kind can be learned,
    and only one whose kind is words, which no address is; any other line may be a part of a secret that began above it or on
    another page, which no mask can know. With no mask, no line."""
    shown = ""
    try:
        head = ROW.fullmatch(mask(line, secrets_of(os.environ), table(root))[0])
        if head and re.fullmatch("[A-Za-z ,_-]{1,80}", head[1]):
            shown = ': "%s"' % head[0]
    except memory.Refuse:
        pass
    page = "the page before_id %s" % before if before else "the latest page"
    return "a line of a page has no known form%s (line %d of %s)" % (shown, at, page)
```
`take_one` stays: it passes `*exc.args`. `unaddressed` and its test stay as the fix left them (see Seams).

Q, `test_take_reads_one_chain`: these rows replace the five from `a line at the margin` to `see <key> now`, their two comments included:
```python
    ([(None, page("f1", row("Claude", "x"), "a line at the margin", more=False))], 3,
     "no known form (line 5 of the latest page): nothing was written", None),
    ([(None, NEWER), ("f2", page("f1", row("Claude says", "x"), more=False))], 3,
     'no known form: "[Claude says 2026-12-01 10:11 UTC]" (line 2 of the page before_id f2): nothing was written', None),
    # a head with an address in it, and one with a secret of letters alone
    ([(None, page("f1", row("Claude at h.test/a/b"), more=False))], 3, "no known form (line 2", None),
    ([(None, page("f1", row("Claude s" + "k-" + "abcdefghij" * 2), more=False))], 3, "no known form (line 2", None),
```
Q, `test_which_rows_are_kept`, the page with the broken table, and its assert:
```python
    paged(a, "lead", (None, page("f1", row("Claude says", "x"), more=False)))
```
```python
    assert "no known form (line 2 of the latest page): nothing" in run(capsys, root, a, "take", "session_01Ab")[1]
```
`replacement texts: G1 to G4 re-read; not re-read: none`. Applied in a second scratch clone: the whole test file 97 passed; `git apply --check` of the same diff on a clean `1019a4b74` passes. Against `1019a4b74`: T 15 added, 18 removed; Q 8 and 11. The local CI run on it is the builder's. Inputs traced: every one of G1 to G3 (page and number only), a new head, a new head after an unfinished key, a new head with an address, `[Claude <other stamp> UTC]`, a known kind with an unknown `, start only`, a word of 200,000 letters (0.1 s).

## Verdict lines

- `fit to the spec (Q1): blocker -- G1, G2; the other edges hold: a stopped turn left out and counted, exit 3 and no file, no mask no line, the right page`
- `silent points (Q2): fit -- a Refuse from the mask, the table or the setting drops the line`
- `seams (Q3): fit -- unaddressed serves send and fetched: what it takes out more is the path in another case and one word before it, both wanted in a refusal; a file path that holds the repository's path loses one more folder name, harmless. A host named alone stays in their refusals, as on main: not this diff's`
- `class (Q4): fit_with_fixes -- G1, G2 (the block)`
- `tests (Q5): fit_with_fixes -- G4; the two new rows guard F1 and F2 only at their listed inputs; no duplicate row; in the block the letters-only secret fits the words' form unmasked and is refused masked (run), so its row holds the mask`
- `duplication (Q6): none found -- unknown_form, unaddressed and "no known form" grepped over forge, factory and .claude: only T and Q`
- `code quality (Q7): fit_with_fixes -- G3; the block removes four steps whose order matters`
- `line ends (Q8): fit -- no carriage return in either file`
- `ratchets (Q9): not read -- no CI run was given; the dispatch reports ci.py --local as exit 0`
- `invariants, variety (Q10): fit -- one session is refused, the others go on; no frame invariant touched`
- `role judgment in code (Q11): fit -- none`
- `one road (Q12): fit -- no language, project or case name added`
- `factory node: n/a -- no file of factory/ touched`
- `otherwise: a kind never seen -> shown or numbered; a stamp of another form -> numbered; neither ends the run`
- `docs: fit -- F5's sentence is there, G3 makes it inexact, the block replaces it; no page of forge/docs or docs names this output`
- F3, F4 of the first review: closed.

class completeness: walked for F1: above in the row, above on another page, the transforms of `text_of` that this road skips (header, tag, carriage return: the last one holds). For F2: scheme, user, port, IPv6, deeper path, encoded path, backslash path, host alone, the cut. The other refusals of `take_one` print no page text.

`probe: none -- three calls of mutate_once.py had a bad --test argument (a file with no test name), each `outcome: invalid`, no mutant was run; invalid calls count, so the cap of three is spent`

## Trail

- Read: the fix diff; the diff `91931a33d..2456461df`; T 35-215, 377-455, 474-684; Q 345-425; `spend_share.py` `read_setting`, `same_place`, `said`; the first review; the dispatch; row F34.
- Control, clean clone at `1019a4b74`: `-k "take_reads or rows_are_kept or no_part or branch"`: 27 passed.
- Inputs: a scratch script calls `rows_of` and `unknown_form` with a made-up setting, first on the fix, then on the block.
- Not done: no `take` on the real archive, the setting file not opened, nothing written in the builder's worktree (its status is empty).
