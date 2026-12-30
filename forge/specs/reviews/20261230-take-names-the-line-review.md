# Review of `take` naming the unknown line (row F34), task t-11755QAK

Branch `w/t-11751QAK`, head `2456461df`, base `91931a33d`. Files: `forge/tools/talk_share.py` (T), `forge/tests/test_talk_share.py` (Q). Every input below is made up.

`w/t-11751QAK: blocker -- the shown line can hold a secret's part (F1) and the host or the path of a repository's address (F2), both against the dispatch's edges`
failure_class: capability

How likely: small. The one unknown line in the 1,239 pages (the dispatch's number) was a row's head, and a head is shown rightly. F1 and F2 need a line of a message's text at the margin. They block because the edges exclude the output and the new docstring promises it cannot happen; the cure is ready below and the code grows by three lines.

## Findings

**F1, blocks. T:584-587 (`rows_of`), T:614-619 (`unknown_form`). The line is masked alone, a sent text is masked with its neighbours.** Surface: masks that need the lines above.
- A row with a private key's BEGIN line and one body line, then the key's last short line at the margin: shown `"Zk3tail9Q=="`. `send` hides all of it (`key_end`).
- A row that ends in `<a password's name> =`, then the quoted value (24 letters) at the margin: shown whole. The table's row `key-assignment` crosses a line end, so `send` hides it. `aws-secret-value` crosses one too (read, not run).
- An environment value of several lines, its second line at the margin: shown.

**F2, blocks. T:383-389 (`unaddressed`), T:619. An address is left in part or whole.** Surface: forms of an address that git's own words never had.
- `https://<name>:<password>@git.private.test/Owner/Repo-x`: shown `<key>git.private.test/the repository`. With another repository's path: `<key>other.private.test/team/plan`, whole. The mask takes the scheme and the password, so the address search finds no scheme. Taking the address out first is no cure: a password with `)` in it would then show its rest.
- `git.private.test/Owner/Repo-x` with no scheme: the host stays.
- `owner/repo-x`, the setting's path in another case: shown whole.

**F3, fix before merge, does not block. T:595-599. Larger than the need.** `rows_of` has one caller; given the page, it raises with the `before_id` itself, and the catch and second raise in `text_of` go (5 lines become 1).

**F4, fix before merge, does not block. T:619. Slow on one long word.** `unaddressed` was fed git's words of 200 characters, now it gets a whole line. A made-up word of 10,000, 20,000 and 40,000 letters took 0.35, 1.35 and 5.92 s: four times for each doubling. Cut to 4,000 after the mask: 0.07 s.

**F5, fix before merge, does not block. T:19-20. The tool's head** says what the screen never holds, and not that words of a private conversation can now stand there.

## Replacement texts (F1 to F5, one block, against `2456461df`)

T, the head, lines 19-20, the end of the paragraph:
```
mask ran, not that no secret is left. No line on screen holds a value or the address; `take` shows the start of a page's line
it does not know, masked: words of that conversation may stand in it.
```
T, `class Unknown`, its docstring:
```python
    """A line of a page has no known form; its arguments: the text it stands in, the line last, then its page's before_id."""
```
T, `unaddressed`, the loop:
```python
    for name in (path, path.removesuffix(".git")):  # with its host, and in any case: hosts take a path in either
        words = re.sub(r"(?i)(?:[\w.-]{1,100}(?::\d+)?[/:])?" + re.escape(name), "the repository", words)
```
T, `rows_of`: the signature is `def rows_of(page):`, the loop `for line in page["body"]:`, the last branch:
```python
        else:
            before = got[-1][2] if got and not head else []  # a secret may begin above the line; a head ends the row
            raise Unknown("\n".join(before + [line]), page["before"])
```
T, `text_of`: the `try`, its `except` and `for kind, stamp, lines in rows:` become
```python
        for kind, stamp, lines in rows_of(page):
```
T, `unknown_form`, down to `shown =` (the rest stays):
```python
def unknown_form(root, text, before):
    """The refusal that names an unknown line, the last of `text`, so that its kind can be learned: masked with what stands
    above it and only then cut, so that no part of a secret is shown; what touches a hidden place goes with it, since an
    address with a password in it is hidden only up to its host. The repository's address and any with a scheme or a user
    go too. With no mask, no line."""
    try:
        values = secrets_of(os.environ)
        values += [x for v in values for x in v.splitlines() if len(x) >= LONG]  # the lines below are not in `text`
        line = mask(text, values, table(root))[0].split("\n")[-1]
        line = re.sub(KEY + r"\S+", KEY, line)[:4000]  # the search for an address is slow on a long word
        shown = ': "%s"' % unaddressed(line, *spend_share.read_setting(spend_share.setting_file())[:2])[:80]
```
Q, `test_take_reads_one_chain`, after the row of the 80th character:
```python
    # a secret that begins above the line; an address whose password is hidden
    ([(None, page("f1", row("Claude", BEGIN, "MIIabc") + "\nZk3tail https://bob:" + "pw@h.test/r", more=False))], 3, '"<key>" (the', None),
    ([(None, page("f1", "see https://bob:" + "pw@h.test/r now", more=False))], 3, '"see <key> now" (the', None),
```
Q, `test_no_part_of_the_address_is_said`: the last word of the tuple, and the assert:
```python
                  "remote: see %s/security" % url[:-4], "git@github.com:%s: closed" % path, "see github.com/SomeOwner/Private-Talks"):
        assert "owner" not in said.lower() and "private-t" not in said.lower() and "github" not in said and said.startswith("the push failed (")
```
`replacement texts: F1, F2, F3, F4, F5 re-read; not re-read: none`. Applied in a second scratch clone. The whole test file: 98 passed, before the head's sentence, one docstring sentence, the two lines on `values` and the word in `test_no_part` were added; after them the 27 tests of `-k "take_reads or rows_are_kept or no_part or branch"` passed. Inputs traced: a new head; a new head after an unfinished key (still shown, since a head ends the row); a plain line at the margin; a token across character 80; a line with a carriage return; the F1 and F2 inputs, all hidden now. The sum: code 19 lines added, 16 removed; tests 5 and 2.

## Verdict lines

- `fit to the spec (Q1): blocker -- F1, F2; the other edges hold: a stopped turn is left out and counted; any other unknown line gives exit 3 and no file; the page is named rightly`
- `silent points (Q2): fit_with_fixes -- F2; with no mask the line is dropped, the safe way`
- `seams (Q3): fit -- unaddressed serves send and fetched too; the replacement keeps its test green`
- `class (Q4): fit_with_fixes -- F1 and F2 name their surfaces; see below`
- `tests (Q5): fit_with_fixes -- 3 of 3 mutants made a test fail; the rows for F1 and F2 are missing; no duplicate row; 14 test lines to 27 of code`
- `duplication (Q6): none found -- the diff reuses mask, table, secrets_of, unaddressed, read_setting; grep of rows_of, text_of, take_one, unknown_form over forge and factory shows no second reader of these pages`
- `code quality (Q7): fit_with_fixes -- F3, F4`
- `line ends (Q8): fit -- the file has LF only, as before`
- `ratchets (Q9): not read -- the branch has no pull request, so no CI run; the builder's local run is reported as exit 0 in the journal`
- `invariants, variety (Q10): fit -- an unknown line refuses one session, the others go on; no frame invariant is touched`
- `role judgment in code (Q11): fit -- none`
- `one road (Q12): fit -- the same mask function as send; no project, language or case name added`
- `factory node: n/a -- no file of factory/ is touched`
- `otherwise: a head never seen ("new kind") -> refused and named; the closed list of heads has its door`
- `docs: fit_with_fixes -- F5; docs: none is true of forge/docs`

class completeness: axis 1 walked (one mask, one address remover, both shared with `send`). The refusals of `take_one`: a missing page names its `before_id`; a circle names none, prints no page text and leaks nothing. Left as it is: a line under 16 signs of an environment value of several lines, when the value does not end on it; the tool looks for no value that short anywhere (`LONG`).

## Spot-checks

- What gets past `except memory.Refuse`: the setting, absent, broken or on a cloud host with none, refuses the whole `take` in `fetched` before a page is read, so `unknown_form` meets it only if it vanishes in between, and `load` turns its faults into a Refuse. The table as a folder, not UTF-8, a list, a null row, and a broken `project.json`: each gave the refusal without the line. A mask that does not settle raises Refuse (read, not run).
- One traceback was found: a table nested 200,000 deep raises RecursionError in `secret_scan.load_table`. It stands on main for every caller, needs a corrupted tracked file and prints no line: not a finding.
- The cut: the whole line is masked before it, so it can leave `<key` and never a part of a masked token. An address is taken out before it too.

## Trail

- Read: the diff whole; T 1-330, 330-470, 470-720; `spend_share.py` `read_setting`, `Clone`; `spend_counts.py` `load`, `home`, `folder`; `secret_scan.py` 67-130; the table's rows; the dispatches of builder and critic; row F34; the spec's `missing` and `take`.
- Control, clean clone at the head: `-k "take_reads or rows_are_kept"`: 15 passed.
- Probes, `mutate_once.py --root <scratch clone>`: (1) the line cut before the mask: the row of the 80th character failed on its assert; (2) `shown = ""` made `shown = line`: `outcome: killed`; (3) the `before_id` dropped: the row `before_id f2` failed on its assert. For 1 and 3 my filter cut the runner's outcome line off, the FAILED line was seen. After each, `git status --porcelain` printed nothing. A fourth call of the runner had bad arguments: `invalid`, no test run.
- Not done: no `take` on the real archive, the setting file not opened, nothing written in the builder's worktree.
