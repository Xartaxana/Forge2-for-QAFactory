# Recon t-11161CWD: world practice, a fixed pipeline against one agent with verifiers (27.12.2026)

The scout's final message, verbatim. For the goal document `forge/specs/20261227-story-on-request-road-plan.md` (L-698CWD). The scout was a general-purpose agent on the scout's model: the question needs web search, which the scout role has not. The Architect's spot check is at the end.

t-11161CWD scout report. Web only; no local files read, no commands run, no accounts, no forms. Verdict: none given (not my role; journal.py not run). No edits, so no verification run applies.

## Digest

**Q1. Fixed pipeline (stages, fresh agent per stage, reviewer) vs one planning agent checked by verifiers at the end: reported cost, quality, repeatability, and when a fixed pipeline pays.**

- Anthropic's own guidance separates workflows (predefined code paths) from agents (the LLM directs its own process). It says agents "trade latency and cost for better task performance," and that autonomy brings higher cost and compounding errors. It recommends the simplest solution that works, and a fixed workflow where the task is well-defined and predictable. Evaluator-optimizer (generate, then a separate evaluate-and-feedback call, looping) fits "clear evaluation criteria" where iteration measurably helps. Prompt chaining allows programmatic gates between steps. The page gives no cost numbers for these patterns.
- Anthropic's multi-agent research post gives the only hard numbers found: multi-agent uses "about 15× more tokens than chats" and agents about 4×. Multi-agent (Opus 4 lead, Sonnet 4 subagents) beat single-agent Opus 4 by 90.2% on Anthropic's internal research eval. This is one internal eval, and it measured research tasks, not tests or coding. The post says domains needing shared context, or with many inter-agent dependencies, fit poorly, and that multi-agent only makes economic sense for high-value tasks.
- Playwright and VeriMAP-type work points the other way: independent verification as a separate component. VeriMAP (arXiv 2510.17109) abstract says it outperforms single- and multi-agent baselines, with no numbers in the abstract. Its cost breakdown (Executor most expensive, then Verifier, then Planner) is by summary only; I did not reach the full paper.
- SWE-VERIFIER (arXiv 2610.30284) abstract: selective verification of under 4% of steps; resolve rate 75.47% to 77.20% (MiniMax-M2.7) and 72.60% to 74.27% (DeepSeek-V4-Flash); cost ratios 1.09× and 1.13× against a baseline the abstract does not name in those sentences. It claims "substantially lower cost" against trajectory-level and all-step verification. Benchmark not named in the abstract.
- Repeatability: the eval-pipeline talk (see table) stresses resetting state between runs, deterministic checks where possible, and calibrating an LLM judge against human scores. It gives no numbers.
- Conclusion: the reads support "a fixed pipeline pays when stages are well-defined and separately testable, and the work is high-value." They do not support a general cost/quality ranking. I found no controlled head-to-head of a fixed pipeline vs a single planner with end verifiers with cost and quality measured together.

**Q2. Keeping generated autotests few; making an agent reuse project test helpers (page objects, fixtures).**

- Playwright's test agents (planner/generator/healer) reuse the project's seed test: global setup, dependencies, fixtures and hooks come in through it, and the planner treats it as a model for generated tests. The docs state no test count and no duplicate-avoidance mechanism.
- Testomat.io's pipeline article reads the existing page-object inventory before writing. The test writer may rate a case "automate" only if page-object coverage exists; otherwise it defers the case and routes the gap back. Also a pipeline gate on ordering, and a handoff file. It reports 50+ automated tests across two apps, with no measured reuse rate.
- Academic (arXiv 2602.19294, abstract): GPT-4o and DeepSeek Coder generating page objects vs manual ones on five apps. Accuracy 32.6% to 54.0%; element recognition rate above 70% in most cases. Says nothing about reuse or duplicates.
- No source I read quantifies how many generated tests are saved by reuse. Keeping tests few is practised as a review gate, not as a measured property.

## Table

