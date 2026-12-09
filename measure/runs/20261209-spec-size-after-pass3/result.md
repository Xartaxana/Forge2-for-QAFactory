# Spec size after slimming pass 3 (09.12.2026, Lead)

Question: did slimming pass 3 (L-203HOU: history to the archive, carries, fold rounds 1-4, citations to W-ids) make the spec lighter? Same carrier and card-body rule as measure/runs/20261209-spec-size-after-pass2/result.md.

Carrier: forge/specs/2026112[56]-forge2-light-factory-spec*.md (18 files) at commit 97bdfb2 against d1f6f1e (the pass-2 measure; 293d26c gives the same bytes). Card body = lines under `### C<n>-<n>` up to the next heading of level 1-3; `refus` counted case-insensitively; `amended by:` = lines starting `- amended by:`. Command, from the repository root: `python3 measure/runs/20261209-spec-size-after-pass3/size.py d1f6f1e 293d26c HEAD` (it reads each file by `git show <commit>:<path>`); numbers below are its output.

| what | after pass 2 (d1f6f1e) | now (97bdfb2) | change |
|---|---|---|---|
| spec bytes, all 18 parts | 1514300 | 1272581 | -241719 (-16.0 %) |
| `refus*` mentions | 1133 | 1007 | -126 |
| `amended by:` lines | 69 | 34 | -35 |
| card body bytes C3 | 121447 | 135199 | +13752 |
| card body bytes C4 | 249625 | 274067 | +24442 |
| C4-1 | 49263 | 60066 | +10803 |
| C4-3 | 41503 | 45280 | +3777 |
| C3-1 | 26568 | 29059 | +2491 |
| C4-5 | 23939 | 24645 | +706 |

Reading: the parts lost a sixth of their bytes, mostly history (dated trails, applied amendments, built cards moved to forge/archive/spec-history). The C3 and C4 card bodies grew because each amendment's rule now stands once inside the card it changes (the fold), and C4-1 also gained the REPORT REOPEN rule (L-213HOU, f2ed574, about 8 KB across five parts). Within pass 3 the interim measure at 31b5a0f was 1264776 B; L-213HOU added the difference.
