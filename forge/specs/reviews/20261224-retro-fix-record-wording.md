# Review: session-retro, the record ending of a fix item (L-106)

task: t-10959HJZ; reviewed: commit fd6515d1, `.claude/skills/session-retro/SKILL.md` only

## Verdict

overall: blocker -- F1 and F2 each let a point that nobody carries read as carried; the idea (link only, open nothing) is right and stays
failure_class: capability

edge 1 (an item with neither ending): fit_with_fixes -- the Detector line covers a forgotten ending, but an item already fixed in the session has no true ending (F3)
edge 2 (step 5, No tails): fit -- linking opens nothing, so step 5 holds; `-> no record` is a line in the retro file, not a parked record, so No tails holds
edge 3 (the search command): blocker -- it runs, but the page does not say what to do with many hits, and one missed word becomes a false `no record` (F2)
edge 4 (Weekly reduction): blocker -- items ending `-> L-<n>` are taken out of the reduction, those with a done or dropped record included (F1)
edge 5 (the question of L-106): fit_with_fixes -- the answer can be derived but is not said in one plain clause (F4)
edge 6 (duplicates): fit_with_fixes -- the tail of the step 2 bullet repeats the Weekly reduction's own line (F4)
one road: fit -- no language, project or case is named; the search advice in F2 is needed because step 3 allows entries in two languages
factory node: fit -- not applicable, a forge skill page, nothing under `factory/`
otherwise: blocker -- cases tried: record state (`dropped`, `held`: no ending, F1/F2), search result (many hits, a wrong-language word: F2), fix already made (F3), fix place `nothing` in the chat list (F5)
VARIETY: fit -- an unknown value stops no stage
tests: fit -- a rule text, no new behaviour, no test owed
DUPLICATION AND CONSISTENCY: fit_with_fixes -- F4; otherwise none found: grepped `Fix:|worklist|L-<n>` over `.claude/skills` and `retro|No tails|worklist` over `forge/COORDINATOR.md`
CODE QUALITY: fit -- none found: no code in the commit's skill diff

## Findings

