t-11444ZSB: blocker -- the design holds, but two sentences (1, 2) contradict its own table; the ready texts below close them
failure_class: spec

A model written from the text ran over the table and 3,000 random pages. With the texts below every hook row comes out as written and every property of the dispatch holds.

## Edges

1 rows from the steps: blocker -- H5 (2); order in H1 (5)
2 open or disagreeing: blocker -- 1, 2, 5
3 two hooks, two places, twice: fit_with_fixes -- 2
4 rights: fit_with_fixes -- 3, 4
5 --keep-mine: blocker -- 1; else always joined, a second run changed no byte
6 first meeting: fit -- 1,000 pages, nothing lost, moved or unnamed
7 write: blocker -- 1; also 5, 6
8 the stop read by a person: fit_with_fixes -- 7

## Findings

**1. Blocks. Step 5, "Where nothing comes, the project's bytes are returned".** Base `Bash[a b]`, project `Bash[a b own]`, release `Bash[a]`: nothing comes, b goes. The old bytes return, step 6 says `Cannot`, `--keep-mine` too: 217 of 3,000 pages. Wanted: `Bash[a own]`.
Text: `Where nothing comes and nothing goes, the project's bytes are returned.` The same words in W2.

**2. Blocks. Step 3, "took out" is undefined.** If a moved hook counts as taken out of its old place, H5 stops, against its row. If not, base `Bash[a] Edit[a]`, project `Bash[a]`, release `Bash[a] Edit[a2]` brings back what the project deleted, against H7. The readings differ on 100 of 3,000 pages.
Text for bullets two and three:

> - Another command or timeout: one hook taken out and one added; the file says no more. Taken out: the release has it at fewer places than the delivered text; added: at more; a moved hook is neither. What the release took out **at one place** and what it added there is one change. It is a clash when one of its hooks clashes by rule 2; or the project too took one of those out there, while its page lacks an added one there; or the project took one of those out there and put its own there, while the release added none there.
> - A clash holds the whole change, and every change that shares a hook with it: an old hook never goes while its new wording waits.

The rest are fixed before the builder starts.

**3. Step 2: a refused right returns without a stop.** allow: base `[x]`, project `[ ]`, release `[x2]` gives `[x2]`, only named; H7, K3 and L7 stop there. x2 may be wider.
Text: `a clash when both took out one item and the release added one the project's list lacks; it holds the release's whole change of that list`. K2 to K2c stay; 7 more stops.

**4. "No right comes unseen" is half true.** A ban that leaves `deny` widens the rights unnamed. `comes:` has no maker: `Merged` and `Counts` have no field for it, a page nobody changed never reaches `join`.
"Shown": `A key, a right or a ban that comes or goes is named, "comes: <page>: <line>", "goes: <page>: <line>", on a page nobody changed and on a new page too.`
N2b: `beside hook_lines a function compares the keys and the items of the three lists in before and after of each row of JSON_PAGES`.

**5. Left to the builder.**
- Step 2 reads `hooks` too, where a list is one unit: `The key "hooks" is step 3's alone.`
- H1 fixes the order `a2 t`. Step 5: `What comes stands in the release's order, each object as the release wrote it.`
- `test_json` checks counts nobody defines: `come: for each change outside a clash (one place of hooks, one list of rights) the larger of its two sides, and one for a key or a moved hook; yours: the same of the project; wait: the clashes; what both changed alike: in none.` H1 2, 1, 0; H6 1, 1, 0; H11 0, 0, 1.

**6. Steps 6 and 1.** Rights are not read back: `The new text must hold each hook exactly where step 3 put it, and each key and item as step 2 left it, else Cannot.` A lone surrogate (`"\ud800"`) parses, then the write dies: `UnicodeEncodeError`. Step 1: `and must be writable as UTF-8`.

**7. A sentence of the draft was lost.** After "A way through": `To have your matcher with the release's command (H3 as Edit[a2]), write it, commit, and run with --keep-mine.` "Can run twice" (a): `reworded or moved it`: `Edit[a]` against `Agent[a2]` keeps both.

**8. Rows to add.**

| Id | Base | Project | Release | Outcome |
| --- | --- | --- | --- | --- |
| H18 | Bash[a b] | Bash[a b own] | Bash[a] | Bash[a own] |
| H19 | Bash[a] Edit[a] | Bash[a] | Bash[a] Edit[a2] | stops; keep Bash[a], a2 named |
| H20 | Bash[a] | Edit[a] | Agent[a] Bash[t] | stops; keep Edit[a] Bash[t] |
| H21 | Bash[a b] | Bash[b own] | Bash[b] | stops, though a person sees no clash; keep Bash[b own] |
| K2d | allow [x] | [ ] | [x2] | stops; keep [ ], x2 named |
| K2e | allow [x] | [x1] | [ ] | [x1] |

**9. Cost.** 115 is the draft's sum without rights by item (8) and naming (4), and without `install.py` (10): 137, the phase 852 (estimate).

## False stops

11 of 1,085 hook clashes, for this generator and these texts: both took one hook out alike, and the release added a stranger there (5, H15) or the project's own stands there (6, H21). Accept: the file cannot tell. 17 pages join and run two wordings.

## Worth

Yes: the patch refuses H2 and H6, plain joins, and guesses from clash lines at the spot that failed twice. The structure costs about 110 lines more, gives 20 back in N4, and one function serves both moments and the rights.

## Seam and class notes

class completeness: place, wording, copies, order, removal; keys, three lists; encoding, empty groups; first meeting, second run
Q4: fit_with_fixes -- removal beside addition (1, 4), rights beside hooks (3)
Q6: fit -- `hooks(raw)` replaces `_hooks`; `ratchets.hook_entries` alone judges the shape
Q10 VARIETY, Q12: fit -- the unknown stops; `size_ratchet.py`, `session_start.py` read the same shape
Readers: fit -- of `json_fault`, `_hooks`: `install.py`, `test_page_merge.py`, both in the card
Volume: fit -- tests 846 + 100, code 1,271 + 137 (added `.py` lines; the plan's part an estimate)
`factory/`: not touched
replacement texts: 1 to 8 re-read; not re-read: none. Run in the model: 1, 2, 3, the hook counts, 8; the rest read only
probe: none -- a plan gate, no code

## Spot-checks

- Control: a join broken on purpose is caught, 148 hits in 500 pages.
- H2, H6 refused by the patch: its own test rows; cited, not run.
- The real `settings.json` with tabs and Cyrillic: only the changed hook differs. CR LF, no change: same bytes.

## Trail

Read: the diff of f62676ea7, spec sections 2 to 4, the draft, the fix review, `page_merge.py`, `install.py` (part), both JSON pages, `hook_entries`; ph3 at b1194c22d.
Run: `model.py`, `table.py`, `rand.py`, `more.py`, `last.py` in scratchpad `t-11446ZSB-1`, seeds 0 to 2999.
