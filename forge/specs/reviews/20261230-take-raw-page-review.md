# Review t-11782QAK: `take` reads the raw form of a page (commit cf635495d, L-757EIN)

raw page reader (json_of, raw_page, raw_rows, part_row): fit_with_fixes -- F1: a line of a message that ends in `<` loses its line break with no count
worth and chain: fit_with_fixes -- the order is right; F2: one part of the key never decides
page form: fit -- the same text as before; its own bracket mark is an older defect, F4
tests: fit_with_fixes -- the probes are killed; one row for F1 is missing
commit as a whole: fit_with_fixes -- 0 findings block the merge, F1 to F3 are fixed before it, F4 is a card

class completeness: surface = the marks a page adds to a text, read back. Walked: `<tag>` in both forms, in a cut, `[` at a line's head (F4), `<\n \t \r \u`, a message's own `<\w+>` and `<<\EOF`, U+2028, an indentation, a cut inside an escape and inside an emoji. Neighbours: page_of, chain, rows_of, text_of.

## Findings

**F1. A line break or a tab after `<` is lost, silently (fix before merge, does not block).** `forge/tools/talk_share.py`, `json_of` (line 502). Every `<\word` followed by a space, `/` or `>` is taken for the page's mark. In JSON `<\n`, `<\t`, `<\u001b` are JSON's own escapes.
- Input: a raw event with the text `while x <` + line break + `max_value and y`. Output: `while x <nmax_value and y`; counted nowhere. The same in a cut event. `<` + ESC + `foo ` gives `<u001bfoo `.
- Also `<<\EOF` loses its own backslash. In the page form that cannot be told apart; in JSON it can, since a message's own backslash is doubled there.
- Why it can be told apart: the page does not mark every tag. Over all 4,171 parsed `list_events` answers in this computer's transcripts it marked ten names (`task-notification`, `agent-message`, `system-reminder`, `wake`, `cross-session-message`, `persisted-output`, `local-command-stdout`, `tool_use_error`, `other-session`, `Tick`); about 70,000 other tags stood unmarked. None of the ten begins with b, f, n, r or u, two begin with t.
- How often: 0 of the 14,759 spoken rows of the page form hold such a place. So it is rare; it matters because a taken text is written once.
- What stays: `<` + line break + a name with a hyphen (`max-width `) is still read as a mark, so that an unmeasured host tag such as `<new-...>` is not broken.

Replace in `forge/tools/talk_share.py`
```
# with `<tag>` as `<\tag>` and a line break in it, the closing tag. An event over about 900 characters is `cut`: the head of its JSON text
```
with
```
# with the host's own tags as `<\tag>` and a line break in it, the closing tag. A long event is `cut`: the head of its JSON text, 900 to
# 1,900 characters measured, less on a longer page
```
Replace in `forge/tools/talk_share.py`
```
SPOKEN = {"assistant": "Claude", "user": "message to Claude"}
```
with
```
# there `<\n`, `<\t`, `<\u001b` are the JSON's own: of the ten tags the page marks (4,171 answers, 30.12.2026) two begin with t, none with b f n r u
MARKED = re.compile(r"<\\(?=/?[A-Za-z][\w-]+[\s/>])(?!(?!tool_use_error)[bfnrtu]\w*[\s/>])")
SPOKEN = {"assistant": "Claude", "user": "message to Claude"}
```
Replace in `forge/tools/talk_share.py`
```
    """The value of a JSON text as the page shows it: the backslash of `<\\tag>` is the page's, text_of takes it away."""
    return json.loads(ESCAPED.sub(lambda _: "<" + 2 * "\\", text), strict=False)
```
with
```
    """The value of a JSON text as the page shows it, without the page's backslash in `<\\tag>`; a message's own one is doubled there."""
    return json.loads(MARKED.sub("<", text), strict=False)
```
Replace in `forge/tools/talk_share.py`
```
[json_of(start[1] + '"')]
```
with
```
[json.loads(start[1] + '"', strict=False)]
```
Replace in `forge/tools/talk_share.py`
```
            said = ESCAPED.sub("<", "\n".join(lines)).replace(
```
with
```
            said = "\n".join(lines) if "rows" in page else ESCAPED.sub("<", "\n".join(lines))
            said = said.replace(
```
The rows. The first two change a tag that the page never marks (`<task>`) into one it does; without them that row fails with the new code.