F1. SKILL.md:48, blocks. "An item ending `-> L-<n>` already names the node of its class; the items ending `-> no record` are the ones the reduction decides."
- Input: the point happens again after its record was closed, so the item ends `-> L-88, done`. Wrong output: the reader takes the class as settled and skips it, although the repeat shows the fix did not hold. The same happens with a `dropped` record, where nobody is fixing anything.
- It also contradicts the sentence before it (a line per class) and line 49 (each new entry raises the class's count): an item that is skipped is not counted. The `B9 classes` list does count classes that have a record, e.g. "already fixing: L-88".
- It contradicts line 57 too, where the reduction "reads every item".
- Replacement: "The ending is a pointer, not a decision: every item is read and counted in its class, whatever its ending. A record that is `open`, `in_work` or `held` gives `already fixing: L-<n>`. A `done` record settles the class only if the item happened before that fix; if it happened after, the fix did not hold and the class is decided again. A `dropped` record or `-> no record` means nobody is fixing it: the class is decided here."

F2. SKILL.md:20, blocks. "found by `... --grep <a word of the item>` ..., or with `-> no record` when none carries it."
- The command runs as written. `--grep` matches one literal piece of text, ignoring case, anywhere in the whole record. One word gives too much or too little: `ratchet` 23 records, `crap` 15, `ratchet complexity` 0.
- Entries are often in Russian while most record texts are English. The Russian word for "complexity" finds 1 record and the word for "threshold" finds 4. A writer who tries one word and gets nothing writes `-> no record` for a point that has one.
- With many hits, a weaker model takes the first line that shares the word, and a wrong link hides the point.
- Only `done` has a written form, yet the list also prints `dropped` (56 records) and `held`. A dropped record written as a bare `-> L-<n>` reads as being worked on.
- Replacement: the first two bullets under F3, which replace the whole of line 20.

F3. SKILL.md:20, fix before merge. An item the session has already fixed (step 5's exception, or a fix made in the same round) with no record must end `-> no record`, which then says it waits for a decision. The page needs a third ending. Replacement for line 20, covering F2, F3 and F4:

> - An item whose fix belongs to code, rule text, a spec or a tool ends with one of three: `-> L-<n>, <state>` when a work-list record asks for the same fix (the state as the list prints it: open, in_work, held, done, dropped; several such records are all named); `-> fixed: <commit>` when this session already fixed it and no record carries it; `-> no record` when neither is true.
> - Search with `python -B forge/tools/worklist.py list --all --grep <text>`. It finds one exact piece of text, so try at least two different words, in English as well as in the entry's language, before writing `-> no record`. When it prints many records, use a rarer word and read the texts: a record that only shares the word is not a match.
> - The ending only links. A retro point does not become a task by being written here; the weekly reduction decides that (step 5). (case: L-106, the owner's question of 02.12.2026)

F4. SKILL.md:20, fix before merge. "waits for the weekly reduction, which gives its class a `fix:`, `already fixing:` or `not fixing:` line" repeats line 48, and the owner's question is answered only by inference. The third bullet above says it once and plainly.

F5. SKILL.md:30, fix before merge. The chat list asks for a record on each item, but step 2 gives an ending only to items with a fix place. An important point whose fix place is `nothing` (common in real entries) would be told to the owner as `no record`, as if something were owed. Replacement for the changed part: "each item one line with its number, where the fix belongs and, when it has one, its step 2 ending --".

F6. SKILL.md:57, fix before merge. "An item with a fix place" can be read to include the place `nothing`. Replacement: "An item whose fix place is not `nothing` and that has no `->` ending shows at the weekly reduction, which reads every item (discipline; no code check)." This is true only once F1 is applied.

## Seam and class notes

class completeness: axes walked: every record state (open, in_work, held, done, dropped), search result (none, one, many, wrong language), fix place (each value and `nothing`), fix already made; neighbours walked: steps 4 and 5, Weekly reduction, Detector, row B9 of forge/calibration.md, the "Before `session_end`" line of forge/COORDINATOR.md.

- `session-handoff` prints the step 4 list by reference, so it needs no change. `evidence` writes no items with a fix place. No sibling needs an edit.
- forge/calibration.md B9 and forge/COORDINATOR.md stay true with the replacements; neither needs an edit.
- Architecture: no AR-n invariant is touched by the skill text, and the commit names none.

## Spot-checks

- "The entry opens no record (step 5)": step 5 says "Do not open findings or nodes"; consistent.
- L-106 is open and asks what the case note says. Its smallest fix also allowed "or with the row it opens"; leaving that out is right, because step 5 forbids it.
- "a record already done": `list --all` does print done and dropped records, so the command can show them.
- No existing entry under `logs/retro` uses a `->` record ending (grep `-> (L-|no record)`: 0 hits; control: the same files hold fix-place lines), so no old entry breaks.

probe: none -- a rule text, no new behaviour

## Trail

- Read whole: `.claude/skills/session-retro/SKILL.md` and its diff against origin/main. In part: forge/COORDINATOR.md (lines matching retro, No tails, work list), forge/calibration.md (row B9 and the `B9 classes` list), `session-handoff` and `evidence` (matching lines), the retro entry 5666bce8 (last 40 lines), `worklist.py` `cmd_list` and `cmd_repeat`.
- Run: `worklist.py list --all --grep` with L-106, retro, RETRO, "retro point", crap, ratchet, "ratchet complexity", two Russian words, and a nonsense word (0 lines); `retro.py sum --since 2026-12-22` (prints counts, not items, so the reduction reads the files).
- States over the whole list: 466 done, 104 open, 56 dropped, 2 in_work, 1 held.
- Not checked: CI for this branch.
