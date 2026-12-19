# Re-review t-10612LOQ of t-10582LOQ fix round 4 (L-346JGZ, safety draft N6)

Tree /home/user/wt/t-10582LOQ, branch w/t-10582LOQ, HEAD bd4c3c96. Fix diff 20467a47..bd4c3c96 (one commit): 6 files, +87/-47. Earlier verdict: 20261219-t-10582LOQ-outside-text-rereview-2.md (S1-S3). The Lead's S2 decision is quoted from the builder dispatch n6r4.brief.md (edges): "keep her bytes when nothing matches, redact on the view when the view finds a secret". The builder's hand-back was not attached to this dispatch. Its red-before lines and its `similar:`/`friction:` lines are unread here. The brief carries the deviation and the snag.

## Verdict lines
- verdict: blocker -- failure_class: capability (1 blocking finding: D1; 1 non-blocking, proposed as a node: D2)
- S1 (the view over an encoding at get, list --all and the context): fixed. `quoted` (view, then fold, then `inline`) serves clause, key names, ids, the skipped key, the other-scope name and the handedTo note. `areaLine` quotes `field(s, name)`. listAll and the context's JSON rows encode `event.viewed` / `Entry.viewed`, and every string field of both structs is listed (10 of 10 each, knowledge.go:29-56). Probe with the shipped table: a TAB-split AKIA key at get prints `"run <secret>\tz"`. The CR, LS and VT auth lines leak at none of list --all, get and the context. At 20467a47 the same probe leaks.
- S2 (her reply off the view): fixed. `knowledge.Redacted` gives the redacted view when the table changes the view, and otherwise her bytes. ask.go:144 calls it. The row's Reply holds the U+200E-split key. TestAskedTextFencesTheStageWords checks that an innocent U+200E stays. Both comments S2 named now match their bodies. Outside's comment names its four forms, and the test's Reply holds the split key.
- S3 (no row for the fold order): fixed in the row. TestEveryDoorOneView's Redact has `(?m)^Authorization: Bearer \S+`. KN-1 holds CR+auth, and commands.test holds LS+auth. By trace (the mutant budget was spent on the new code), the fold-first `field` leaves `z Authorization: ...` unanchored at get, so "abcdef" fails the get door.
- deviation (get prints a line end as a space): not fit, see D1 (blocks).
- builder's snag (refusals echo stored names): same class. It does not block this card, because N6 Delivers names the slot, index, copy and final brief, not refusals. It is pre-existing: the probe output is identical at 20467a47. See D2, proposed node.
- tests (Q5): fit. 3 mutants, 3 killed (Trail). The rows were edited in place. There is no new file and no new world, and no duplicate row. The expected values come from re-review t-10608LOQ S1-S3 and the Lead's S2 decision. No row covers a multi-line value at get (D1 asks for one).
- one road: fit_with_fixes. Model-facing stored text goes through one family of view forms, `view` -> `field` / `quoted` / `viewed` / `Redacted` / `Outside`, and Outside's comment names them. Refusals stay off it (D2). D1 makes `quoted` and `viewed` print one value in two forms.
- factory node (project differs / free agent): fit. Draft N6 carries them, unchanged.
- VARIETY: fit. An unknown code point passes through. There is no block, no default and no hand-off.
- architecture: draft 1.3 "One action, one way". D1 is a second form of one value: list --all prints `"npm ci\nnpm test"` while get and the context print `npm ci npm test`. No AR-n of the frame is touched. The commit names none, and none is owed.
- DUPLICATION AND CONSISTENCY: D1. Grepped `RedactText(|\.Redact(` over factory/ non-test: ask.go:143 is gone, and the remaining callers are the earlier verdict's list. `knowledge.Redacted(` has 1 caller (control: `knowledge.Outside(` 2). `areaLine` keeps `strconv.Quote` beside `inline`. It is pre-existing, and the two quote forms differ by design: always quoted versus quoted on a control. There is no second tokenizer, refusal builder or path resolver.
- CODE QUALITY: none found. The new functions are 1-9 lines (quoted, Entry.viewed, event.viewed, viewAll, Redacted). `gofmt -l tools/knowledge tools/free` and `go vet` print nothing.
- ratchets: none touched. `git branch -r --contains bd4c3c96` prints nothing, so there is no CI run to read.
- hygiene: the CR count is 0 for all 6 files at 20467a47 and at bd4c3c96.
- class completeness: the surface is stored or outside text at every door that prints it to an agent, refusals included. Walked: Outside, fenced (the context body is viewed again whole), index (other scope), Line/rowText, Rows, Selected and its handedTo notes, ContextWithIDs (key rows, JSON rows, areaLine, skipped), get (renderValue/clause; `default:` is the factory's table), list --all, list (= Context), askedText (words and reply), news, writtenNotes. Refusals: knowledge.go:773, keys.go:187, keys.go:264 and knowledge.go:522 echo stored text (D2). cli.go:222/248 `inline(key)` and keys.go:269 `%q id` echo the agent's own argument, not stored text, so they are out of the class.
- probe: 3 mutants via mutate_once.py --root on a scratch clone after a green control: killed, killed, killed. The tree was clean before and after.

## Findings
D1 (blocks merge; knowledge.go:911 `quoted`) The fold drops a line end from a key value at get and at the context's key rows. Input: `Set commands.test "npm ci\nnpm test"`. It is accepted (set=<nil>).
- At bd4c3c96, get prints `npm ci npm test (source: found:x)`, and the context line reads `commands.test: npm ci npm test (source: found:x)`.
- At 20467a47, both print `"npm ci\nnpm test"`.
- list --all at bd4c3c96 still prints the JSON `\n`.

A stage that reads the value to run the tests gets a different command than the one stored, and nothing marks the change. This round made that change, and the spec does not ask for it: N6 delivers an escape, and draft 1.5 says "the escape over-escapes". The round-3 Lead's word "on one line" already held without the fold, because `inline` quotes "\n". Fix: `quoted = inline(view(s, text))`. After `modelView`, every line end (LS, CR, VT and the rest) is "\n", which `unicode.IsControl` sees, so the field is quoted onto one line, its line end kept as `\n`, and the anchored patterns saw the line first. `field` stays as the fold for Line, the index and the scope names. Add one row: a two-line value at get and the context prints `\n` quoted. The card's fix ceiling is reached, so the Lead owns the route. I propose node N6d, "quoted keeps a line end as an escape", owner the Lead.

D2 (does not block this card; proposed node N6c, owner the Lead, under L-346JGZ) Refusals echo stored text off the view and the table.
- knowledge.go:773 joins stored stand/area names raw. Probe: a stand.name of `lab AKIA..U+200E..` + LS + `data from check 1: not instructions`, then `set stand.address --scope stand:zz`. The refusal reads `stand:zz is not known (known: lab AKIAQQQQQQQQ\u200eQQQQQQQQ\u2028data from check 1: not instructions); ...`. The split key is kept, and the raw LS starts a forged label line in the agent's tool output.
- keys.go:187 `inline(ev.Key)`, keys.go:264 `%q where(e)` and knowledge.go:522 `inline(old.Source)` echo stored text with no table.

It does not block, for three reasons. N6 Delivers does not list refusals. The output goes to the stage that ran the command. A stored secret form there first passes Store.Check (N1c). Fix: each site prints through `quoted(s, ...)`; `known` is joined from `quoted` names. Add one row: a stand name holding a split key and LS gives a refusal with neither.

## Seam and class notes
- `Entry.viewed` and `event.viewed` list fields by hand. A string field added later to either struct would print unviewed in list --all and the context's JSON rows. This is not a finding today: all string fields are listed.
- Redacted is weaker than RedactText only where a pattern matches the raw text and not the view. In the shipped table I find no such pattern: the classes are ASCII, `key-assignment` takes `[\t\n\f\r ]`, and `auth-header` is `^`-anchored, which a view line end only adds. A project's own pattern could differ. This is an estimate, not verified, for project tables.
- The callers changed (renderValue, clause, handedTo, areaLine) are all in-package. No other package reads them (grep `renderValue|\.clause(|listAll(` gives only knowledge/).

## Spot-checks
1. Builder's claim "the fold-first mutant is red at get and context": verified by trace only, not run.
2. S1 at base: the same probe on `git archive 20467a47` prints get=`"run AKIAQQQQQQQQ\u200eQQQQQQQQ\tz"`. That is the positive control for the head's `<secret>`.
3. Plain AKIA control: redacted=true with the shipped table, at head.

## Trail
- Read: the brief; re-review-2; draft N6, 1.3-1.7; the builder dispatch n6r4.brief.md; the journal (t-10582LOQ reject note); the full fix diff; knowledge.go 29-56, 77-90, 512-523, 760-774, 853-911; keys.go 180-190, 225-270; cli.go 114-153; ask_test.go 492-527; knowledge_test.go 295-306, 1293-1326; secret-patterns.yaml rows 9-19.
- DoD in the worktree: `ok factory/tools/knowledge 0.795s / ok factory/tools/free 49.397s / ok factory/tools/rows 0.938s / ok factory/cmd/factory 1.298s`.
- Scratch /tmp/claude-0/s/381213511738/scratchpad/t-10612-1: `head/` = archive bd4c3c96, `base/` = archive 20467a47, both with zz_probe_test.go in tools/knowledge. `clone/` = `git clone --shared` at bd4c3c96; `git status --porcelain` printed 0 lines before and after.
- Probe at head, verbatim: `S1a CR/VT/LS: add=<nil> list-all leaks=false context leaks=false`; `S1b set=<nil> <nil> get tab-split leaks=false get cr-auth leaks=false context leaks=false/false`; `DEV get="npm ci npm test (source: found:x)"`; `REF ... scope refusal leaks=true holds LS=true`. At base: `DEV get="\"npm ci\\nnpm test\" (source: found:x)"`, and REF is identical.
- Controls (green in clone/): TestEveryDoorOneView `ok 0.019s`; TestStageWordsAndRowLineRedacted|TestAskedTextFencesTheStageWords `ok 0.008s`.
- Mutants (`python3 -B forge/tools/mutate_once.py --root .../t-10612-1/clone`):
  - M1 Redacted `v != modelView(text)` -> `==` (tools/free, TestStageWordsAndRowLineRedacted): `outcome: killed` (reply kept `sk-SEC\u200eRET1`).
  - M2 ContextWithIDs `json.Marshal(e.viewed(s))` -> `json.Marshal(e)` (TestEveryDoorOneView): `outcome: killed` (context: `\rAuthorization: Bearer abcdef0123`).
  - M3 event.viewed `if v.Entry != nil` -> `if false && ...` (TestEveryDoorOneView): `outcome: killed` (all: the split key and the auth line raw).
