# t-9588: web survey -- defaults versus fixed forms, minimal scaffolding, output documents, review practice

Scout's final message, verbatim (copied by script from the worker's transcript), 08.12.2026.
Acceptor's note (not the scout's text): spot check by a second fetch of two pages, 08.12.2026: https://www.anthropic.com/engineering/harness-design-long-running-apps (24.03.2026) holds "every component in a harness encodes an assumption about what the model can't do on its own", "they can quickly go stale as models improve" and "stripping away pieces that are no longer load-bearing to performance"; https://www.anthropic.com/research/building-effective-agents (19.12.2024) holds "we recommend finding the simplest solution possible, and only increasing complexity when needed". The transcript holds 14 WebSearch and 12 WebFetch calls, as the trail says. Every finding marked `by summary` was NOT read from its page: the plan may cite those only with that label.

---

t-9588 scout report: web survey, four questions. No file written, no account created, no program installed. Verdict for the Lead: none given (journal accept/reject not run by scout). Verification run: not applicable, no edit made.

ACCESS
- giftsofprometheus.com: could not be opened (DNS failure, host not in the session's allowed domains). The talks catalogue was not searched. Needs allowing in session network settings.
- Also unreachable (DNS failure): vercel.com, cognition.ai, arxiv.org, docs.github.com, docs.diffblue.com, docs.getdbt.com, docs.astral.sh. Their content below is from search snippets only, labelled "by summary".
- Reachable and read: anthropic.com (3 pages), code.claude.com/docs/en/memory.
- Earlier survey (t-9210) read first. Items below are new unless marked "from t-9210".

Q1. DEFAULTS VERSUS FIXED FORMS, OVERRIDE ORDER, WHAT STAYS FIXED
- dbt, by summary: most specific config wins: config() block, then YAML property, then dbt_project.yml; tags are additive, not overridden. https://docs.getdbt.com/reference/define-configs (not fetched; snippet)
- dbt global flags, by summary: CLI options, then environment variables, then dbt_project.yml, then user_settings.yml. https://docs.getdbt.com/reference/global-configs/project-flags (snippet)
- Ruff, by summary: uses the nearest config file and does not merge across files; CLI flags override every file; extend-select is the documented way to add to defaults rather than replace. https://docs.astral.sh/ruff/configuration/index.md (snippet)
- ESLint flat config, by summary: one file, objects cascade in array order; eslintrc order was inline comments, then command line, then project config. https://archive.eslint.org/docs/user-guide/configuring/configuration-files (snippet)
- Gradle convention plugins, by summary: organisation defaults captured once in buildSrc or an included build, preferred over allprojects/subprojects blocks; override semantics not confirmed. https://docs.gradle.org/current/userguide/implementing_gradle_plugins_convention.html (snippet)
- Claude Code, read: "Claude treats CLAUDE.md files as context, not enforced configuration." Project and user rules do not override each other: "Claude may follow either one, so keep the two consistent." Target under 200 lines per file. Claude reads AGENTS.md only where no CLAUDE.md exists in or above the working directory. https://code.claude.com/docs/en/memory
- What stays non-overridable: the sources found do not state a principle for it. The pattern is that the nearest or most specific layer wins, and CLI flags sit on top. The nearest thing to a fixed layer is the hook/permission layer, which blogs describe as the enforcing one (by summary, low-credibility blogs, unverified: https://gauravtiwari.org/claude-code-hooks/). Claude Code's own docs say it is the way to enforce a rule, and not CLAUDE.md. Gap: no authoritative source on why a tool fixes a particular form.

Q2. MINIMAL SCAFFOLDING, AND EVIDENCE OF OVER-BUILT SCAFFOLDING HURTING
- Anthropic, read: "we recommend finding the simplest solution possible, and only increasing complexity when needed." If a framework is used, "ensure you understand the underlying code." https://www.anthropic.com/research/building-effective-agents
- Anthropic context engineering, read: "we see brittle if-else hardcoded prompts" and "This approach creates fragility and increases maintenance complexity over time." Advice: "finding the smallest possible set of high-signal tokens." https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents
- Anthropic harness design, read: "every component in a harness encodes an assumption about what the model can't do"; the assumptions "can quickly go stale as models improve"; prune "pieces that are no longer load-bearing to performance." Each harness run pays "orchestration complexity, token overhead, and latency." https://www.anthropic.com/engineering/harness-design-long-running-apps
- Vercel, by summary (vercel.com unreachable): an internal text-to-SQL agent went from 18 specialised tools to direct file access with grep, cat and ls; reported 80% to 100% success, but on a handful of questions (one question moves it 20 points). One write-up says the gain came from a general shell, not from fewer tools alone. https://vercel.com/blog/we-removed-80-percent-of-our-agents-tools (snippet). Counterpoint, by summary: Taskade reports cutting its own tools made results worse and kept 26 tools.
- Cognition, by summary (cognition.ai unreachable): "Don't Build Multi-Agents" (June 2025) rests on two principles, sharing context and implicit decisions; a follow-up of 22 April 2026 says parallel-writer swarms still fail, while read-only subagents work. https://cognition.ai/blog/dont-build-multi-agents (snippet)
- Manus, by summary: the team "rebuilt our agent framework four times" after finding better ways to shape context; file system as external memory; masking tools instead of removing them. https://manus.im/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus (snippet)
- From t-9210 (not re-read): Gloaguen et al. (arXiv 2602.11988) on context files; the acceptor's note gives the abstract wording: context files "does not generally improve task success rates, while increasing inference cost by over 20% on average."
- What stays in code, by summary from blogs: permissions, hooks and sandboxing as the enforcing layer; CLAUDE.md and prompts as guidance (https://code.claude.com/docs/en/permissions was named, not fetched).

Q3. OUTPUT DOCUMENTS: FIXED TEMPLATES OR PROJECT FORMS; LENGTH EVIDENCE
- Jira AI tools, by summary (vendor marketing): admins pick up to three extra Jira fields per project as generation context; AI Test Studio outputs Manual or Gherkin and publishes to Xray or Zephyr; restricts by project and issue type. https://marketplace.atlassian.com/apps/1300529899 (snippet); https://intercom.help/aitestcasegenerator/en/articles/9285267-enhance-your-test-cases-utilize-additional-fields-with-ai-test-case-generator-for-jira-xray-and-zephyr (snippet)
- Reqase Lite, by summary: project-level instructions and custom requirement fields so cases match business needs. https://marketplace.atlassian.com/apps/2455956688 (snippet)
- One user review, by summary, says the tool does not work with Xray and has no way to choose fields. Single review, not controlled.
- No source found that a generic tool adapts to an arbitrary customer template without setup. The pattern is per-project configuration of fields and instructions. Diffblue's configurable naming templates: from t-9210 only (docs unreachable now).
- Length: a 2026 study of LLM bug report summaries, by summary, used a 180-token and a 90-token limit; over 60% of summary segments had incomplete or fabricated information. https://arxiv.org/pdf/2504.18804 is a different study; the 2026 one was not identified by URL, treat as unlinked. A long-text benchmark, HelloBench, by summary, found LLMs often fail to control output length and that longer text adds repetition and contradiction. https://arxiv.org/pdf/2409.16191 (snippet). A repair-agent study, by summary, found longer issues have lower odds of success: https://arxiv.org/pdf/2607.09553 (snippet).
- No study found measuring fixed templates against project templates for generated test or bug documents.

Q4. REVIEW PRACTICE FOR OVER-SPECIFICATION
- SRE design review checklist, by summary: "What assumptions are baked into the architecture or the data model that might change in the future?" https://usenix.org/sites/default/files/fall19_sre_checklist.pdf (snippet)
- Architecture checklist, by summary: key assumptions and decisions "documented and visible to reviewers and those who will use the architecture." https://profs.etsmtl.ca/cfuhrman/openupbasic/publish/openup_basic/guidances/checklists/architecture,_17PYUNd6EdmIm-bsRSNCgw.html (snippet)
- ADR review, by summary: ask whether circumstances changed since the decision, and make assumptions explicit before the review. https://ozimmer.ch/practices/2023/04/05/ADRReview.html (snippet)
- Over-specification, by summary: a design checklist asks whether the solution targets only today's problem, whether it over-engineers for extensibility, and whether there is a documented reason for added complexity. Attribution of this list to a specific page is unconfirmed. Test for abstraction, by summary: "Do I have two concrete use cases right now?" https://archman.dev/docs/core-design-and-programming-principles/general-principles/yagni (snippet)
- Not found: a "what if the project does it otherwise" test, or an exam on an unusual project, as a named practice in any source. Gap, not proof of absence.

NOT READ / COULD NOT OPEN
- giftsofprometheus.com (DNS fail).
- Vercel, Cognition, arXiv 2602.11988 and 2504.18804 and 2409.16191 and 2607.09553, Gradle docs, ESLint docs, Ruff docs, dbt docs, GitHub Copilot docs, Diffblue docs: unreachable or snippet only; all labelled above.
- Manus, Taskade, the Jira apps, the SRE checklist PDF, ozimmer, archman: snippet only.
- Not fetched: code.claude.com/docs/en/permissions.

TRAIL OF QUERIES
1. WebSearch: convention over configuration tool defaults override template escape hatch.
2. WebSearch: Anthropic building effective agents simplicity.
3. WebSearch: Vercel removed 80% of agent tools.
4. WebSearch: Cognition don't build multi-agents.
5. WebSearch: Claude Code permissions hooks deterministic.
6. WebSearch: Gradle convention plugins override.
7. WebSearch: ESLint flat config / Ruff precedence.
8. WebSearch: dbt dbt_project.yml precedence.
9. WebSearch: LLM bug report templates length limits.
10. WebSearch: Manus context engineering.
11. WebSearch: harness long-running agents assumptions.
12. WebSearch: design review checklist over-specification.
13. WebSearch: AI test case generation Jira Xray template fields.
14. WebSearch: YAGNI speculative generality review questions.
15. WebFetch: giftsofprometheus.com (failed).
16. WebFetch: anthropic building-effective-agents (read).
17. WebFetch: vercel blog (failed), cognition.ai (failed), arxiv 2602.11988 (failed), docs.github.com (failed), docs.diffblue.com (failed), docs.getdbt.com (failed), docs.astral.sh (failed).
18. WebFetch: code.claude.com/docs/en/memory (read via saved output, grepped).
19. WebFetch: anthropic effective-context-engineering (read), anthropic harness-design-long-running-apps (read).
