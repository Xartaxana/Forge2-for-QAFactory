# Plan gate: no words registry in the release (t-11499ZSB), critic t-11502ZSB

20261229-no-words-registry-in-the-release-spec.md: blocker -- one M row turns N1's own check red (measured), one edge of N4 has no node that can carry it out, two dated words stand in no node, and five reworded rows say other than their record
failure_class: spec
class completeness: axis 1 of `forge/siblings.md` walked over all 168 general files (ids, and dated words outside the tests), the shipped tests, the `add` files and the three open branches; the misses are F3 and F9

The design stands: one entry in `project_files`, the check turned round, the order N1, N2, N3, N4. All fixes are text.

## Findings

**F1. The moved P1 and P22 lines make `words.py check` red. Blocks.** Section 2, forge/PRINCIPLES.md. A project-page line that opens with `- P1:` is read as a principle (`words.py::P_LINE_RE`). Run on the clone: `red: forge/project/PRINCIPLES.md:8: P1 stands twice, first at forge/PRINCIPLES.md:11`, the same for P22. N1's DoD wants exit 0. Ready text, in place of the third and fourth bullets:

> - Two general lines carry no such tail, they are named here: P1 was reworded by the owner's word W-431HOU of 09.12.2026, P22 by the owner's word W-421HOU of 09.12.2026; for this line it decides, not the old carrier.

With it: no red, and the gate still counts the moved sentences as kept. Add to N1's edges: `no line of the project page opens with "- P<n>:" for a general principle`.

**F2. N4 edge 14 has no owner. Blocks.** The edge says the door of a refused raise "leads to `words.py add`". Measured in a fresh project: `cannot resolve W-226: not in forge/owner-words.yaml nor forge/forge-words.yaml (door: cite a live record of kind word in forge/owner-words.yaml, written by the Lead)`. The door is `RESOLVE_DOOR` in `forge/tools/ratchets.py`, a file of no node; the text before it names a file a stranger does not have. Ready text for N4:

> owns, added: `forge/tools/ratchets.py`, `forge/tests/test_ratchets.py`.
> What, added: `RESOLVE_DOOR` ends `..., written by the Lead: python -B forge/tools/words.py add <file>`; `id_cause` and `NO_RECORD_DOOR` name `forge/forge-words.yaml` only where that file stands.

