forge docs first pages, fixes: fit_with_fixes -- F1 to F13 stand; N1 and N2, in the Lead's changes, are fixed before merge, neither blocks.

Reviewed: 2cfcd19e0..1265e8a43.

## Fixes of the first verdict

- F1, F2, F3, F4, F6, F7: fit -- ready text whole.
- F5: fit -- both halves in; one phrase differs (change 9).
- F8: fit -- same facts, order kept from the old sentence.
- F9, F10, F11, F12: fit -- ready text whole.
- F13: fit -- both values equal; inventory re-run: 32 tools, 0 unread.

## Changes of the Lead

1. "the session" explained: fit -- later uses agree.
2. Idea told to the session: fit.
3. "The work is corrected": fit -- no arrow added.
4. Release row: fit -- agrees with the paragraph below.
5. Being away: fit_with_fixes -- N2.
6. Snapshot row: fit -- pre_compact.py; session.md agrees.
7. The old answer stays: fit -- words.py: "a record is never changed".
8. Passwords stay readable: fit -- archive.py: "no line is ever rewritten"; `memory.py` reads the copy.
9. "The text a new session is shown at its start": fit -- `calibration_text` marks over 7 x 86400 s.
10. CI workflow: fit -- `.github/workflows` is empty in the scratch project.
11. The `--help` line: fit_with_fixes -- N1.

## Findings

**N1, README.md:151, before merge, not blocking.** "`--help` names what the command needs". Help shows `[--session SESSION]` as optional. Run without it and without FORGE_SESSION: `no session id: pass --session <id>`, exit 2. Replace from "`forge/remote.json`." to the end:

```text
`forge/remote.json`. The command, with your own values in place of the three here:
`python -B forge/tools/start_project.py --session first --chat-language en --product "My product"`. The session name is
one word of Latin letters, digits, `-` and `_`.
```

**N2, README.md:99-100, before merge, not blocking.** The rule (COORDINATOR, "Owner away") lets the session settle a technical fork only. Unclear requirements, outside pushes and releases, host settings and money wait. The page leaves you only "what cannot be undone", so changing a host setting reads as allowed. Replace the paragraph:

```text
When you have said that you are away, or the session runs at night, the rule is that it asks nothing that stops the
work. It settles a technical choice itself, by the option it recommends or the safest one that can be undone, and
writes it down for later. What is unclear in your request waits for you. So do acts that cannot be undone, a push or
release outside this repository, spending, changes of host settings and a narrowing of what you asked.
```

replacement texts: N1, N2 re-read in place; N1's command run: exit 0, 8 files; not re-read: none

## Standing questions

- Q1: N1, N2. Q2: none silent. Q3: fit.
- Q4, class completeness: axis 1 walked over both pages (calibration, snapshot, start text, journal, chat-only knowledge): they agree; N1 and N2 have no twin in session.md.
- Q5 tests: fit -- none owed.
- Q6 DUPLICATION AND CONSISTENCY: none found, axis 1 compared.
- Q7 CODE QUALITY: none found: no function in the diff.
- Q8: fit. Q9: no ratchet row. Q10: no invariant touched. Q11: none moved.
- Q12 One road: fit -- F13's command still reads `project_files`.
- probe: none -- docs-only diff.

## Trail

- Read: givens, diff, both pages; sources above in part.
- Script: every ready block searched; only F5, F8 differ.
- Scratch project: scratchpad/t-11377ZSB-1/p.
- `gh run list`, `gh pr list` for w/t-11372ZSB: empty, no CI run read. `ci.py --local`: from the dispatch.
- Subject tree after: clean.
- Not checked: Mermaid rendering.
