# Spec: bug investigation on the red-analysis page (t-10126PKP, designer draft r0)

Intent: W-508PKP (vary the start, find the exact step, check similar places, what else world practice holds); W-509PKP option (a): `red-analysis.md` is the one home of bug investigation, manual-pass, deep-look and bug point to it; W-93: no new document. Recon: forge/specs/recon/20261211-t-10124PKP-bug-investigation-practice.md (section 2: held and lacking). Form: forge/specs/20261211-test-design-page-spec.md. Text in sections A-D is English ASCII, LF. Every OLD and every insert anchor below hit once in its file before this draft (trail).

designer: this file (draft for Lead acceptance)
manifest-skip: none

## 1. Scope, nodes, invariants, variety

Goal: each way to narrow a failure down is stated once, on `factory/craft/red-analysis.md`; manual-pass, deep-look and bug keep a one-line pointer and their own use; every stage set whose pages point to the page hands it.

Nodes (disjoint owns; one PR; N4 lands in the commit of N2 or before it -- ORDER: no pointer this spec adds names a page its set does not hand):
- N1 red-analysis. owns: /home/user/Forge2-for-QAFactory/factory/craft/red-analysis.md. Text: A.
- N2 pointers. owns: /home/user/Forge2-for-QAFactory/factory/craft/manual-pass.md, /home/user/Forge2-for-QAFactory/factory/craft/deep-look.md, /home/user/Forge2-for-QAFactory/factory/craft/bug.md. Text: B.
- N3 witness. owns: scratchpad/<task>-1/ only; a script reads the JSON of section E and prints one line per key, pass or fail.
- N4 sets (F1 (a); dropped if the Lead takes F1 (b) or (c)). owns: /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (C3-2 `tests` row and its note), /home/user/Forge2-for-QAFactory/forge/specs/20261126-forge2-light-factory-spec-part6.md (A26 `explore` row). Text: C.

DoD (each node): each OLD hits once with `grep -F` before the edit and 0 times after; each insert anchor hits once before and after; every E key holds; no byte > 0x7F and no CR in a touched factory file; headings of each touched page byte-identical to before; `wc -c factory/craft/{red-analysis,manual-pass,deep-look,bug}.md` before and after in the report; craft-pages.yaml untouched (`git diff --stat` shows no line).

Invariants -> check:
- one home per rule (forge/BOOT.md "one home"; factory/RULES.md "one home") -> E `global_counts`.
- a path a role needs is given to it (factory/RULES.md Contracts) -> N4; E part3/part6 keys.
- text read at every stage is added tersely (factory/RULES.md, Writing factory code) -> sizes in section F, F1 cost stated.
- every form is a default (factory/RULES.md Universality) -> the log's form is the page's default; a project's own investigation form is its practice (project differs, below).
- the factory never changes the application (bug page) and the test in the repository is never changed (red-analysis, Independent checks) -> E `in a copy of the test`.
- a destructive move only on a stand marked safe to break (stand page) -> E `marked safe to break`.
- the expectation never comes from the code (red-analysis, Read the red) -> E `already breaks what the requirements and the other named sources expect`.
- no id and no forge reference inside a page (W-496PKP, as the form spec cites it) -> E `absent_re`.
- W-93 no new document -> no file created; E names four existing pages only.

test: (strongest first) witness over E, all touched files (N3) | expected from: this spec E. A live role run on a red is outside this spec.

Checks added: E keys -- owner data (the witness), class presence. No critic criterion is added or changed (F4 (a)). Direction of error (an existing page takes a more consequential role: with F1 (a) the tests performer and the explore launch read red-analysis): toward more work per failure and a larger context, never toward a false green; no code reads the page. Adversarial inputs: a tests performer reads "every red is a place you answer" and starts a full analysis in stage 4 -> the Craft preface (A1) limits what a walker owes before handing a breach on; a failure once in a thousand runs -> the run-count bullet says what the runs made cannot rule out, and "When the budget runs out" still binds; a probe that hides the failure -> "a sign of timing, not a fix"; a wait put into the repository's test -> E `in a copy of the test`.

