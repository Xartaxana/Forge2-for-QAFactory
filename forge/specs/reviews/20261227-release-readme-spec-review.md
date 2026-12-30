# Review of the release README spec, node N5 (t-11184JZI, plan gate, commit 9d979c47)

spec 20261227-release-readme-spec.md: blocker -- one sentence for readers contradicts its own carriers (F1); the publishing steps as written can announce a change the package does not hold (F2) and put dead links on the release page (F3). failure_class: spec. The design (one builder, the link model, the homes of the facts) holds; all fixes are text or one pattern.

## Findings

**F1. Section 4, the overview's paragraph; blocks.** "In our measured runs a request cost from about 3 to about 40 times the tokens' price of one agent".
- The upper end holds: 32, 38 and 42 (`release-walk/result.md`; 28 for the first without the onboarding).
- The lower end does not. The table that gives 2.97 (`20261225-traps-1/README.md`, Cost against the bar) also gives 1.08 and 1.22 for legs C and D, two measured requests that stopped after planning to wait for the person. `road/notes.md`, series r48-r50, gives 2.2 to 2.7, on the hand-run prototype of the stages.
- "so put a small question to your agent" does not follow from the range: the reader is not told that the 40 is a tiny project and the 3 a larger one.
- Fix:

```markdown
It is meant for fairly large projects. In our measured runs the tokens of a finished request cost several times those of one agent given the same request; on a project of 18 lines of code, about 30 to 40 times. For something small, ask your agent directly.
```

Carriers: finished requests with the program 2.97, 3.51 to 4.53 (`story-thin-2`), 3.63 (`story-thin-3`), 4.5 to 6.2 (`two-roads`), 5.48 (`story-thin`); the tiny project 28 to 42. The prototype's 2.2 to 2.7 goes into the carrier line as left out, with the reason. "Fairly large projects": W-696IMT, holds.

**F2. Section 6, step 5; blocks.** The range ends at `origin/main`, but the package was built at step 2 from an earlier commit. A change merged between the two enters "what changed" and is not in the package: the page and the package from two builds, by way of the notes. `changes --since` has the same end by default (`--ref`).
The two lists are also incomplete. A commit that edited its page and carries no `docs:` line is counted good by `changes` and never printed (`miss_of` returns None). Commits in an unmapped folder are printed as a folder and a number, so "read those commits too" names no commit. Run today: 67 commits changed the factory since 056748d1; the step names 5 of them (3 by title, 2 by `miss:`).
- Fix, one list in place of the two commands. `<commit>` is what the release run of step 2 built: `gh run view <id> --json headSha`.
   `git log --no-merges --format='== %h %s%n%b' <built from>..<commit> -- factory forge/factory-build.json | grep -iE '^(==|docs:)'`
   "Every commit that changed the package is a `==` line. Under it stands its `docs:` line; `docs: none -- why` is a change a user does not see. No line under it: read the commit."

**F3. Section 6, steps 5 and 7; blocks.** Step 5 orders note links as `package/docs/<page>.md`; step 7 puts the same text into the GitHub release. That page stands at `/releases/tag/v<version>`, so the link leads to `/releases/tag/package/docs/<page>.md`, which does not exist. (That GitHub leaves relative links of a release text as they are: my knowledge, not measured.) Today's notes hold no link, so nothing shows it.
- Fix, in step 7 after "(from the title to the line `---`)": "with each link `package/docs/...` written as `https://github.com/Xartaxana/AIQAFactory/blob/v<version>/package/docs/...`".

**F4. Sections 3 and 7, the diagram row; fix in the round, not blocking.** "A relative link in a fence, a span or a diagram: resolved and rewritten, or refused" is false for a diagram's own link form. Run: notes with a Mermaid block holding `click A "docs/nowhere.md"` and `click B href "../RULES.md"` were written, exit 0, both lines unchanged. Whether GitHub makes them live is not measured; the four diagrams of today hold none.
- Fix: one more refused alternative in `LINK`: `|\bclick[ \t]+\S+[ \t]+(?:href[ \t]+)?["']`, and a row in test 3. Run on the 14 texts of section 3: 36 links, none refused, as before; prose "Click Install and go" passes.

**F5. Section 4, "Removing the factory"; fix in the round, not blocking.** Every sentence is true (Spot-checks), but two mislead.
- The list of what the folder holds reads as whole and leaves out what a person would miss: the answers (`answer.md`) and evidence saved in the request's record. "What your requests made elsewhere ... stays" gives no warning of it.
- "you placed", "you added": the page itself says "you or your agent". A person whose agent did it does not find themselves in the text.
- Fix, the three items:

```markdown
- the folder `.light-factory/` of your project. The answers and evidence saved in the records of your requests go with it; [the overview](../README.md#what-it-stores-in-your-project-and-where) says what else it holds;
- each command file placed outside that folder, such as `.claude/skills/<name>/SKILL.md` for Claude Code;
- each entry line added to the instructions file of your host.
```

**F6. Section 4, the table; not blocking.** One fact of the old README has no row: "You need: git in the project (without it the list of changed files is not shown) and a coding agent" (1.0.0, Install). It has a home: the overview ("That look needs git") and `START.md`. Add the row. The rule "true of the package wherever it lies -> a page" also contradicts the rows "not signed" and "which ones we ran", which go to data; F1 (b) of section 12 gives the real reason: say it in the rule.

