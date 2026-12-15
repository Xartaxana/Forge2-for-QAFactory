# Re-review t-10312WAS: fix round 0f93476 against verdict t-10311WAS

critic, 15.12.2026. Scope: `git diff 71c2cf9 0f93476 -- .claude/skills/evidence/SKILL.md forge/tests/test_worklist.py` only.

## Verdict lines

- Finding 1: fixed: SKILL.md:126-127 and :131. Both sentences are the verdict's text word for word. The new mark sentence is true for the tool. agent_fields (worklist.py:576-578) refuses an agent `set` of any field that has an `owner_source` entry. history_problems (worklist.py:1293-1296) reports an owner value changed without her.
- Finding 2: fixed: SKILL.md:34-36 (rule 1, who asks), :41-42 (rule 3, next move after "no probe") and :45-46 (the unknown line). The pointer omits the words ", Owner away" from the prescribed text. This is not a finding: "Owner away" is a bullet inside the section that is named (COORDINATOR.md:100, under "## Owner's words and questions" at :99).
- Finding 4: fixed: test_worklist.py:339 now carries the prescribed `and "discovered from" not in box("list")[1]`. In :322, `expected from:` now cites the owner's word W-573WAS. That is a legal source under forge/TESTING.md rule 4: the owner-words.yaml:619 record has kind `word`, a carrier, and its `open` keeps --discovered-from. The report remains as the edge pointer.
- New logic: none. The diff has no new function in the tool, and no new branch, state or write path. The nested `def discovered` is test scaffolding and replaces the lambda, see (b).
- (a) Finding 3 dropped: the drop holds. My search was `grep -c -i priority`, which cannot match "priorities". COORDINATOR.md:108 (Owner's words and questions) says: "Only what the owner alone knows goes to her as a decision: product and process risks, priorities, money, ...". The report's clause "право владельца выбирать приоритет" is therefore supported. My finding 3 was a false negative: the search had no positive control on the word form.
- (b) lambda to def: behaviour-neutral. It has the same name, the same single argument, the same body and the same closure over `wl` and `R`. It is bound before its first use at the next line. All four call sites are unchanged. Only the E731 suppression mark is gone. The older `# noqa: E731` lambdas are not touched (test_worklist.py:182, 204, 205, 885, 887, 903, 906).
- (c) `release_by: agent`: confirmed. card_of (worklist.py:1018) sets `f + "_by"` to `"owner"` when f is in `owner_source`, otherwise `"agent"`, for every f in OWNER_FIELDS (worklist.py:53, which includes `release`). A view card therefore carries `release_by` with the value `agent` for any mark the owner did not set. Note that this includes the default `release: no` with no source. The sentence is about a mark, so the `agent` value on an unmarked card does not falsify it.
- Siblings (the same overclaim elsewhere on the page): none found. I ran `grep -n -i "owner\|her word\|only her\|her order"` over SKILL.md and got 9 hits: lines 9, 11, 17, 34, 35, 125, 126, 127 and 138. Line 138 says provenance "sets no ... owner, priority or release mark", which is true (verdict t-10311WAS K1). None of the hits claims an authority that the tool does not enforce.
- Tests (Q5): fit. The new list assert kills the mutant from finding 4, which drops the `discovery_problem` guard in list_item. I traced this by hand and did not run it. probe: none -- forge 2 has no mutation runner that takes `--root` (tool: none yet).
- DUPLICATION AND CONSISTENCY: none found. The diff adds no reader, writer or helper.
- CODE QUALITY: none found. Line 131 of SKILL.md is 152 characters long, wider than the page's 120-character wrap. This is style only and is not a finding.
- Overall: **fit** -- 0 blocking findings.

class completeness: I walked the owner fields (priority, release, milestones, number) for the two new claims, through card_of, agent_fields, history_problems and queue_key. I walked every owner-authority sentence on the page. I walked the page's pointer targets in COORDINATOR.md.

## Trail

- Read: the fix diff, the verdict file, worklist.py:53, 367-420, 519-590, 1011-1022 and 1288-1296, COORDINATOR.md section heads and lines 100 and 108, TESTING.md:15-18, owner-words.yaml:619, the report at lines 33-35, and SKILL.md:118-142.
- `git status --porcelain` -> ` M logs/journal/9866fdd0-...jsonl`. This is the coordinator's change from before this review, and it is unchanged by it.
- Byte copy: `git archive 0f93476 | tar -x` into scratchpad/t-10312WAS-1/tree. test_worklist.py sha256 is 49498c4a...14795.
- DoD in the copy: `python -B -m pytest forge/tests/test_worklist.py -q -p no:cacheprovider` -> `239 passed in 12.34s`.