Variety walk (frame spec section 1):
- axis 1 (language): variety: none -- bisection named by example only ("for example git bisect"); a project with another history tool or no runnable older version -> "where older versions can be run", else the control experiment's "not run, with why".
- axis 3 (runner): run counts and reruns: the project's flaky policy already replaces the page's number (Flaky, unchanged); the new count bullet states a rate, not a number to run.
- axis 7 (stand): timing moved on the stand only where it is marked safe to break (stand page).
- axes 2, 4-6, 8-13: variety: none -- the techniques read no surface, readiness, source route, destination, host, stop, document language, grouping or onboarding state; examples are a start.

project differs: the experiment log's form, the order of the techniques and the run counts -> the project's own investigation template, debugging checklist or flaky policy is its practice, found by the performer and followed (page Craft "a start, never a list to finish"; Flaky's policy line unchanged); one that contradicts testing logic -> a question with the reason; the tools named (git bisect, nightly builds) -> examples, never a condition (page Examples line "A language, runner or tracker named here is an example, never a condition").
free agent: no -- a free agent investigates ad hoc; the page adds what it tends to skip: the worse consequence, ordinary values, the first bad step instead of the last, halving, run counts sized to the rate, the probe effect (recon section 3 mistakes; `estimate, not verified` until a live run).

Contradictions noticed in the brief:
- K1 nodes N1-N3 only, but the pointers land on pages read in sets without red-analysis: part3 C3-2 `tests` = test-case, test-design, test-code, manual-pass, exploration, automate, questions-to-person, stand (+ deep-look by A26); part6 A26 launch row `explore` = exploration, deep-look, test-design. -> F1, N4.
- K2 recon section 2 lacks two items the brief's list omits: record/replay and a shared component in other products. Added as one clause each (S3).
- K3 manual-pass "cut its steps as the bug page says" and deep-look "by the manual-pass rule" carry the duty before a breach is handed on; the brief names only "vary the start". -> F3.
- K4 the precedent's `absent_re` `[A-Z]+-[0-9]+` fails on the made-up product ids already in the pages' Examples (R-4, T-31, B-2, r-7, e-12). E uses a forge-id pattern.
- K5 red-analysis Look around lists "empty and filled, the second time" as neighbours: inputs and states near a product red before drafting, not the vary-the-start test of one failure; kept (S6).

## A. red-analysis.md (N1)

Form: OLD is verbatim (inside a line unless marked whole line); INSERT AFTER/BEFORE names the whole line starting with the quote; NEW in a fence is the exact text. Untouched text stays byte-identical.

### a1 Craft preface (inside line, the paragraph under `## Craft`)

OLD: `The class is a label, not the explanation: the explanation is the root cause below.`
NEW:
```
The class is a label, not the explanation: the explanation is the root cause below.

The ways to narrow a failure down on this page serve every failure you meet: a red, a suspicion, a breach seen in a manual pass or a live look. Take those the failure gives you a reason for; they are a start, never a list to finish. A breach met while walking or looking is handed on as that work says; before that, while the stand is at hand, cut its steps, repeat it once from a clean start and say the worst effect on a person you saw; the search for a worse one is the analysis's, as below.
```

### a2 Root cause and the evidence that tells readings apart (whole line replaced)

OLD (whole line): `- Change one thing in the start state (empty or filled, selected or erased, the previous value, stock) and run again on the stand; the result that differs is the evidence. A result seen from one start is half a fact.`
NEW:
```
- Vary the start: change one thing in the start state (empty or filled, selected or erased, a previous value, a different stock) and repeat the same steps or keys; write each start beside its result. The result that differs is the evidence; a result seen from one start is half a fact. When a field behaves oddly, try this first.
- Vary what surrounds the failure the same way: the settings that persist between sessions, the data the product loads (a file or a list it reads at start, records an older version wrote) and the environment (a browser, a device, a locale or time zone, another stand). The data loaded at start is the one most often forgotten.
- Find the first step where the state goes wrong. The failure you see ends a chain: from a start you know is good, read the state after each step (the stored record, the response, the screen, the log) and name the first step whose state already breaks what the requirements and the other named sources expect. The cause is looked for at that step, not at the one that shows the failure. With many steps, read the state halfway first, then halfway again in the half where it went wrong.
- Cut the steps and the input to the fewest that still fail: remove half at a time, not one by one, and keep the half that still fails; when neither half fails alone, cut smaller pieces. Stop when every step and every part left is needed. A run that fails with another message has not reproduced the failure: count it as a different result. A cut-down failure is easier to explain and shows duplicates.
- When it worked before, find where it stopped working, where older versions can be run: run the same check on a version known good and one known bad, then on the one halfway between, and go on in the half that holds the change (for example git bisect over commits, or halving over nightly builds). Start each step from a clean build; a version you cannot test is marked and skipped, and the wider range it leaves is said. The first bad version and its change are evidence, not yet the cause.
- Watch for the probe changing the result: added logging, a debugger, a slower step, a capture or a wait can hide or create a failure, above all one about timing. A failure that goes away as soon as you look closer is a sign of timing, not a fix: say so.
- Keep a log as you go, one line per experiment: what you changed, what you expected, what you saw. Change one thing per run, so each result speaks for one change. The log is the "what you tried" of your answer, and each reading it rules out is named there.
```

### a3 Flaky (insert after)

INSERT AFTER the line starting with: `- Under the number in force it is not flaky yet:`
NEW:
```
- To find the mechanism of a failure that comes and goes, a test's or the product's, list what the runs do not control: state left by earlier checks, the order of events, timing and waits, data that changes, the clock, the stand's load. Take control of one at a time until the failure comes every time or never. The failure is intermittent; its cause is not.
- Look at thresholds and first use: a cache cold on the first run, a limit crossed only after many records, a session that expires after a while, a counter that rolls over.
- Test a suspected race by moving the timing on purpose: a short wait at the suspect spot in a copy of the test (the test in the repository is never changed), checks run in parallel, a slower stand where it is marked safe to break. A failure that comes every time with the wait in one place and never with it in another names the race. A recording of a failing run that can be replayed helps where the project keeps one.
- Size the number of runs to the failure rate: a failure once in twenty runs still passes twenty runs in a row about one time in three, and telling one in a hundred from one in fifty takes about a thousand runs. Say the count and the rate it can rule out; when the runs needed do not fit, say what the runs you made cannot rule out.
```

### a4 Look around, then one bug per root cause

OLD (inside the first bullet): `the same cause elsewhere (another field, form or endpoint with the same rule)`
NEW: `the same cause elsewhere (another field, form or endpoint with the same rule, another product built on the same component)`

INSERT BEFORE the line starting with: `- A neighbour failing by the same cause joins that bug;`
NEW:
```
- Look for a worse consequence before you settle on the one you saw: follow the failure a step further, with more data, into a flow that depends on it, and see whether a person loses data, money or access or is blocked. A failure that looks minor is often the edge of a serious one. Each consequence is judged against the requirements and the other named sources like the first; the worst you showed, and how, goes with the bug.
- Show it with ordinary values too: a failure shown only with an extreme value (the longest name, the largest amount) is easy to put off, and the most ordinary values that still fail make it believable. Give both.
```

### a5 Examples

INSERT BEFORE the line `A flaky case:` (the blank line before that line stays; NEW ends with a blank line):
```
Narrowing a failure down (a booking at 99.99 with a discount code of 10%; the requirement: prices are rounded down to whole cents; payment shows 90.00 where 89.99 is due):

- First bad step: reading the state after each step, the cart holds the right price, the discount step stores 89.991, and payment only shows it rounded up. The cause is looked for at the discount step, not at payment.
- Worse and ordinary: followed one step further, the payment provider refuses the odd amount and the booking stays locked, so the person cannot book at all: the worst effect shown. It was first seen on the largest price the form takes, 99999.99; the ordinary 99.99 fails the same way, and the bug gives both.
- The log: "1. Changed: no discount code. Expected: 99.99 paid. Saw: 99.99 paid. 2. Changed: the code on a price of 50.00 (45.00 exactly). Expected: 45.00 paid. Saw: 45.00 paid. So: only a discount that leaves part of a cent fails."

```

INSERT AFTER the line starting with: `- The booking test failed once in four runs.`
NEW:
```
- Timing: another booking test failed 5 runs of 20. In a copy of the test with a 2-second wait between the save and reading the list, it failed 0 of 20; the same wait before the save changed nothing (5 of 20). The mechanism: reading the list races the save. Whether the list must show the booking at once is for the requirements and the other named sources to say; if it must, this is a product bug, and the repair is never a fixed wait or a retry.
```

## B. The pointing pages (N2)

### b1 manual-pass.md, Craft (whole line replaced)

OLD (whole line): `- Vary the start on odd input: when a field behaves oddly, try the same keys from another start (empty and filled, selected and erased, a previous value) and write each start in the rows.`
NEW: `` - When a field behaves oddly, vary the start before you judge it, as the `red-analysis` page says. ``

### b2 manual-pass.md, Craft (whole line replaced; F2 (a), F3 (a))

OLD (whole line): `- Before you hand a breach on, while the stand is at hand, cut its steps as the bug page says (the fewest that still show it), repeat it once from a clean start, and say the worst effect on a person you saw.`
NEW: `` - Before you hand a breach on, while the stand is at hand, narrow it down as the `red-analysis` page says: cut it, repeat it, say its worst effect. ``

### b3 deep-look.md, Craft (whole line replaced)

OLD (whole line): `- Vary the start on odd input. When a field behaves oddly, repeat the same keys from another start: empty and filled, selected and erased, a previous value, a different stock; write the start in the row.`
NEW: `` - When a field behaves oddly, vary the start before you judge it, as the `red-analysis` page says. ``

### b4 deep-look.md, Craft (inside line; F3 (a))

OLD: `Before you hand a breach on, cut it, repeat it and say its worst effect, by the manual-pass rule.`
NEW: `` Before you hand a breach on, narrow it down as the `red-analysis` page says: cut it, repeat it, say its worst effect. ``

### b5 bug.md, Steps and evidence (whole line replaced; F2 (a))

OLD (whole line): `- Keep the fewest steps that still show it: remove steps one at a time until the bug disappears. Shrink the failing input the same way (a large payload, a file): drop parts while the failure holds, and keep the smallest input that still fails.`
NEW: `` - Keep the fewest steps and the smallest input that still show it, cut down as the `red-analysis` page says. ``

### b6 bug.md, Origin (inside line)

OLD: `for example the same check on a build before the change (the control experiment, red-analysis page)`
NEW: `for example the same check on a build before the change (the control experiment) or the first bad version found by halving the versions, both on the red-analysis page`

Unchanged, answered (siblings):
- test-design "Where bugs hide": the state after an error, the second time, the order, flags and configuration, time, migrations and old data are design places and are not restated; a2's "vary what surrounds the failure" is the follow-up of one failure, with its own examples (persisting settings, data loaded at start, environment).
- red-analysis "Look around": neighbours kept (K5); a4 adds the worse consequence and ordinary values beside it, and one clause to "the same cause elsewhere".
- bug "Manifestations, links, duplicates, look around": unchanged; it records the look, red-analysis says how to look (its pointer stays).
- bug "Verify a filed bug's fix" (a series of greens sized to the rate) and red-analysis Flaky (reruns of the new bytes): the same rule in two uses (a repair and a filed fix), both already pointing to the rate; a3's count bullet is how to size a series, read by both; left as is (S7).
- stand.md, test-code.md "whether it is flaky is decided on the red-analysis page": still true, unchanged.
- deep-look "Take one cell per call ... change one thing": an exploration look's control, not investigation; unchanged, reported as an analog.

## C. Set edits (N4, F1 (a))

### c1 part3, C3-2 `tests` row

OLD `| test-case, test-design, test-code, manual-pass, exploration, automate, questions-to-person, stand |`
NEW `| test-case, test-design, test-code, manual-pass, exploration, red-analysis, automate, questions-to-person, stand |`

### c2 part3, the C3-2 note

OLD `a set naming a page lands with the page or after it.`
NEW `` a set naming a page lands with the page or after it; `red-analysis` in `tests` and in A26's `explore` row, where manual-pass and deep-look point to it for narrowing a failure down: W-509PKP. ``

### c3 part6, A26 craft sets

OLD `` the launch row `explore` (A36) = exploration, deep-look, test-design (W-505PKP); ``
NEW `` the launch row `explore` (A36) = exploration, deep-look, test-design (W-505PKP), red-analysis (W-509PKP); ``

`reds` already holds red-analysis and bug (part3 C3-2 `reds` row): no edit.

### c4 part6, A26 STAGE 5 (critic t-10128PKP F2)

OLD `` with pages red-analysis, bug, exploration, deep-look; and its `explore` launch with pages exploration, deep-look and the axes) ``
NEW `` with the pages of its craft set above; and its `explore` launch with the pages of the `explore` row above and the axes) ``