**F7. Section 8, test 3; not blocking.** Row `[a](docs/a.md?x)` passes with the code broken: with `%&?` taken out of the pattern, the target is looked up, not found, and refused with the same exit and the same line. Assert the message too: `a link form` for the unknown forms, `holds no` for `package/Docs/a.md`. Test 4 likewise: name the message piece, else a row may be refused for another reason.

**F8. Section 2 and the code, the message `the release holds no <path>`; not blocking.** For `[d](digest.txt)` it says the release holds no `digest.txt`; it does (run). Say `the package holds no`.

**F9. Contradictions left from the draft; not blocking.** Section 14: "by reading, not by a run", "Not measured, no shell: ... the prototype, ... the search of step 5"; sections 3, 6 and 11 say the Lead ran all three. Section 12, F5 (a) "About 185 lines" beside the ruled 135. Drop the old halves.

## Verdict lines

- Q1 fit to the order: fit_with_fixes -- built by the one tool, links become `package/docs/...`, nothing published; "from the `docs:` lines" needs F2.
- Q2 silent points: fit -- refuse, never copy.
- Q3 seams: fit -- waits for N3 and N4; if first, it adds `text_of`, which it needs: with `ratchets.text_file` an absent package is a traceback (run).
- Q4 class completeness: fit_with_fixes -- axis one road, one text and one builder: walked to the notes, the release text (F3), `other-vendor/SKILL.md`, `texts.elsewhere`; link forms walked by fuzz; the diagram form is the leftover (F4).
- Q5 tests: fit_with_fixes -- F7. Volume: the branch adds no code and no test lines over main (numstat); plan's estimate 80 code, 55 tests: carried.
- Q6 DUPLICATION AND CONSISTENCY: none found: grep `\]\(` in the Python and Go files of `forge`, `measure`, `factory`: 0 hits (control `\d{4}` hits); readers, refusals and file sets are reused.
- Q7 CODE QUALITY: fit -- `readme` about 35 lines, nesting 2.
- Q8 CRLF: fit -- CRLF notes give an output with no CR (run).
- Q9 ratchets: fit -- no row raised.
- Q10 architecture, VARIETY: fit -- section 1 answers it; an unknown placeholder, form or version is a refusal with a door for the publisher; no stage of a request is touched.
- Q11 role's judgment in code: fit -- links and shape only.
- Q12 one road: fit -- product name, address and title pattern are data; no exclusion stays.
- factory node: fit -- `project differs`, `free agent` and the harness answer are given; checked with the Codex and Claude Code profiles.
- otherwise: fit_with_fixes -- tried: link form (Mermaid click: F4), scheme `ftp:` refused, placeholder refused, rule as `<hr>` refused, version with a trailing space refused.
- readers: fit -- section 9 answers each; the anchor `#installing-and-updating` exists by pandoc's ids.

## The named edges

- Relative link unresolved: only F4; 28,307 fuzzed outputs prepared, 6,000 read by pandoc, 0 escapes.
- Publisher's state on the page: no road found. No rule, a second rule, `<hr>`, a rule under text: refused.
- Two builds: overview and links safe; the notes not, F2.
- Sentences against carriers: overview F1; removal F5; `release.start` all true: six systems, install and the installed `START.md` by run; the smoke rows are Ubuntu and Windows only.
- Lost fact: F6.
- Steps walked: F2, F3; step 6 run on the built package with the 1.3.0 notes: written, 179 nonblank lines, 13 links, each relative one resolves.
- Weak test row: F7. Contradictions: F6, F9. A weaker builder must guess: nothing found beyond F2.

## Spot-checks

- "No command does this", "outside that folder": `factory install` and `host_adapter register --print` (Claude Code, Codex, default) in an empty git project: every file under `.light-factory/`. The non-test Go code creates files only through roots opened on that folder; no temporary, home or cache folder is written (the same grep finds the 10 creating calls).
- Section 3's "36 known links, refuses nothing": reproduced. DoD row 3's `0`: reproduced.
- Fuzz control: with `]:` taken out of the pattern the same fuzz finds 8 escapes.

replacement texts: F1, F2, F3, F4, F5 re-read; not re-read: none. F2's command run on 056748d1..cf768857: 67 commits, the same with `--full-history`; F4's pattern run on a click, a click after `;`, prose and a plain link; F5's link and heading through pandoc.

probe: none -- plan gate, no code yet; the prototype was run instead.

## Trail

Read whole: the spec, `product_docs.py`, `product-docs.json`, the overview, `install.md`, `START.md`, the four notes files, `release-walk` and `two-roads` results, `traps-1/README.md`. In part: the recon, `RULES.md`, the tool spec (`text_of`, `files_of`, 6A.5), `TESTING.md`, `mechanisms.json`, `road/notes.md`, `story-thin*`, `free-request.md`, `release.yml`, `ci-jobs.json`, `store.go`, `end.go`.

Runs, scratch `t-11184JZI-1`, each with its output:
- `proto.py`: `written ... (version 1.3.0)`; second run and 16 wrong notes `2 ... no file`
- `fuzz.py`: `texts 52248 refused 7752`, `escapes 0`; control `fuzzc.py`: `escapes 8`
- `edge.py`: Mermaid written unchanged; `the release holds no digest.txt`; no package: `FileNotFoundError`
- step 5's log: 3 `==` lines with no `docs:` line under them, 3 `docs: none` lines; `changes --since 056748d1`: `good 0 of 2`, 11 folders not in the map
