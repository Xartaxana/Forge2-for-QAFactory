# Re-review of the Testing page's fix round, first review of N2 (t-10903IMT, L-608IMT)

A, the fix round (`0d4f7120..93f0902a`): blocker -- `journal.FirstWords` prints secrets that the base masked. The rest of the round is right.
B, node N2 (`0d4f7120..e837cf73`): fit_with_fixes -- the gate is right; the brief leaves four doubts a model will fill by guessing.
failure_class (A): capability

T = `factory/tools/dashboard/testing.go`. Folder: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10903IMT-1/` (k.py, m.py are new; a.py to f.py are copies).

## Findings

### Blocking

**A1. A masked secret now stands in the open (`journal/account.go::FirstWords`).** Run k.py: the same request through the binaries of `0d4f7120` and `93f0902a`, `free status`:

| request (three lines) | base | head |
|---|---|---|
| line ends are a lone CR, second line `Authorization: Basic dXNl...` | `<secret>` | the value in full |
| the same, line ends U+2028 | `<secret>` | the value in full |
| `cookie: sid=abcdef123zz; a=b`, U+200E inside `cookie` | `<secret>` | the value in full |

The page prints the same. Why: the `auth-header` pattern works line by line. The new code redacts the raw text, where these line ends and the hidden character stop the pattern, then joins the lines, so the redaction inside `Quoted` has no line left to match. The base redacted the model's view of the text, lines intact.
Fix, tried in my clone: `strings.Fields(knowledge.Redacted(s, string(b)))` in place of `strings.Fields(s.RedactText(string(b)))`. All three are masked again, and `TestOpenList*` is green. Add the lone CR and U+2028 rows at a door that uses the shipped patterns (the `sk-SECRET1` stub cannot show this).

The rest of your question:
- The cut never leaves half a secret (`<sec...`).
- `Bearer`, line end, token: masked now, open on the base; better.
- A `ghp_` token split by a line end is printed in two halves, on the base too; not new.
- In the agent's list it is harmless: always one line, so pasted text cannot start an entry or open a fence. An empty request gives an empty `first words:`.

### Should fix

**A2. Cost warnings stand on the first tab (T:159).** `all.Notes` takes every capture warning. A test in my clone with two sessions that share 20 records gives `C2: copied history: 20` as the first note of Testing. `capture.go:458` (child spawn time) goes the same way. They speak of cost, already stand under Cost, and mean nothing to this reader. The first review's text ("start from the warnings always") was too wide.
Fix: `Captured` keeps the journal's three warnings in a field of their own as well; `testing()` takes those and the early return tests them. Decide whether `buildError`'s line stays here; I would keep it.

**B1. No word for a run nobody split.** The brief wants "a row per level and origin", but a runner often prints one total for new and old tests. A strong model subtracts or writes null and loses the total; a weak one guesses the split.
Fix: one row with a null `origin`. Gate and page already take it.

**B2. `severity` when the bug gives none.** "`not set` when the file says so" leaves out a file with no severity, and a defect that stands only in the answer. A weak model picks a word. The spec: a word not named is blank. The same holds for `level`.
Fix: null. Gate and page agree on it (`m.py`: "not recorded").

**B3. The request's own verdict words have no place.** The spec puts them in `why`; the brief does not say so, and adds that `verdict` says what the answer says. For a request that asks GO / NO-GO, the literal reading is `"word": "GO"`, which T4 refuses: a lost round.

**B4. `ready after your checks`.** Everywhere else in this brief "you" is the agent, so it can be read as "after my own checks".

Fix for B1 to B4, exact text. In the JSON: `"severity": "<the word the bug gives>", "file": ...` (this also restores the missing space before `"file"`), and `<n>` for each `<number or null>`. The paragraph after it:

> `verdict`, `severity`, `tests` and `not_checked` repeat the answer: nothing is rerun to fill them, and what nobody recorded or named is null. Leave `verdict` out when the request asks for none; the request's own verdict word goes in `why`; `your checks` are the person's. `tests`: the autotests run in this request, one row per level and origin (`new`: written in this request), lowest level first; a run nobody split is one row with a null `origin`; a test counts once, by its latest result.

The paragraph grows by 34 bytes and the JSON loses 79, about 45 less in all with four gaps closed. What went was said twice: "a count nobody recorded is null" beside three `<number or null>`, and the `not_checked` sentence, which repeated the paragraph's first one.

### Small

- **A3.** A broken `work.json` is passed over (T:241): with no `save.json`, the tab shows the plan's old question as the open one (m.py, first case), while the comment says a broken file is not passed over. Not new. Fix: drop `&& x.err == nil`.
- **B5.** `` `not_checked` row 1 ... must be an object `` does not say which object; a list of plain texts is the likely mistake. Fix: name the fields, `{what, why, waits_for}` and `{level, origin, passed, failed, not_run, run}`, as the verdict's refusal does. In the severity refusal, "or null" for "or `not set`".
- **B6.** The rule for a count lives twice and differs: `countProblems` takes 2000000000, `tally` (T:273) calls the sum "not recorded" (m.py). Fix: one `journal.Count` beside `Looked`, used by both.
- **B7.** The report's reason for giving no level examples, "no level list in shipped data", is wrong: `craft/levels.md` (Craft, second item) names unit, api, integration, e2e_ui. By the spec's rule (blank) none is needed. If you want the pyramid to have names in a project without level words, that list is the source.

## First review, 1 to 14 and (a) to (e)

- 1 fixed: `testing`, e.py (both cases show the note); too wide, see A2.
- 2 fixed: `bugTable`, `bugList.unknown`; a.py: "not recorded, unknown for requests: 1"; "1, unknown for requests: 1".
- 3 fixed: `why`, `list`; a.py, f.py.
- 4 fixed: `placed`; d.py 3 bugs, a.py 6, finders apart.
- 5 fixed: `add` by `paths.Same`; a.py: case and `..` give 1 each.
- 6 fixed: `looks`; f.py shows 9.
- 7 fixed: `seen`, `min-width`; b.py: red arc 1.0.
- 8 fixed: `testers`, `targets`; both notes stand.
- 9 fixed: `jsonFile.err`, `lack`.
- 10 fixed: a row each; the null row now has numbers after it.
- 11 fixed: `placed`. 12 fixed: the card holds the title. 13 fixed: `full`. 14 fixed: `testing`.
- (a), (b), (c), (e) fixed: `requestTab`, the template, `draw`, `testing`. (d) fixed: one function, but see A1.

## Verdict lines

- Fit to the spec: A fit; B fit_with_fixes -- B3 is a sentence of the spec the brief does not carry.
- Silent points: fit -- the builders chose null and "not recorded", never 0.
- Tests (Q5): fit_with_fixes -- the A1 rows are missing. Expected values come from the findings and the spec. No duplicate gate row: the rows for `tests` and `not_checked` each guard their own key.
- Duplication and consistency: fit_with_fixes -- B6. `FirstWords` is one function, the copy in `free` is gone.
- Code quality: fit_with_fixes -- the comment of A3. No function over 60 lines or 3 levels.
- Judgment in code, new text for a role (Q11): fit -- the gate checks form only.
- One road (Q12): fit -- no language, project or case name; levels and severities are free text.
- Factory node: fit -- all three answers are in the spec, `project differs` and `free agent` also in N2's report.
- Architecture and VARIETY (Q10): fit -- an absent field, a null, another level or `waits_for` closes. The verdict's four words are a closed list by the spec; its exit is `why`, once B3 says so.
- The gate: fit -- an old record closes; nothing a project may rightly write is refused, except its own verdict word (B3). Forms of gate and page agree but for B6.
- The answer turn: fit -- the old `save.json` stays on disk (no removal in `free`), and item 2 keeps what was not touched. The new sentence in item 4 half repeats that, but it answers a real doubt when one test is rerun: keep it.
- `craft/bug.md`, `craft/report.md`: no conflict; `not set` stays a word the bug may give.
- Ratchets: not judged -- the branch is not on origin, no CI run.
- class completeness: line ends (LF, CR, U+2028), hidden characters, cut, split token, key block, over the list and the page; absent, null, empty, wrong type, huge, gone, broken over every reader of `save.json` (page, gate, end print, savers).

## Probe

Clone clean before and after; control runs green (`TestTesting*`, `TestGates`). Three mutants, all valid:
- bug join, `&& x.anchor == anchor` dropped: `outcome: killed` (TestTestingJoinKey)
- `bugTable`, `l.unknown > 0` to `> 1`: `outcome: killed` (TestTestingJoinKey)
- `countProblems`, `n < 0` to `n < 1`: `outcome: killed` (TestGates, "page fields at their limits")

## Trail

Read: the spec, both reports, the first review, the whole diff, `testing.go`, `account.go`; in part `gates.go`, `entry.go`, `state.go`, `save.go`, `run.go`, `capture.go`, `knowledge.go`, `store.go`, `secret-patterns.yaml`, `bug.md`, `report.md`, `levels.md`; the two newest screenshots. Run: a.py to f.py, k.py, m.py, one throwaway test for A2, removed. The worktree was only read.
Not done: a live run of the last stage (B1 to B4 are read, not measured), g.py (Cost), a browser, 375 px, `free`'s full tests.
