# C2-1 index fix round 1 (t-10083PKP), builder

1. fixed factory/data/craft-pages.yaml: every page row has `data` ([] ; deep-look ["perturbations"]).
1b. fixed: G3.C assumption line appended to check-selection, test-code, manual-pass, automate, stand, deep-look.
1c. not fixed: non-blocking, owner is the C2-6 builder (Lead adds it to that dispatch); null stays.
2. fixed: test-code gets the L16 and L21 lines, check-selection line 2 replaced; Q1 as ruled (page rows, never `common`).
3. fixed: test-code line 2 and 6 replaced, L8 line appended.
4. fixed: common line 2 replaced.
5. fixed: common line 4 now names (TC-1a).
6a. fixed: automate line and check-selection line 1 replaced.
6b. fixed: regression and levels line 1 replaced; manual-pass line 5, red-analysis line 4, bug line 4 kept, pending the Lead's ruling whether a criterion may rest on Craft (verdict: keep only if ruled).
7. fixed forge/mechanisms.json row: origin, detector as written; cost as written except the measured numbers, which the fix itself changed (328 lines, 12877 bytes, common 881 bytes, about 12.3 KB); protects/pays/skip untouched.
8. not fixed: forge/tools/carry.py is outside owns (record L-407PKP).
9. fixed here: DoD tails in the hand-back; `similar:` below covers forge/tools.

similar: grep -rn "craft-pages" factory forge/tools forge/specs/reports -> carry.py:53 CRAFT = "f/..." (finding 8, not mine, L-407PKP); control: grep -rn "critic_criteria" same roots -> hits in the index. each: differs: no code changed.
friction: Edit/Write/Bash: 1 json-dump rewrite of mechanisms.json reformatted the whole file (686 lines), reverted from HEAD and redone as a text replace: 1 refusal-free retry.
