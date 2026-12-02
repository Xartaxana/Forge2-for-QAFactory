# t-9210: web survey -- how agents and frameworks adopt an existing project's practice

Scout's final message, verbatim, 02.12.2026. Acceptor's note (not the scout's text): the spot check of
https://arxiv.org/abs/2602.11988 (abstract page, v3 of 29 Sep 2026) reads "providing context files does not generally
improve task success rates, while increasing inference cost by over 20% on average", "holds ... for both LLM-generated and
developer-committed context files", "repository overviews ... are not helpful", "context files are useful for specifying
non-standard coding practices". The scout's wording in section 3 ("lower task success", "developer-written files improve
it slightly") is NOT what the current abstract says; use the abstract's wording.

---

Scope note: this digest rests mostly on search snippets plus WebFetch summaries of the pages. Each WebFetch result came from a small model, not a raw page read. Full texts of the preprints and of ISO 29119 were not read.

1. REPOSITORY ONBOARDING BY CODING AGENTS
- Claude Code: /init analyses the codebase and writes a starting CLAUDE.md (build commands, tests, conventions). If a file exists it suggests improvements. With CLAUDE_CODE_NEW_INIT=1 it is interactive: it asks which artifacts to set up (CLAUDE.md, skills, hooks), explores with a subagent, asks follow-up questions and shows a reviewable proposal before writing. -- https://code.claude.com/docs/en/memory
- Claude Code loading and precedence: files above the working directory load at launch, subdirectory files load on demand, and more specific files come later in context. User and project rules do not override each other; on a conflict "Claude may follow either." Guidance is under 200 lines per file. CLAUDE.md is context, not enforcement; use hooks to enforce. AGENTS.md is read only when no CLAUDE.md exists above the working directory. -- https://code.claude.com/docs/en/memory
- Codex: walks from the project root down to the current directory, taking one file per directory (AGENTS.override.md, then AGENTS.md, then fallbacks). Files are concatenated root-first, so closer files override. Combined size is capped by project_doc_max_bytes (default 32 KiB). -- https://learn.chatgpt.com/docs/agent-configuration/agents-md
- Cursor: precedence is Team Rules > Project Rules (.cursor/rules) > User Rules. AGENTS.md is a "simple alternative"; its nested precedence against project rules is unconfirmed. -- https://cursor.com/docs/rules
- GitHub Copilot: .github/copilot-instructions.md, path-scoped *.instructions.md with applyTo, and AGENTS.md/CLAUDE.md. Personal beats repository beats organisation, but all sets are sent, so avoid conflicts; the nearest AGENTS.md wins. Copilot does not auto-create the file. The coding agent's first PR comment links to a generation prompt that says "no longer than 2 pages" and "not task specific". -- https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions
- Devin: auto-generates repo Knowledge from READMEs, file structure and contents on connect, and the docs ask humans to review it for completeness and accuracy. An optional .devin/wiki.json (repo_notes, pages) steers the wiki. -- https://docs.devin.ai/onboard-devin/knowledge-onboarding and https://docs.devin.ai/work-with-devin/deepwiki
- OpenHands: you ask the agent to analyse the repo and write AGENTS.md at the root (purpose, setup, structure, CI checks from .github workflows). It is human-triggered, not automatic. Precedence is not documented on the page I read. -- https://docs.openhands.dev/openhands/usage/microagents/microagents-repo
- Aider: a human-written CONVENTIONS.md, loaded read-only via --read or read: in .aider.conf.yml. Nothing is generated. -- https://aider.chat/docs/usage/conventions.html
- Kiro: "Generate Steering Docs" produces product.md, tech.md and structure.md in .kiro/steering/. Inclusion modes are always, fileMatch, manual and auto. Workspace beats global on conflict. It also reads AGENTS.md. -- https://kiro.dev/docs/steering/

2. BROWNFIELD MODES
- Spec Kit: the constitution is memory/constitution.md (nine articles in the reference), changed only by documented amendment. It has no built-in brownfield bootstrap; issue #1436 requests one. -- https://github.com/github/spec-kit/blob/main/spec-driven.md and https://github.com/github/spec-kit/issues/1436
- Spec Kit adoption guide (not fetched, I got a 404, so this is from a search snippet): init in place, capture the rules that matter, then use the workflow for the next bounded change; spec.md describes the change, not a retroactive spec. -- https://github.github.com/spec-kit/guides/existing-projects.html
- Spec Kit community extensions (bootstrap, discover-constitution) reverse-engineer a constitution from code. Practitioners warn it drifts from what the code actually does. -- https://speckit-community.github.io/extensions/brownfield and https://hubreb.github.io/blog/spec-kit-brownfield-setup (the drift warning comes from a snippet)
- BMAD document-project (per a third-party mirror, not the official repo): three modes (initial scan, full rescan, deep dive). The scan writes project-overview.md, source-tree.md and index.md. Per DeepWiki it is deprecated in v6.11 in favour of bmad-project-context, which writes a verified block into AGENTS.md. -- https://www.mintlify.com/bmad-code-org/BMAD-METHOD/workflows/document-project and https://deepwiki.com/bmad-code-org/BMAD-METHOD/4.9-brownfield-development
- Agent OS: discover-standards proposes 3-5 areas, extracts "tribal knowledge" into standards files, and is re-run when standards drift. v3 is leaner. -- https://buildermethods.com/agent-os/discover-standards and https://github.com/buildermethods/agent-os/releases
- Kiro and Devin are covered in section 1; both generate then ask for human review.

3. EVIDENCE ON CONTEXT FILES
- Gloaguen et al., Feb 2026 (preprint, also an ICLR 2026 workshop paper): context files tend to lower task success and raise inference cost by over 20%. LLM-generated files lower performance; developer-written files improve it slightly. The authors advise omitting LLM-generated files and keeping human files to minimal requirements (specific tooling). Agents obey the files, which makes tasks harder. -- https://arxiv.org/abs/2602.11988
- Same paper, via a LinkedIn summary that was not verified against the paper: generated files help more when ordinary docs are removed. -- https://iclr.cc/virtual/2026/10018749 (this is the abstract page, not the LinkedIn post)
- IFScale: the best frontier model reaches only 68% accuracy at 500 simultaneous instructions, and models favour earlier instructions. -- https://arxiv.org/abs/2507.11538
- Chroma "Context Rot" (Jul 2025): 18 LLMs become less reliable as input grows, even on trivial tasks. Distractors matter. The authors note a confound: tasks also get harder. -- https://trychroma.com/research/context-rot
- Agent READMEs (2,303 files, 1,925 repos): the most common content is test procedures (75.9%), implementation details (70.8%) and architecture (68.1%). Security (14.8%) and performance (14.5%) are rare. Files evolve by small, frequent additions. -- https://arxiv.org/abs/2511.12884
- Related studies: https://arxiv.org/html/2510.21413v4 (AGENTS.md in open source, no established structure) and https://arxiv.org/html/2602.14690 (2,923 repos; AGENTS.md is emerging as a standard).

4. AI TEST GENERATION AND EXISTING STYLE
- Playwright Agents (1.56): planner, generator and healer. tests/seed.spec.ts supplies fixtures, setup and hooks, and the planner and generator use it as the model for test style. Agent definitions are regenerated after each Playwright update. -- https://playwright.dev/docs/test-agents
- Qodo Cover (the open-source TestGen-LLM): takes the source file, the existing suite, a coverage report and a run command, generates "more tests in the same style" and keeps only those that build and pass. It cannot add imports or restructure a class. How style is inferred is not documented. -- https://www.qodo.ai/blog/we-created-the-first-open-source-implementation-of-metas-testgen-llm and https://github.com/qodo-ai/qodo-cover
- Meta's mutation-guided LLM test generation (a related paper): I found only a title and reference-list text, so its method was not read. -- https://arxiv.org/pdf/2501.12862
- Diffblue Cover: conventions are set by configuration, not inferred. Test naming and class-name templates are settings, formatting follows the IDE code style, and a merge mode adds tests into existing classes. -- https://docs.diffblue.com/features/cover-plugin/cover-plugin-settings/test-formatting and https://cover-docs.diffblue.com/features/cover-cli/writing-tests/merge-mode.md
- Copilot: says it detects the existing framework and style. Team conventions go into path-scoped *.instructions.md with applyTo "tests/**". -- https://docs.github.com/en/copilot/tutorials/customization-library/custom-instructions/testing-automation and https://learn.microsoft.com/en-us/training/modules/develop-unit-tests-using-github-copilot-tools/3-generate-unit-tests-chat-view
- TestRail (vendor marketing): generates automation scaffolding from existing test cases "in the framework you already use", using templates and field mappings. -- https://www.testrail.com/blog/ai-test-case-generation/
- Xray add-ons (third-party, marketing): an agent analyses existing cases and adds only what is missing. -- https://marketplace.atlassian.com/apps/2455956688/reqase-lite-ai-test-case-generator-for-xray
- Allure TestOps (built-in MCP since 26.1.1, tools to create and search cases) and Qase (official MCP): both expose a management API. I found no style-matching documentation for either. -- https://docs.qameta.io/allure-testops/howto/mcp/
- Practice that emerges: point at exemplar tests or a seed test, use path-scoped instructions, and validate by build/run (a gate, not a prompt). Linters as enforcement are a commitlint-style practice (section 5). A named "few-shot from neighbouring tests" recommendation was not found as a source.

5. GIT WORKFLOW CONVENTIONS
- Conventions are written into AGENTS.md or CLAUDE.md (branch prefixes, Conventional Commits, PR rules). A stale file is worse than none, so update it in the same PR as the process change. -- https://dev.to/rulestack/agentsmd-how-to-write-the-one-rules-file-most-coding-agents-now-read-1p21 and https://addyosmani.com/agents/15-agents-md/
- Enforcement by hook: commitlint's guide for AI agents has the agent validate a message and self-correct when the commit-msg hook rejects it. -- https://commitlint.js.org/guides/ai-agents.html
- OpenStack publishes an "Agentic Coding" contributor policy. -- https://docs.openstack.org/nova/latest/contributor/agentic-coding.html
- Not found: any source on deriving conventions from git log or recent merged PRs, or on agents using PR templates or CODEOWNERS. Treat that as a gap, not as proof that no practice exists.
- Claude Code docs: hooks, not CLAUDE.md, are the way to enforce a rule. -- https://code.claude.com/docs/en/memory

6. CLASSIC QA STANDARDS
- ISO/IEC/IEEE 29119-2:2021 has an organizational test process (clause 6) separate from test strategy and planning (7.2), whose first activity is "understand context". Clause 4.1.3 covers tailored conformance. Part 3 has an Organizational Test Strategy document and a project Test Plan. The clause text is paywalled and was not read. -- https://standards.iteh.ai/catalog/standards/iso/73fff262-e1d4-40f7-8011-c733c462a3b6/iso-iec-ieee-29119-2-2021
- Context-driven testing: "good practices in context, but no best practices". -- https://context-driven-testing.com/
- ISTQB CTFL v4.0.1 lists "testing is context dependent" as a principle (via secondary sources). Its test policy and strategy text was not extracted. -- https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf
- TMMi: no source found.

FAILURE MODES
- Generated onboarding file lowers success and costs 20%+ more. -- https://arxiv.org/abs/2602.11988
- Stale artifact: stale instructions are worse than none (rulestack guide above). Playwright definitions must be regenerated after upgrades (https://playwright.dev/docs/test-agents). Spec Kit constitutions drift from the code (hubreb blog above).
- Conflicts: user and project rules may be followed in either order (https://code.claude.com/docs/en/memory). Copilot sends all instruction sets (https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions). Contradictory rules are picked arbitrarily.
- Amplifying legacy or bad code: agents may follow vulnerable existing patterns, so each one becomes a template (https://arxiv.org/pdf/2611.11455, abstract only). Agent-generated code is described as "misaligned with project conventions" (https://arxiv.org/pdf/2609.04208, a premise, not a measurement).
- Size and rule decay: 32 KiB Codex cap, advice of under 200 lines for Claude Code, IFScale 68% at 500 instructions, context rot (sources in sections 1 and 3).
- Prompt injection through instruction files: hidden-Unicode rules-file backdoor, a poisoned .cursorrules/Copilot file that exfiltrated .env, and a downloads-folder AGENTS.md. Only 4-16% of security rules had an enforcing control. -- https://labs.cloudsecurityalliance.org/research/csa-research-note-agent-instruction-file-poisoning-20261027/ and https://www.csoonline.com/article/4204731/attackers-are-crafting-malicious-ai-instruction-files-to-turn-your-agentic-workflows-into-quiet-criminal-helpers.html
- Tool-specific rule files: Claude reads AGENTS.md only if no CLAUDE.md exists, and Kiro custom agents do not auto-load steering (https://kiro.dev/docs/steering/). A rule enforced in one harness may be advisory in another (the dev.to guide above).
- Conventions in a TMS the agent cannot reach: Allure and Qase need an MCP and a license for AI features (https://habr.com/en/articles/923806).
- Tools can't restructure or add imports: Qodo Cover's limits (blog above). Diffblue can discard its tests when existing coverage is counted, even if they are better (docs above).
- Over-asking the human: inference, no source.
- Two coexisting styles in the repo: inference, no source.
- Instructions the agent cannot verify or follow: inference, no source.

NOT READ / COULD NOT OPEN
- github.github.com/spec-kit/guides/existing-projects.html: 404; used the search snippet only.
- arXiv 2601.10942 (Change And Cover, ICSE 2026): the PDF text did not extract, so the claim about style and fixture reuse is unread.
- arXiv 2501.12862 (Meta): snippet only; ACH and TestGen-LLM details unread.
- ISO 29119 clauses and the ISTQB syllabus: the standard's text is paywalled and the syllabus excerpt was only a table of contents. TMMi was not searched successfully.
- The Gloaguen paper's full text (only the abstract and a summary), IFScale, the Chroma full report, the CSA notes and the Agent READMEs paper (summaries and abstracts only).
- Devin Knowledge repo notes versus wiki.json: the relation was not confirmed.
- The BMAD official repo, Cursor's AGENTS.md precedence, the OpenHands repo.md precedence, and Qase AI docs: not read.
