other-vendor review | model: gpt-6.2-sol | reviewed: 40f1eb2e5e634376061bb3af826d8cb0443b73bd | sessions: 1 | parts not read: none
spec: forge/specs/20261228-forge-standalone-phase4-spec.md

## Part whole

**Phase 4 plan: blocker — 7 blocking findings. `failure_class: spec`.**

### Blocking

1. **§2, builder, critic and acceptance — ordinary factual claims can pass unchecked.** In thirty claims from three sources, “the grain was stored outdoors” can fall outside both samples. A builder can also relabel it as a conclusion without giving any basis. Two sources that disagree can disappear behind a single citation. Replace the source and sampling rules with:

   > For each factual claim, including table values, give its source or the inputs and method that produced it. Label interpretations and give their basis. Name material disagreements unless the project page settles them, and state which rule settles them. Before acceptance, account for every claim. The critic and acceptor may divide verification. Record who verified each group and resolve every gap before accepting.

2. **§2, critic and acceptance — an inaccessible book has no workable handoff.** The critic cannot open the book, and the acceptor is told to open it. “Send one who can” applies to the acceptor’s limits but does not say how a second reader’s verification closes the first critic’s gap. Replace those instructions with:

   > List each unverified claim and why you could not verify it. At acceptance, verify it yourself or record verification by a qualified reader or from an excerpt the project page accepts. If support is still unavailable, revise or remove the claim before acceptance. A builder’s quotation is a lead to evidence.

3. **§§2–4, sending and acceptance — the witness can reject good work or record the wrong judgment.** The sending command always needs `main:<page>`. It fails for a short answer in a project whose page is absent under the allowed fallback. If a mixed change edits its judging page, using only the page in `HEAD` can let the change waive its own approval requirement. Multiple matching kinds also lack a witness form. Replace the command rules and approval timing with:

   > Give the applicable judging pages and any required approval before work starts. Keep the existing requirements on main for changing a judging page. Judge the result against the approved new page when the task changes it. Read committed versions and record the exact revision and blob ID of each result and applicable page. Use those same revisions in the DoD and acceptance witness, quoting each Git argument. Where the DoD is the fallback, record why and witness the result alone. For mixed work, run the dispatched code check before recording the IDs.

4. **§§2–3, sending and critic — the launch contradicts standing duties.** A code-and-page builder is told to use `--test "none -- a text"`. A pure-text builder gets opposite `similar:` instructions. A critic given a short answer can still return it for a missing mechanical layer. Replace the corresponding rules and the `REQUIREMENTS` addition with:

   > For text-only work, use the dispatched Git witness as the mechanical layer and attach its output. Use `--test "none -- a text"` here. Keep `similar: n/a -- no code` and record related project texts under `related texts:`. For mixed work, keep all ordinary code tests, witnesses and critic duties, and add the text checks. A text-specific critic skip requires an eligible acceptor under Coordinator Acceptance.

5. **§6, critic path selection — the proposed reader changes how existing givens resolve.** For an unquoted absolute given ending in `notes/rye bread.md`, `judge` accepts the existing whole path. Applying `candidate` first truncates it at the space. The critic then misses the text rules. Conversely, an ordinary code review that cites a notes file as evidence gets those rules. Replace the `prepared` row with:

   > Name the result under review explicitly in the critic dispatch. Use the existing given-path resolution order for that result, then normalize it with `rel_owns`. Match against that path, excluding source givens. Cover a result path containing spaces and a code review whose only notes path is a source.

6. **§6, `journal.write` — `prepared_owns` returns nested lists or `None`.** Passing the builder’s `[['notes/rye.md']]` directly to `result_lines` gives `related` a list where it expects a string. An unreadable manifest can also skip the guidance or fail after the return was stored. Replace the row with:

   > On return, reuse the loaded entries. Read `prepared_owns(task, entries)`, flatten its path lists and print each matching kind once. For unknown owns or unreadable project data, print one diagnostic and preserve the stored return and its exit status.

7. **§2, acceptance and F4 — a human edit can receive a stale acceptance.** If the person edits the working copy, `main:<text>` still matches the old ID. After they commit, “open a new task” leaves the new task’s input revision unspecified. Replace both lines with:

   > Check for working-copy changes before comparing the committed text with the accepted blob ID. An edited copy needs its own review. For reacceptance, name the commit containing the edit in a new task, compare its blob with the accepted blob, and review the whole new text on that revision.

### Nonblocking

8. **§§2–3 — shorten role output.** A short answer duplicates its citations in a mandatory quote list, and a matched builder receives the warning about sources giving orders without any action specific to that role. Replace the quote-list instruction with “Put attribution where the project page asks for it. In the hand-back, point to it and list any unresolved support or disagreement.” Keep the instruction about treating source text as evidence once, in shared guidance. Remove the `roles.md` pointer if that page already points readers to the road.

### Class, readers and verification

**Class completeness / one road / duplication:** walked the role files, project `ROLES.md`, dispatch, return and skill section reader. Reuse the existing given resolver and section reader. The factory rules have no surface in this node.

**Readers, premises, forks and VARIETY:** `data_text` defaults list keys to `[]` when declared `project.LIST`. `test_project.py` pins `25 keys`. §9 still owes the transitive readers, short stem, out-of-scope prose and base check. Keep one matcher and diagnose missing guidance while carrying on. F5 needs the field split above. The other fork choices can stand.

**Tests and trail:** remove §6’s heading-count test. The plan estimates 36 added tool lines and at most 30 test lines, using §6’s table. Whole-branch totals remain unverified. Read the spec, brief, role rules and named code paths. Git, CI, branch state and the live scratch run were unavailable with Read, Glob and Grep. `probe: none -- plan review`. Replacement texts 1–8 re-read. No repository files changed.

## Marks of the Lead, 28.12.2026

Our critic read the same commit without seeing this file; "T" and "F" are its texts and findings.

1. real in part -- a claim relabelled as a conclusion passed (also F1, texts T4, T9, T14). Not taken: verifying every claim; the count `opened: <m>` of `<n>` shows a sample for what it is, and a project's page may ask for all.
2. real -- a book the critic cannot open (also F2, texts T15, T16).
3. real -- a page absent in main and two pages over one text break the one command (T1 and a line of the Lead); a task that changes its page could waive the page's own demand: the line now starts with what main's page asks for its change. The launch gets no approval step: the page is given.
4. real, only here -- opposite orders on `similar:`. Taken: `similar: n/a -- no code` stands, the search is `related texts:`. The `--dod` output goes to the critic. Code in the same task keeps its own test.
5. real in the first half (also F5, ran, code C1). The second half, a code review that cites a notes file gets the text rules too, is dropped: a few lines too many, nothing lost.
6. real, only here -- `prepared_owns` gives lists of lists or None: read at its source, the row of section 6 says it.
7. real -- the file on disk may differ from the commit (also F4, texts T1, T12); the new task over a person's edit reads the difference by the two ids.
8. taste for the quote list: whoever checks may be unable to open the source. Taken: no line in `roles.md`, no test of headings.