(`test_ratchets.py` is N2's before; N4 comes after N2.)

**F3. Two dated words are in no table and no node. Blocks.** Both ship.
- `forge/hooks/git/pre-push:417`, "(the owner's word of 01.12.2026)". Add the file to N2's owns and to F2 (a)'s list; new: `a local-false row runs on Actions only: the whole set is not run on a person's machine`.
- `forge/mechanisms.json`, row `forge/tools/retro.py`, origin "the owner's word of 25.11.2026 21:22, plan record, in calibration.md row B9". Section 3 lists only rows with an id. Add: `forge/tools/retro.py | what got in the agents' way was known to the session alone and was lost with it (calibration.md check B9).`

**F4. Rows whose new text is not what the record says.** Compared with `words.py show`; the rows not named here are faithful. (a) to (e) block.

| Row | What is wrong | Ready text |
|---|---|---|
| (a) B9 | "none yet" is false: the project's calibration history lists some twenty classes over three readings | `a store tool's form refusal named one error per call, found in three retro files; P11 of forge/PRINCIPLES.md asks for the measure` |
| (b) critic Q6 and Q7 | P10 and P12 speak of similar places and friction, not of code quality; Q7 loses its ground | `(Q6, by P10 and P12) and CODE QUALITY (Q7), so that the code stays tidy;` |
| (c) `code has none` | a decision now reads as a fact, and a later Lead may add a ceiling. W-371: the limit only hinders; W-389: a count of lines says nothing | `(code has none and gets none: a count of lines says nothing of the use, and a ceiling on it only hinders)` |
| (d) other-vendor, Budget | W-798CWD speaks of her own plan; "a Codex plan's limits are small" claims it of everyone's | `those limits are the owner's to spend, and the project's exam` |
| (e) B1 | keeps only the cost; W-102 is about not explaining the same thing twice | `none yet; kept because the page is read at every start: a line too many costs every session, a line too few makes the owner explain the same thing again` |
| (f) CLAUDE.md, journal | P1 does not say a write is never refused (other writes are); the old rule was "a warning, never a refusal" (FR-64) | `(an Edit/Write of a journal may draw a warning, never a refusal: code reports, the agent decides (P1); no hook warns of it yet:` |
| (g) CLAUDE.md, one message | the reason on record is saving tokens (W-7) | `in the Lead alike, since fewer turns spend fewer tokens (detector:` |
| (h) STAND-IN | a reason nobody gave; the rule explains itself | `STAND-IN: a model` (verdict S) |
| (i) Fix the class | a reason nobody gave; W-94 says only that putting off is the rare case, which the line already says | `never a way to put off a rule fix;` (verdict S) |
| (j) PR1 | "only the owner can say that one is wrong" is in none of the four words | `... Owner's words and questions) by an importance the owner judges` |
| (k) other-vendor, the head | "sees what ours misses" is more than one sample showed; "at a price" is not in W-853YTF | `A critic of another vendor can name what ours misses, and it is planned on large pieces` |
| (l) session-retro, Goal | the goal is wider than P11 (rules, specs, the product) | `Goal: find` (verdict S) |
| (m) product-docs, the head | true to W-849DJU, hard to read | `A description goes stale with the next change unless that change updates it.` |
| (n) `agents set priorities, by importance` | faithful to W-575MQX, but words are added | verdict R, not S |

R1, K17 and K21 also say `none yet`. The three reading reports name no caught case for them, so it may stand; the sentence "The new cells keep to them" may not, since most new cells give a reason, not the rule that relies on the check. Ready text: `The new cells say "none yet" and the reason; B9 names a caught case.`

**F5. The gate column is right but for K21. Fix before the build.** All page rows were applied and committed in a clone: 37 uncovered sentences. Every `line` row is among them, no `--` or `kept` row is. K21's old cell spans two sentences (split at `;`) and needs two lines; one line left the second red. `K21 | ... | R, two lines`. The other multi-row cells: PR1's rows are two sentences, one line each; R1's two rows are one sentence, so one line covers both.

**F6. The page line N1 writes claims a tool that does not hold it yet. Fix before the build.** Until N4 `words.py check` allows such ids, and it never looks for a dated word. Ready ending: `(tool: words.py check at the home, for the id, once N4 of 20261229-no-words-registry-in-the-release-spec.md has landed; the dated word: discipline, no detector)`.

**F7. Nobody closes the gap before N4. Fix before the build.** N3's last search covers its own files only, while t-11497ZSB also changes `project.py` and brings `spend.py`, `spend.html` and `spend-texts.json`. No id in them today; the branch is open. Ready DoD line for N3: `the same git grep over every general file outside forge/tests prints lines of forge/tools/words.py alone; another file's id is fixed here, its owns widened by the Lead`.

**F8. Git that lists nothing passes. Fix before the build.** `ratchets.tracked` returns `[]`, not `None`, in a repository with nothing added (run), so the check would print `general files: 0 citations`, green. Ready text for section 5: `check prints "general files: <n> read, <m> citations"; at the home 0 read is "cannot judge", exit 2.`

**F9. Smaller points, same round.**
- Section 4, one-digit citations: `test_rule_cuts.py`, "K33 (D-5.1 ONE READER, D-15 on F6)", is missing (N2); the check will see D-15 there and not D-5.
- Section 7: "about 75 live words" is 90 (`words.py` readers over the file: 90 `word` records, none superseded, 114 records in all). Remove the `estimate` line of section 13.
- N1 edge 9: `principle_cites` does not walk `forge/calibration.md` or the skills. Add: `there P11 is looked up by hand`.
- N4, build: the worlds of `test_forge_build.py` hold no registry. Add: `a registry absent at the commit is read as empty, an unreadable one is exit 2`.
- Section 2, traps: the origin line `"Asked by the owner"` of other-vendor exists and is rekeyed; product-docs has none, a new one is written.

## Seam and class notes

- **Edge 5.** A made-up id on a page of a project of others: judged as today, untouched. A one-digit record in a test: green, said by the spec, today's cases listed (plus F9). An id brought by `add`: only the build sees it; the three `add` sources hold none today. Git listing nothing: F8.
- **Edge 6, walked end to end** on a build with the registry kept out. Install: 176 of 176 files. A raise citing W-226 is red. `words.py add` with a JSON record gives `W-1VHM`, and a raise citing it is green. The person says yes in chat, the Lead writes the record; the door does not say how (F2).
- **Any id left outside the tests breaks a stranger's project**: with the ids still in code and data, the new project's `words.py check` was red on them. N2, N3 and the build's refusal are therefore not optional.
- **Edge 8.** Nothing in code resolves the moved texts by heading. P3, P18, P24 and other lines of the project page carry such tails, so the second reading line belongs there.
- **Edge 9.** Owns of N1 and N2 are disjoint; shared files of N1, N3, N4, N5 are in sequence. No node leaves main red but N1 by F1. Every shipped test file holding a real id of two or more digits has a node.
- **Edge 10, what may go out later.** Needed before 1.0.0: N1, N2 and N3 outside the tests, N4's `project_files` entry, both checks, the docs. Can wait: the ids in the tests (14 test files of N2 and N3 hold a real id of two or more digits; no check in a project reads them) and the removal of `VERBATIM`, which can join N5. Point 2 of the ruling covers tests, so putting them off is the Architect's to allow. Proposed, not decided.

## Questions

- Q1 fit to the ruling: fit_with_fixes -- points 1, 2, 4, 5 are carried out; point 3 by F3, F4
- Q2 silent points: fit_with_fixes -- F8, F9 (registry absent at the build)
- Q3 seams: fit -- disjoint or in sequence
- Q4 class: fit_with_fixes -- F3, F9
- Q5 tests: not judged -- the count of the tests is a non-goal of this dispatch; the spec gives no test-line estimate
- Q6 duplication: fit -- `general_cites` is changed, not doubled; the build uses the same function
- Q7 code quality: n/a -- no code yet
- Q8 CRLF: n/a -- no product diff
- Q9 ratchets: fit -- no ceiling is raised; COORDINATOR.md and CLAUDE.md shrink
- Q10 VARIETY: fit -- an id in an unnamed file kind is red with a door; the frame's one-reader rule is kept
- Q11 judgment in code: fit -- code judges the form of an id; the meaning is this review's
- Q12 one road: fit -- no language, project or case enters a shared mechanism
- otherwise: a new data file holding `W-12` -> red by form, with its door; a test holding `W-401KQZ` -> green, and no later record can take it (ids are issued upward and are past 900)
- readers: fit -- the Lead's list names 18 for the registry, all answered in section 10; `ratchets.py` is the missing one (F2)
- forks: F1 to F4 consistent with the evidence

probe: none -- a plan gate, no new behaviour
replacement texts: F1, F4 (a) to (m) re-read in place and run in the clone (words check green, 37 sentences for the gate, none new); F2, F3, F5 to F9 re-read, not run; not re-read: none

## Trail

- Read: the spec whole; the Architect's "Corrections"; `rule_cuts.py` to `release_cuts`; `ties.py` from `general_files`; parts of `words.py`, `ratchets.py`, `forge_build.py`, `start_project.py`; `mechanisms.json` rows with ids; the rule lines behind every R and P row; calibration history (B9 classes) and the lines of the three reading reports naming these rows.
- Records shown: 41 ids, every id of an R, P or M row included. The dated words have no record of their own; compared with FR-64, FR-1056, FO-53, FS-171, W-7 and W-94.
- Base: clone of aea78ef8, scratchpad `t-11502ZSB-1`. The main checkout moved to 01f139289 (records only) meanwhile.
- 50 page ids in 13 files, equal to the spec; 183 outside the tests without the registry. Built with the page rows applied: 133.
- `rule_cuts.py --base`: `cuts: 37 fragments, 0 ids gone, 0 covered`; with five lines: `5 covered`.
- Last run, ready texts in: `words.py check` rc 0, `37 principle citations`; `rule_cuts.py`: `37 fragments, 0 ids gone, 4 covered` (the fifth line named the text F4 (c) replaces).
- `test_rule_cuts.py` in the clone took over 120 s and ended in the background: `91 passed in 119.39s (0:01:59)`; nothing here rests on it.
- One slip: I ran `git fetch origin` in the main checkout, which updates remote refs, though the dispatch says to change no git state. No branch, index or file was touched.