| what is said | source | what it means for the question |
|---|---|---|
| Agentic systems "trade latency and cost for better task performance" | https://www.anthropic.com/engineering/building-effective-agents, heading "When (and when not) to use agents" | Autonomy costs more; start with the simplest fixed workflow |
| Evaluator-optimizer loop fits clear criteria where iteration helps | same page, heading "Workflow: Evaluator-optimizer" | Supports a separate reviewer stage when criteria are checkable |
| Multi-agent ~15× tokens vs chat; agents ~4× | https://www.anthropic.com/engineering/multi-agent-research-system, heading "01 Benefits of a multi-agent system" | Cost ratio measured in tokens, on research tasks |
| Multi-agent beat single agent by 90.2% on internal research eval | same page, heading "03 Prompt engineering and evaluations for research agents" | Quality gain on one internal eval; not a test-generation result |
| Multi-agent fits poorly with shared-context or dependent domains; only for high-value tasks | same page, heading "05 Production reliability and engineering challenges" | A fixed pipeline pays when stages are separable and the task is valuable |
| Planner writes plan with seed test; generator emits tests; healer repairs | https://playwright.dev/docs/test-agents, heading "🎭 Planner" | Seed-test reuse of fixtures and global setup; no count or duplicate control stated |
| Explorer reviews page objects; writer defers cases lacking coverage | https://testomat.io/blog/multi-agent-ai-testing-with-claude-code-and-playwright/, heading "The Architecture: Claude Code Agents in One Pipeline" | Reuse is enforced by a gate, not measured |
| Page-object generation accuracy 32.6%–54.0%; recognition >70% | https://arxiv.org/abs/2602.19294, abstract | Generated page objects are weak; reuse of hand-written ones is safer |
| VeriMAP outperforms single- and multi-agent baselines; no numbers in abstract | https://arxiv.org/abs/2510.17109, abstract | Verifier-per-subtask design reported better; cost by summary only |
| Selective verification of <4% of steps; resolve 72.6%–77.2%; cost 1.09×–1.13× | https://arxiv.org/abs/2610.30284, abstract | Verification cost controllable by sampling; benchmark not named |
| Frameworks decompose into modular tasks; verifier for reliability | https://arxiv.org/abs/2406.20041, abstract | Claims only; no numbers on the abstract |
| Agents' cost is hidden in stage count; each stage testable alone | by summary: practitioner post on a 20-stage pipeline, search snippet | Pipeline pays in testability; cost figure unverified |
| Removing the critic dropped quality ~40%; 1.6× vs single-shot cost | by summary: practitioner post, search snippet, self-reported | Anecdote; not read at source |
| Single-agent harness beat multi-agent methods on four benchmarks | by summary: LinkedIn post, search snippet; paper not located | Unconfirmed; do not cite |
| Verify PR claims against the session trace; cheap checker, strong writer | https://giftsofprometheus.com/talks/warning-this-pull-request-contains-graphic-content, heading "Ваш PR пишет, что тесты прошли. Докажите это" | Two-stage writer/checker; tests must run on final state; numbers are judge scores, +2–4 of 100, sample unstated |
| Eval pipeline: reset state between runs, calibrate judge to humans | https://giftsofprometheus.com/talks/building-an-agentic-eval-pipeline-battle-tested-lessons, page heading | Repeatability via reset and calibration; transcript closed, no numbers |

## Catalogue status

giftsofprometheus.com/ opened: first 24 of 1,811 talks listed. No talk title on page objects, fixtures, autotests or reuse of helpers. The catalogue was not searched beyond its first page; site search was not tried.

## Trail

Searches (WebSearch, general wording only): (1) fixed pipeline of agent stages vs single planning agent with independent verifier, cost and quality comparison; (2) LLM agent generated test suite reuse existing page objects and fixtures, minimizing generated tests.

Pages read (WebFetch): https://giftsofprometheus.com ; https://giftsofprometheus.com/talks/warning-this-pull-request-contains-graphic-content ; https://giftsofprometheus.com/talks/building-an-agentic-eval-pipeline-battle-tested-lessons ; https://www.anthropic.com/engineering/building-effective-agents ; https://www.anthropic.com/engineering/multi-agent-research-system ; https://arxiv.org/abs/2602.19294 ; https://playwright.dev/docs/test-agents ; https://arxiv.org/abs/2510.17109 ; https://arxiv.org/abs/2610.30284 ; https://arxiv.org/abs/2406.20041 ; https://testomat.io/blog/multi-agent-ai-testing-with-claude-code-and-playwright/

Not read at source (cited by summary only): the 40% and 1.6× practitioner post; the bank-onboarding post; the single-agent four-benchmark LinkedIn claim; the full VeriMAP and SWE-VERIFIER papers (only abstracts read).

Note: WebFetch answers come from a small model over the page; figures above are as the fetch reported them and should be spot-checked against the page before a decision rests on them.

## The Architect's spot check (27.12.2026)

A second fetch of two pages by another agent, asked for the exact sentences:

- https://www.anthropic.com/engineering/multi-agent-research-system holds the 4 times and 15 times token multiples, the 90.2% on the internal research eval with Opus 4 as lead and Sonnet 4 subagents against single-agent Opus 4, the sentence that domains where all agents share one context or depend on each other much are not a good fit today (its example: most coding tasks have fewer truly parallel parts than research), and the sentence that the task's value must pay for the increased performance. All four rows of the table that cite this page hold.
- https://playwright.dev/docs/test-agents: the planner takes a seed test and runs it for the global setup, project dependencies, fixtures and hooks. The page does not say the generator brings fixtures in through the seed test; the table's row names the planner only and holds.

Not checked: the arXiv abstracts and the two catalogue talks. The plan leans on none of their numbers.
