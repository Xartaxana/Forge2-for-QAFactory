# Rulings on the draft forge/specs/20261222-safety-exit-check-draft.md (the Architect, 22.12.2026)

The draft of designer t-10764IMT returned seven forks. All seven are technical; none narrows what the owner asked (W-688IMT, W-689IMT, W-690IMT, decision D-87IMT). Each is decided by the Architect, until the owner's word. The builders of R1, R2 and N3 follow this file where it differs from the draft.

- Q1, her uncommitted work at the request's start: (a) each such file is hashed. A further change to it is shown; untouched it is never shown.
- Q2, where the check runs: (a) at every stage's gate and once at a stop. This is the "at stage exit" of D-87IMT.
- Q3, the flow road: no node now and no code now. The stage exit of the story flow is not built and its code is idle (forge/specs/20261222-factory-code-review.md, item 3). The rule that the same check stands at every stage exit on any road is written into forge/FACTORY.md by the Architect in the Q6 edit, so the flow's design meets it there. dropped: a work-list node for the flow road -- the flow has no stage runner to carry it.
- Q4, a harness's own worktree elsewhere: (a) named as a limit in START.md, no code.
- Q5, another version control system or other repositories: (a) git only, said once in plain words. dropped: reading the `repositories` knowledge key -- no measured project keeps its tests in a second repository; it returns as a finding of a run, not as a guess.
- Q6, texts outside the builders' owns that still describe the hook line: (a) the Architect edits them when R1 is accepted: the frame spec's axis 8, forge/FACTORY.md road 1, and the work-list records the removal map names, each closed or re-worded with D-87IMT.
- Q7, where `keep` is recorded: (a) in the request's own question file with each path's hash. A kept change opens nothing for later requests.

Two more rulings the forks did not ask for:
- Less code is the test (W-688IMT). N3's card is 145 code lines against the Architect's first estimate of 60 to 100, and its expected built size is about 250. The critic of this plan names every part of N3 that can leave with no loss in what the person is shown, and the builder of N3 does not add a case the card does not name.
- The package digest checked before every command (`FACTORY_TRUST_SHA256`, `install.Verify`) is an open question to the owner (L-567IMT, item 1 of the code review). R1 and R2 leave it as it stands; START.md's install step 2 is edited again if she says to remove it.

The four contradictions the draft found in the brief are accepted as the draft states them: no hook rows in forge/universality-names.json on main; the free road has no outward step in code, so the last check is the last stage's gate; `exit_check` is the flow road's check and is not the place; the grant is its own file and is untouched.

Sizes: the draft file was 45,212 bytes at hand-back, over the 40,000 cap; its sections 7 and 8 were moved whole to forge/specs/20261222-safety-exit-check-draft-readers.md (39,027 and 6,551 bytes after the move, `os.path.getsize`).
