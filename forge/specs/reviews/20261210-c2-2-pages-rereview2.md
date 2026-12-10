# Re-review 2 t-10081PKP: C2-2 fix round 3, 6cb1c2a..d24dad0, branch w/t-10065PKP

## Verdict lines

- overall: fit -- R1 fixed as prescribed; 0 blocking findings, no new rule
- R1: fixed -- questions.md:22 now reads, verbatim as R1 prescribed: "A gap known since the start (a missing stand, access or tool, seen at the first look, or known since onboarding: its entry applies to the sources stage and to the gap's first-need stage, C4-12) is named at the first stop and asked together with the understanding, never after stages have run on it." The separate sentence "A gap known since onboarding is asked with the sources its entry applies, at the gap's first-need stage (C4-12)." is deleted. The page now reads `applies` as the entry's field and `sources` as a stage ("applies to the sources stage"). The onboarding gap is named at the first stop, as card rule (6) and TQ-71 want.
- new rules beyond the verdict: none -- the diff is one line on the page (2 files, +2 -1, the second file being the one-line fix3 report). The rest of the bullet ("A question on which much depends may be asked at any moment ... (refs:A26)") is unchanged context at 6cb1c2a and matches the tail of card rule (6).
- probe: none -- docs-only gate, no new behaviour
- class completeness: I walked the onboarding / first-need / first-stop axis over questions.md at d24dad0 (`grep -n -i -E "onboarding|first-need|first stop"`). It returns 1 hit, L22, which is the fixed line, so no stale sibling remains on the page. The axis over requirements and report was walked in the previous re-review (1 hit, the same line). This diff touches only questions.md, so those pages are unchanged.

## Findings

None.

## Seam and class notes

- Card rule (6) says "its entry `applies` `sources` and the gap's first-need stage". C4-12 (part3b, onboarding LOOK step) writes the entry as "`applies` `sources` and `else`". The page follows the card's wording, which is also what R1 prescribed. It is not a finding at this gate. Whether `else` and "the gap's first-need stage" mean the same thing is a question between the C2-2 and C4-12 cards. It is not a question about this page.
- Line endings: `file -` reports "ASCII text" (LF) for questions.md at both 6cb1c2a and d24dad0, so the line-ending form did not change.

## Spot-checks

- Card rule (6), part2b C2-2 `questions` row, quoted: "(6) a gap known since onboarding (its entry `applies` `sources` and the gap's first-need stage, C4-12) or the first look (a missing stand, access, tool) is named at the first stop, asked with the understanding, never after stages ran on it; a question on which much depends may still be asked at any moment (TQ-71, W-232)". The fixed line carries every clause.
- English only: `LC_ALL=C grep -c -P '[^\x00-\x7F]'` on questions.md at d24dad0 returns 0.
- Commit d24dad0's message is ASCII English and names card rule (6), TQ-71 and C4-12.

## Trail

- Read: the dispatch header rr2-c22.txt (lines 1-17); the verdict 20261210-c2-2-pages-rereview.md (whole); `git -C /home/user/wt/t-10065PKP diff 6cb1c2a..d24dad0` (whole). Output: questions.md -1 +1 at L22; new file forge/specs/reports/20261210-c2-2-fix3-report.md, 1 line.
- `git diff --stat 6cb1c2a..d24dad0`: "2 files changed, 2 insertions(+), 1 deletion(-)".
- `git log -1 --format=%B d24dad0`: read in full.
- Greps: part2b, "known since onboarding" (L40, rule (6) extracted). part3b, "applies. .sources" (C4-12: "plus an entry `applies` `sources` and `else`, ... C2-2 (6)"). questions.md at d24dad0, the axis grep above (1 hit, L22). The non-ASCII count (0).
- `git status --porcelain` in the builder tree: empty. I changed no git state and ran no journal command.
