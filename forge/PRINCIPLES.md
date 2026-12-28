# PRINCIPLES.md -- the general principles of the forge

The principles that hold in every project built with the forge, one line each: `- P<n>: <the principle>`. The texts are the nine the owner approved (W-886ZSB). A project's own principles stand in `forge/project/PRINCIPLES.md` in the same form; a new project numbers its own from 101.

## How this file is read
- Before changing a rule that leans on a principle, read that principle's whole line here; a one-line gist or index entry is never enough, and where the English is in doubt the Russian original decides: the text the owner approved, or the owner's words a line names at its end.
- A line the owner later reworded by the owner's words names those words at its end; for that line they are the original, and the line may keep the examples they give. "The old carrier" in such a tail is the text those words replaced.
- Numbers are never reused. A number stands in one of the two files only.
- A `P<n>` cited in `CLAUDE.md`, `forge/COORDINATOR.md`, `forge/BOOT.md`, `.claude/agents/*.md` or a page of `forge/project/` must resolve to exactly one line of the two files (`python -B forge/tools/words.py check`).

## Principles
- P1: Code helps an agent and never hinders or replaces it: the agent itself calls the script and itself decides what is missing and how to fix it; on the unforeseen, code reports; work that does not depend on it goes on, and a dead end is one question to the person, never a silent halt. (reworded by the owner's word W-431HOU of 09.12.2026; for this line it decides, not the old carrier)
- P9: Every question to a person is in human language, with no internal names.
- P10: Keep a map of the project and its axes of symmetry: similar logic in different places gets one approach.
- P11: The friction of agents against our code is measured; code that makes the work dearer is a defect.
- P12: Every piece of new code is checked for similar places and for friction.
- P14: Agents get only the tools they need.
- P15: A refusal says what is wrong and what is expected; it never names a path or tool unavailable to the refused party and never locks the agent in; a ban is never bypassed, but it always has a door; an agent caught in a trap files a finding.
- P22: When an agent cannot cope, does not understand or cannot act, it stops and asks the person one question; this is a rule of all the work, not the answer to one case. The question says in plain words what failed and what was tried, and offers the person everything that lets work continue, with the price and the consequences of each option for the person and for the work. The work must not suffer: what does not depend on the answer goes on; not allowed is standing still with no question to the person, or promising and not doing. Investigate first, always and everywhere: a cause, verdict or refusal recorded by code is evidence for the investigation, never the ready text of a question; before any question to a person the agent reads what the code left (records, logs, notes) and asks only what only the person can know or decide. (reworded by the owner's word W-421HOU of 09.12.2026; for this line it decides, not the old carrier)
- P27: Code owns data, the agent owns judgement and outcome, the person owns intent. Code gathers and checks data and does NOT decide whether a result is fit; the agent decides that, and a tier above accepts its outcome on meaning with a witness; the person decides what the person is responsible for.