## E. Acceptance keys (witness, N3)

`must_contain`: lowercase substring of the lowercased file. `must_not_contain`: exact case-sensitive substring absent. `absent_re`: Python regex, no match. `headings_in_order`: the lines starting with `#` in order, equal to the list. `global_counts`: lines matching, case-insensitive (`grep -ci`), per file of factory/craft/*.md; `others` = every other file there.

```json
{
 "factory/craft/red-analysis.md": {
  "headings_in_order": [
   "# Red analysis",
   "## Outcome",
   "## Craft",
   "### What is a place to answer",
   "### Read the red, then the truth",
   "### The control experiment",
   "### Independent and dependent checks inside one red",
   "### Root cause and the evidence that tells readings apart",
   "### Flaky",
   "### After a red: the test and its expectation",
   "### Look around, then one bug per root cause",
   "### Cases found missing",
   "### When the budget runs out",
   "## How checked",
   "## Examples"
  ],
  "must_contain": [
   "the ways to narrow a failure down on this page serve every failure you meet",
   "cut its steps, repeat it once from a clean start and say the worst effect on a person you saw",
   "vary the start: change one thing in the start state",
   "the data loaded at start is the one most often forgotten",
   "find the first step where the state goes wrong",
   "already breaks what the requirements and the other named sources expect",
   "remove half at a time, not one by one",
   "has not reproduced the failure",
   "for example git bisect",
   "a version you cannot test is marked and skipped",
   "watch for the probe changing the result",
   "what you changed, what you expected, what you saw",
   "the failure is intermittent; its cause is not",
   "thresholds and first use",
   "a short wait at the suspect spot in a copy of the test",
   "marked safe to break",
   "size the number of runs to the failure rate",
   "look for a worse consequence",
   "show it with ordinary values too",
   "another product built on the same component",
   "narrowing a failure down (a booking at 99.99 with a discount code of 10%",
   "- timing: another booking test failed 5 runs of 20"
  ],
  "must_not_contain": [
   "and run again on the stand; the result that differs is the evidence",
   "the previous value, stock)"
  ],
  "absent_re": [
   "\\b(W|L|D|FR|FO|FH|AR)-[0-9]+",
   "forge/",
   "[^\\x00-\\x7f]",
   "\\r"
  ]
 },
 "factory/craft/manual-pass.md": {
  "must_contain": [
   "vary the start before you judge it, as the `red-analysis` page says.",
   "narrow it down as the `red-analysis` page says: cut it, repeat it, say its worst effect.",
   "type as a person types"
  ],
  "must_not_contain": [
   "Vary the start on odd input",
   "selected and erased",
   "as the bug page says"
  ],
  "absent_re": ["[^\\x00-\\x7f]", "\\r"]
 },
 "factory/craft/deep-look.md": {
  "must_contain": [
   "vary the start before you judge it, as the `red-analysis` page says.",
   "narrow it down as the `red-analysis` page says: cut it, repeat it, say its worst effect.",
   "by the manual-pass rule on what a person must perceive"
  ],
  "must_not_contain": [
   "Vary the start on odd input",
   "selected and erased",
   "say its worst effect, by the manual-pass rule"
  ],
  "absent_re": ["[^\\x00-\\x7f]", "\\r"]
 },
 "factory/craft/bug.md": {
  "must_contain": [
   "cut down as the `red-analysis` page says.",
   "the first bad version found by halving the versions, both on the red-analysis page",
   "which reds make one bug is decided on the red-analysis page"
  ],
  "must_not_contain": [
   "remove steps one at a time",
   "Shrink the failing input the same way"
  ],
  "absent_re": ["[^\\x00-\\x7f]", "\\r"]
 },
 "factory/data/craft-pages.yaml": {
  "unchanged": true
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "must_contain": [
   "| test-case, test-design, test-code, manual-pass, exploration, red-analysis, automate, questions-to-person, stand |",
   "`red-analysis` in `tests` and in a26's `explore` row"
  ],
  "must_not_contain": [
   "test-code, manual-pass, exploration, automate,"
  ]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part6.md": {
  "must_contain": [
   "= exploration, deep-look, test-design (w-505pkp), red-analysis (w-509pkp);",
   "launch with the pages of the `explore` row above"
  ],
  "must_not_contain": [
   "test-design (W-505PKP); `tests`"
  ]
 },
 "global_counts": {
  "selected or erased|selected and erased": {"red-analysis.md": 1, "others": 0},
  "another start": {"others": 0, "red-analysis.md": 0},
  "vary the start": {"red-analysis.md": 1, "manual-pass.md": 1, "deep-look.md": 1, "others": 0},
  "git bisect": {"red-analysis.md": 1, "others": 0},
  "first step where the state goes wrong": {"red-analysis.md": 1, "others": 0},
  "worse consequence": {"red-analysis.md": 1, "others": 0}
 }
}
```

Key notes: `global_counts` keys are regexes for `grep -ciE`. "vary the start" counts definitions on red-analysis and the two pointers; the two pointers carry no start list (`selected ... erased` 0 outside red-analysis). The part6 `must_not_contain` holds only under F1 (a); with F1 (b) or (c) the N4 keys drop.

## Readers (Lead's list from `dispatch.py context --all`, each answered)

- red-analysis.md, manual-pass.md, deep-look.md, bug.md -> factory/data/craft-pages.yaml: no row text changes (ids, file names, titles, `statements`, `critic_criteria` unchanged; F4 (a)); the page file names do not change. Unchanged.
- the same pages -> forge/archive drafts and reviews: history, never edited. Unchanged.
- A26 G3.C line ("the critic criteria of `check-selection` and of the `tests` pages: G3.C's questions about assumptions"): red-analysis (as test-design) is read in `tests` for narrowing a failure down only; its criteria stay `reds` work and its 0 assumption criteria add nothing to G3.C: unchanged (critic t-10128PKP F9).
- Blind spots (critic readers line): Grep `(?i)red-analysis|manual-pass|deep-look|craft/bug` over the repo, kept to READER_ROOTS less RECORDS and less forge/archive: factory/craft/bug.md 2, check-selection.md 1, deep-look.md 3, exploration.md 1, stand.md 1, test-code.md 1, factory/data/craft-pages.yaml 7, forge/BOOT.md 1 (17 hits). Answers: bug.md, deep-look.md change in N2 (B); check-selection ("What a person must read is judged on the manual-pass page") unchanged -- an analog of K1 (F6); exploration (techniques "belong to the `test-design` and `deep-look` pages") unchanged; stand.md, test-code.md (flaky decided on the red-analysis page) unchanged and still true; BOOT.md ("manual-pass evidence" as a code example) unchanged; craft-pages.yaml unchanged. Page names written without backticks: Grep `bug page|manual-pass rule` over factory/craft: red-analysis -> bug 2, test-case 1: after N4 also read in `tests` and `explore`, which hand neither bug nor (in `explore`) test-case; both pointers serve drafting and case work done at `reds`; carried by L-412PKP, manual-pass 1 (b2 removes), deep-look 2 (b4 removes one; the perception one stays: F6). Positive control: the same Grep shape found the known line check-selection.md "manual-pass page".
- part3, part6 (N4 only): Grep `spec-part3|spec-part6` over READER_ROOTS less RECORDS and archive: 5 hits in 3 files (forge/FACTORY.md 1, forge/refs.json 2, forge/worklist-rows.yaml 2): names only, unchanged (FACTORY.md has no craft-set line, measured by the test-design spec's trail; not re-read here). C3-2's builders (`stages.yaml`, `context.py`, unbuilt as that trail says, `estimate, not verified` for today): change in N4 by the table row.

## Forks (questions; the draft follows each recommendation)

- F1 the sets that hand red-analysis (K1). (a) N4: add `red-analysis` to part3 C3-2 `tests` and part6 A26 `explore`, as the owner confirmed for test-design (W-510PKP confirming F6 (a): every set holding a pointing page) [recommended: a path a role needs is given to it]; cost: about +22 KB per `tests` group and per `explore` launch (estimate, section F). (b) no set edit: the pointers in manual-pass and deep-look name a page their `tests` and `explore` readers never get (RULES Contracts). (c) pointers keep the full start list and the cut, repeat and worst-effect sentence inline: two homes back, against W-509PKP.
- F2 bug.md's shrink rule (brief item 3). (a) the how (halving, stop when every part is needed, a changed message is another result) moves to red-analysis a2; bug keeps what a report needs, "the fewest steps and the smallest input", with a pointer (b5) [recommended: one home of investigation, bug stays the report's form]; (b) the rule stays whole on bug, red-analysis a2's cut bullet becomes a pointer to the bug page, and halving is added on bug (bug is read in `reds` only, so the tests walker meets it through red-analysis twice removed); (c) both pages carry it (two homes).
- F3 the duty before a breach is handed on: cut, repeat once from a clean start, look for the worst effect (K3). (a) stated once in red-analysis a1; manual-pass b2 and deep-look b4 point to it [recommended: removes deep-look's pointer to manual-pass, a page `reds` and `explore` do not hand]; (b) stays on manual-pass, only "as the bug page says" turns to red-analysis; deep-look keeps "by the manual-pass rule" (falls under F6).
- F4 Outcome and the craft-pages.yaml row. (a) both unchanged: the techniques are chosen by judgment, never owed by count [recommended]; (b) the row's title becomes "Red analysis: narrow a failure down, root cause, look around, one bug per cause" and gains the criterion "each experiment that narrowed a failure down is in the log: what changed, what was expected, what was seen", and the Outcome gains the same obligation (a new gate item for the G5 critic, judgment class, accepted by the Lead).
- F5 placement on the page (brief item 2). (a) existing sections: Root cause takes vary, surroundings, first step, cut, bisection, probe, log; Flaky takes the intermittent tactics; Look around takes worse and ordinary [recommended: brief "a new section only if no section fits"]; (b) a new section `### Narrow a failure down` after "Read the red, then the truth" holding a2's seven bullets (Root cause keeps its first three).
- F6 the rest of K1's class: pointers to pages a set does not hand, left after this spec -- deep-look "by the manual-pass rule on what a person must perceive" (`reds`, `explore` lack manual-pass), deep-look "the requirements page says where to look" (`tests`, `reds`, `explore` lack requirements), check-selection "judged on the manual-pass page" (`plan` lacks manual-pass). (a) N4 also adds manual-pass to `plan`, `reds`, `explore` and requirements to `tests`, `reds`, `explore` (about +12 to +19 KB per set, estimate); (b) a node of its own that the Lead records with an executor and a witness, deciding per pointer between a set edit and an inline sentence [recommended: not bug investigation, and each pointer is a context-cost choice the owner may weigh]; (c) nothing (RULES Contracts stays broken). Fix the class: (b) is the COORDINATOR exit, never "tell the owner".

## Small choices closed

- S1 OLD form: whole line, inside a line, or insert before/after a line named by its start; each anchor checked unique.
- S2 the log bullet closes Root cause, after the techniques it records.
- S3 record/replay (a3) and a shared component in other products (a4): one clause each (K2).
- S4 the new example keeps the page's booking family; the timing example is "another booking test", apart from the existing flaky case.
- S5 "git bisect" as plain words, no backticks: an example, not a command the page runs.
- S6 Look around's neighbour list kept as is (K5).
- S7 run-count arithmetic, written in words: 0.95^20 = 0.36 ("about one time in three"); one in a hundred against one in fifty, about a thousand runs (recon, stb-tester; designer's normal approximation, 5% two-sided and 80% power, n about 980); the timing example 0.75^20 = 0.003, so 0 of 20 is no chance result.
- S8 pointers name the technique by one word ("vary the start", "narrow it down") and carry no list.

## F. Sizes (measured by the plan critic; the builder reports `wc -c` before and after)

Measured by critic t-10128PKP (`wc -c`, current pages -> spec applied to copies): red-analysis 14324 -> 20411; manual-pass 8884 -> 8740; deep-look 7869 -> 7789; bug 10464 -> 10434. Per set with F1 (a): the `explore` launch's pages 24823 -> 45234 bytes (+82%); the `tests` pages that exist 79797 -> 100208 (+26%); `reds` grows by the page's +6 KB.

## Reading trail

Read whole: the recon t-10124PKP; factory/craft red-analysis, manual-pass, deep-look, bug, test-design; the form spec 20261211-test-design-page-spec.md. Read in part: factory/data/craft-pages.yaml (rows manual-pass to bug); factory/RULES.md Universality; stand.md (safe to break, Grep). Grep: owner-words W-509PKP (kind word, scope factory, "1 а"), W-510PKP ("2 подтверждаю", the test-design rulings); part3 C3-2 rows (`tests`, `reds`) and its note; part6 A26 craft sets (`explore` row); frame spec Variety walk (spec.md, axes 1-13); dispatch.py READER_ROOTS and RECORDS; `(?i)vary the start|another start|...|bug page says|red-analysis page` over factory (positive control: the known deep-look and manual-pass lines hit); `(?i)flaky` in regression, stand, test-code; `(?i)empty and filled|selected and erased` over factory (manual-pass 1, deep-look 1, red-analysis 1 in Look around); page pointers in the four pages; `(?i)red-analysis|manual-pass|deep-look|craft/bug` over the repo (175 files; 17 hits outside records and archive); `spec-part3|spec-part6` outside records (5 in 3 files). Every OLD and anchor: Grep regex with escapes, one hit each (red-analysis 7, manual-pass 2, deep-look 2, bug 2, part3 2, part6 1). Not run: `wc -c`, the witness (no shell).

## Lead's rulings (11.12.2026, before the plan critic)

F1 (a), F2 (a), F3 (a), F4 (a), F5 (a): each recommendation taken; F1 follows the owner's confirmation of the same choice for test-design (W-510PKP). F6 (b): the other pointers to pages a set does not hand are their own node, recorded by the Lead with an executor and a witness, outside this round (pre-existing, not bug investigation, each a context-cost choice).

## Amendments from the plan critic t-10128PKP (applied by the Lead, 11.12.2026)

Verdict fit_with_fixes, 0 blocking (forge/specs/reviews/20261211-bug-investigation-spec-review.md). Findings F1-F9 are applied in the text above: F1 ORDER wording and the Readers line, the three red-analysis pointers (bug 2, test-case 1) and the analogs the critic named (deep-look Outcome to manual-pass, exploration and stand to questions-to-person) join L-412PKP; F2 new edit c4 and its key; F3 key; F4 example arithmetic and log; F5 oracle wording; F6 ruled by the Lead as recommended: stage 4 keeps "say the worst effect you saw", the search for a worse one is the analysis's (fork F3's "look for the worst effect" reads so); F7 duplicate clauses removed; F8 measured sizes, F1 (a) kept at +82% for `explore` (red-analysis is what a walker needs to narrow a failure down before handing it on); F9 Readers line.