Replace in `forge/tests/test_talk_share.py`
```
[{"text":"long <task>\\nsaid\\u04'}),
```
with
```
[{"text":"long <wake>\\nsaid\\u04'}),
```
Replace in `forge/tests/test_talk_share.py`
```
["long <task>\nsaid\n[start only]",
```
with
```
["long <wake>\nsaid\n[start only]",
```
Replace in `forge/tests/test_talk_share.py`
```
    ([(None, raw("f1", ("assistant", {"cut": '{"message":{"content":[{"caller"
```
with
```
    # a line that ends in `<` is no tag, and `<<\EOF` keeps its own backslash, in a cut text too
    ([(None, raw("f1", ("user", {"message": {"content": "a <\nmost b <<\\EOF c"}}),
                 ("user", {"cut": '{"message":{"content":"a <\\nmost b <<\\\\EOF c'}), more=False))],
     0, "taken: 2 messages", ["a <\nmost b <<\\EOF c", "a <\nmost b <<\\EOF c\n[start only]"]),
    ([(None, raw("f1", ("assistant", {"cut": '{"message":{"content":[{"caller"
```

**F2. A dead part of the key (code quality, fix before merge, does not block).** `worth` (line 613). `whole and link is not None` is the same for every answer of one call: `chain` has already dropped the answers with no body when `link` is set, and with `link` None it is always False. A reader looks for a case it decides, and there is none.

Replace in `forge/tools/talk_share.py`
```
    whole = page["body"] is not None
    return whole and link is not None, -page.get("raw", 0) if link else 0, page["when"], whole
```
with
```
    return -page.get("raw", 0) if link else 0, page["when"], page["body"] is not None
```

**F3. Two sentences claim more than was measured (fix before merge, does not block).** The comment over `RAW` says that the page writes `<tag>` as `<\tag>`; it does so for the host's own tags only. It also says "about 900 characters"; the cut heads measured are 932 to 969 characters at limit 100 and 1,846 to 1,876 at limit 49. Both are corrected by the first replacement of F1.

