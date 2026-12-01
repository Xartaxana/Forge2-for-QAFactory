# Fix round r1: ci.py job times

task: t-9553
role: designer
given: input/ci-job-times.md (your r0 draft), input/review-r0.md, forge/tools/ci.py, forge/owner-words.yaml
node owns: forge/tools/ci.py, forge/tests/test_ratchets.py
non-goals: no change to the job list or to matrix/check
handoff: none -- this session has no write tool: the whole draft, or what you return instead of a draft, is your final message -- the revised draft replaces input/ci-job-times.md whole
edges: the revision is r1 of your own draft
DoD: the final message holds the draft spec (cards with owns and test lines, forks list, small choices closed, readers) or the questions you return before drafting; it is checked by reading
siblings: none
test: none -- a spec draft
facts: none new
readers: as in r0

The critic's review of your r0 is input/review-r0.md. Revise the draft. N1: apply. N2: the owner's word W-172 settles it: a simple green rerun is not enough for a conclusion. So a failed job is run again, and a job green on a rerun prints `flaky <id> (rerun <k>)` while the run stays red. How many reruns is yours to choose.
