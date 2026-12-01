# Card: a caps line workers read right

task: t-9554
role: designer
given: forge/tools/dispatch.py, forge/caps.json, forge/tests/test_token_tools.py, input/misreads.md
node owns: forge/tools/dispatch.py, forge/tests/test_token_tools.py
non-goals: no hook file changes -- hooks are mechanism and keep their text
handoff: none -- this session has no write tool: the whole draft, or what you return instead of a draft, is your final message
edges: values come from the role's row of forge/caps.json; "none" stays for a null field
DoD: the final message holds the draft spec (cards with owns and test lines, forks list, small choices closed, readers) or the questions you return before drafting; it is checked by reading
siblings: none
test: none -- a spec draft
facts: the designer row of forge/caps.json is tokens 250000/400000, wall 2880/3600 s
readers: forge/tools/dispatch.py -> forge/tests/test_token_tools.py

The caps line of a dispatch header reads `caps: tokens 250000/400000, wall 2880/3600 s -- ...`. Workers read the pair as used/limit (input/misreads.md). New form: `caps: tokens warn 250000 stop 400000, wall warn 2880 stop 3600 s -- at the cap: hand back done and not done`. dispatch.py::new builds the header's caps line from forge/caps.json; change it there.