**F4. A sibling on the same surface, older than this commit (a card; does not block).** `text_of`, page form: at the head of a line the page also marks a bracket, `[\Subagent` and `[\harness` for `[Subagent` and `[harness` (2,576 lines in the answers here, no other word). Nothing takes that backslash away. Proof that it is the page's: one event read in both forms differs in that one sign (2,632 characters against 2,631). The chain of the session that waits for this fix holds it in 481 lines, and the texts already taken are likely to hold it too (estimate, not verified). The dispatch asks that the page form give the same text as before, so it is no fix of this round. It also makes the commit's sentence "both roads give the same rows" untrue by that sign. Proposed node, owner the Lead, id from the registry, to be decided BEFORE this session is taken, since a taken text is written once:
```
talk_share.py take keeps the page's own backslash in `[\Subagent` and `[\harness` at the head of a line (page form; 2,576 lines measured 30.12.2026). Wanted: text_of takes it away for these two words only, since `[\w` at a line's head can be a message's own; say what becomes of the texts already taken.
```

replacement texts: F1, F2, F3, F4 re-read; not re-read: none. F1 to F3 were run in memory over the committed file, not in the tree. Inputs: a whole and a cut event, each with `<` + line break, tab, CR and ESC, a host tag, `tool_use_error`, `<\w+>`, `<<\EOF`, `C:\new\tab`, quotes; the 8 real raw answers (same text before and after); the real chain of 1,037 pages (same text before and after).

## Seam and class notes
- Fit to the spec (Q1): fit. A page that is not whole JSON, has no `has_more`, or has more with no `first_id` is a missing page. No unknown becomes a pass.
- Silent points (Q2): fit. In the page form the heads `Claude, start only` and `message to Claude, start only` were refused and are now kept with `[start only]`. The commit does not name this. No such head stands in the session's pages, and the way it goes is safe.
- Seams (Q3): fit. Additive; `page_of` keeps its order for the page form.
- Class (Q4): F1 and F4.
- Order of `worth`: right. The latest page is the last asked for, as before. Below it the page form wins, then the raw page with fewer events; the data bear that out (heads of about 970 characters at limit 100, about 1,875 at 49, no cut at 16 and less). Case walked: a long raw page has a whole chain below it, a later short one has none. `take` then names a missing page although a whole chain exists. That is loud, and the other choice would keep cut messages for good; no fix asked.
- Counts: all 20 cut events not read in the raw answers at limits 49 and 100 are tool calls or tool outputs, none is a spoken message. So a number there does not by itself mean that speech was lost.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `list_events`, `page_of`, `pages_of`, `talk_share` over forge/tools; the only other `pages_of` is in diagrams.py, about drawings.
- CODE QUALITY (Q7): F2, F3. No new function over 60 lines or 3 levels.
- Hygiene (Q8): fit. The file has no CR in the commit; the tree is clean.
- Ratchets (Q9): the commit raises no row. `mechanisms.json` says about 660 lines; 664 nonblank lines counted.
- Architecture (Q10): no factory file, no AR-n touched. VARIETY: fit, an unknown event is counted and the take goes on.
- Role judgment in code (Q11): none; the code reads data only.
- One road (Q12): fit; one reader, `page_of`, for both forms. Factory node: n/a, no file of factory/.
- otherwise: event of an unknown kind -> counted; unknown part (`image`) -> counted; unknown key before `message` in a cut event -> counted; unknown stamp -> missing page; text after the closing tag -> missing page.
- docs: `docs: none` holds; no page of forge/docs names `take` or `list_events`.

## Tests (Q5)
Would the check have shown the claimed effect failing? Yes for the link, the cut mark, the order and the missing page. No for F1: the rows hold no `<` before a line break. Expected values come from the spec section and the measured shape. The helper `raw` marks every tag, wider than the page does; this hid nothing except the `<task>` row above. No duplicate row, no row to cut.

Probes, `mutate_once.py --root`, test `test_take_reads_a_raw_page`, control 14 passed each time:
- `-page.get("raw", 0) if link else 0` -> `0 if link else 0`: outcome: killed (2 rows)
- `SPOKEN[who] + ", start only"` -> `SPOKEN[who]`: outcome: killed (1 row)
- the check of `first_id` dropped: outcome: killed (1 row)

## Spot-checks
- "All 8 are parsed": holds. Events 28, 6, 3, 2, 2, 1, 39, 39.
- "1037 pages, one of them raw, with one tool call": holds; 1,972 messages.
- "29 passed": holds, 21 s.
- No loss inside a raw page: `first_id` and `last_id` are often not among its events, so the page leaves some out. Checked against the page form for the inner minutes of the page of 39 events: messages 2 and 2, Claude 1 and 1, calls and outputs 24 against 25 in the raw page (13 read, 12 cut and counted). The one more is most likely the event that only the raw form shows (estimate, not verified). The shorter raw pages lie in too few minutes for this check.
- Texts that stand in both forms are equal, or the raw one is a head of the other, but for the sign of F4.
- An emoji cut in half does not stop the write: `write_atomic` puts `?` there.

## Trail
Read: talk_share.py 1-110 and 470-776, test_talk_share.py 290-450, the spec's last section, memory.py (HOST_TEXT, obj, write_atomic, blocks_in), mutate_once.py.
- control, tool as committed: `29 passed, 82 deselected in 21.28s`
- the rows above, tool as committed: `1 failed, 14 passed`: the new row, on its text, not on an import
- the rows above, with the replacements: `30 passed, 82 deselected in 20.86s`
- `git status --porcelain` after the probes: empty, HEAD cf635495d
- Not seen: a CI run. The branch w/raw-page-20261230 has no pull request, so the ratchets have not run on it; the Lead opens a draft one before accepting.
- Not run: `take`, `send`, `find`, `missing`.

## Re-review of the fixes (b05835b75 over cf635495d)
re-review: fit_with_fixes -- 0 block; F1 to F3 are the reviewed texts word for word, nothing else moved but F4; F4 misses the indented mark (F5)

**F5 (fix before merge, does not block; the cause is my F4 text, which said "at the head of a line" for both words).** `BRACKET` in `forge/tools/talk_share.py`. Counted anew over 4,162 page answers: `[\Subagent` stands at the head in all 2,551 lines, 1,881 of them spoken; `[\harness` or `[\Harness` stands two spaces in, in all 25, 7 of them spoken. So the branch `harness` never fires and the 7 keep the page's backslash.
Replace in `forge/tools/talk_share.py`
```
BRACKET = re.compile(r"^\[\\(?=(?:Subagent|harness)\b)", re.M)  # so is `[Subagent` at the head of a line: these two words alone (2,576 lines)
```
with
```
BRACKET = re.compile(r"^([ \t]*\[)\\(?=(?:Subagent|[Hh]arness)\b)", re.M)  # so is `[Subagent` that begins a line, `[harness` after an indent
```
Replace `BRACKET.sub("[", ` in `forge/tools/talk_share.py` with `BRACKET.sub(r"\1", `. In `forge/tests/test_talk_share.py` replace `[\\Subagent", "[\\w]"),` with `[\\Subagent", "  [\\harness x]", "[\\w]"),` and `[\\Subagent\n[\\w]"` with `[\\Subagent\n  [harness x]\n[\\w]"`.

- A message's own backslash: kept for every other word (`[\n`, `[\s`, `[\x`, `[\w` stand in spoken rows). Only an own `[\Subagent` that begins a line would lose it; the page form cannot tell the two apart.
- Order: right. ESCAPED touches only `<\`, BRACKET only `[\`, so either may go first. Both run before CR becomes a line break; no mark stands after a lone CR (0 marks inside a line). A raw page skips both, rightly: inside its JSON the bracket is not marked.
- Tests: `30 passed, 82 deselected in 21.38s`. Probe, BRACKET dropped, `test_which_rows_are_kept`: outcome: killed. Tree clean after it. 670 nonblank lines, as `mechanisms.json` says.
- The waiting session (1,037 pages, 1,972 messages): 2 marks are left now, 0 with F5; no `<\tag>` mark is left either way. So F5 goes in before that session is taken.
- replacement texts: F5 re-read, not re-read: none; run in memory: `30 passed`, and the new test line is red on the committed tool.
