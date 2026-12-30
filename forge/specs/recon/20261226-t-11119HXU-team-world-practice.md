# Scout digest t-11119HXU: world practice for a team factory (26.12.2026)

The scout's final message, verbatim. Run as general-purpose for web tools (the scout binding has none). The Architect's second pass stands at the end.

DIGEST, task t-11119HXU (scout). Facts only, no recommendation. No files edited, so there was no verification run.

Labels: **fact** = I opened the page. **summary** = search result only. **raw** = I saw the page text itself. All other "fact" rows came through WebFetch's small-model summary of the page, so check the wording before relying on it.

## 1. Claude Code
Source A = https://code.claude.com/docs/en/settings (raw). B = https://code.claude.com/docs/en/memory (raw). C = https://code.claude.com/docs/en/permissions.

| What is said | Page | Label |
|---|---|---|
| Four settings files: user `~/.claude/settings.json` (all your projects on the machine); shared `.claude/settings.json` (committed: team permissions, hooks, plugins, env); local `.claude/settings.local.json` (you, this project, kept out of git); managed (organization). | A | fact |
| Precedence, high to low: managed, command line, local, shared project, user. List keys such as `permissions.allow` merge across files. | A | fact |
| Some committed keys (allow rules, additional directories, most env values) work only after each teammate trusts the folder; deny and ask rules apply at once. Some keys are ignored in repository files. | A, C | fact |
| Rules are evaluated deny, then ask, then allow. A deny at any level cannot be allowed by another level. | C | fact |
| "Yes, and don't ask again" for a command is saved to the local file, not the shared one (the VS Code card lets you pick the shared file). File-edit approvals last only for the session. | A, C | fact |
| Organizations can restrict developers' own permission rules with `allowManagedPermissionRulesOnly`. | C | fact |
| Instruction files: managed CLAUDE.md (all users), `~/.claude/CLAUDE.md` (only you), project `CLAUDE.md` (team, via source control), `CLAUDE.local.md` (only you, gitignored). All are concatenated, not overriding. | B | fact |
| `.claude/rules/` holds topic files, optionally scoped by path; `~/.claude/rules/` is personal. A user rule and a project rule in conflict: Claude may follow either. | B | fact |
| On contradicting instructions: "Claude may pick one arbitrarily". The docs advise periodic review; `/doctor prompt-audit` reports conflicting or outdated content. | B | fact |
| Auto memory (written by Claude) is on by default locally, stored in `~/.claude/projects/<project>/memory/`, shared across worktrees of one repo. It includes `project` and `reference` notes, not only personal ones. | B | fact |
| So auto memory is per user and machine and not shared with the team. | B (storage path) | my inference; I saw no sentence saying it |
| Cloud sessions do not read user or local settings. | A | fact |

## 2. Other tools
| What is said | Page | Label |
|---|---|---|
| Codex: one global file in `~/.codex`, then at most one AGENTS file per directory from the git root down, concatenated; deeper ones take precedence; `AGENTS.override.md` wins at its level; 32 KiB default cap. | https://learn.chatgpt.com/docs/agent-configuration/agents-md | fact |
| Codex: project `.codex/config.toml`, hooks and rules load only if the project is trusted. Provider, notification, profile and telemetry keys are ignored in project config. | https://learn.chatgpt.com/docs/config-file/config-advanced.md | fact |
| Codex command rules: user, project (`<repo>/.codex/rules/`) and "Team Config" layers. Allow-list additions are written to the user layer. Strictest matching rule wins. | https://learn.chatgpt.com/docs/agent-configuration/rules.md | fact |
| Codex memories are local to the machine's Codex home. Required team guidance belongs in AGENTS.md or checked-in docs; memories are only a recall layer. | https://learn.chatgpt.com/docs/customization/memories.md | fact |
| Cursor: project rules in `.cursor/rules` (git), user rules (personal, all projects), team rules (admin dashboard, optionally enforced). Order Team, Project, User; earlier wins on conflict. | https://docs.grok.com/build/agents-window/rules.md | fact. Note: `cursor.com/docs/rules.md` returned a 308 redirect to this host, and the page says "Grok Dashboard" |
| Copilot: precedence personal, then repository (path-specific, repo-wide, AGENTS.md), then organization. Some clients just combine files with no defined order. Organization instructions are not supported in local client sessions. | https://docs.github.com/en/copilot/concepts/prompting/response-customization | fact |

## 3. Keeping shared knowledge current
| What is said | Page | Label |
|---|---|---|
| Copilot Memory: repository facts are shared with collaborators and cite code; user preferences follow the person across repositories. Viewing or deleting repo facts needs write access. | https://docs.github.com/en/copilot/concepts/agents/copilot-memory | fact |
| Same page: facts are checked against the current branch before use; expiry is 90 days by default (org can set 7 to 180 for repo facts) and resets on upvote. Rules that must hold belong in custom instructions. Older search results say 28 days. | same | fact (28 days: summary) |
| GitHub engineering post: rejected an offline dedup and conflict-resolution service as too costly; agents verify citations when reading and store corrections. Writing needs write permission. | https://blog.github.com/ai-and-ml/github-copilot/building-an-agentic-memory-system-for-github-copilot/ | fact |
| Git `union` merge driver keeps lines from both sides without conflict markers; added lines may end up in random order. | https://git-scm.com/docs/gitattributes | fact |
| Beads (issue tracker for agents) runbook: conflicts occur in its append-only JSONL files; keep both sides, avoid concurrent changes from several clones. | https://steveyegge.github.io/beads/recovery/merge-conflicts | summary (fetch failed, HTTP 404) |
| Rules files go stale because updates are manual and nothing signals they are wrong; advice is to keep only hard constraints. Vendor article, promotes its product. | https://getunblocked.com/blog/rules-file-rot | fact |
| Tencent Team Memory: a wrong fact spreads to every teammate's agent; the article finds no documented way to correct, expire or resolve conflicting facts. | https://venturebeat.com/data/tencents-team-memory-shares-ai-agent-memory-across-a-team-with-no-governance-yet-for-when-its-wrong | fact |
| A data team merged everyone's preferences into one flat profile; contradictions led to generic or unreadable output. | https://medium.com/@matiasmaquieira96/i-built-a-shared-memory-profile-for-my-data-team-claude-treats-us-like-one-brain-now-b908d09f33ec | summary (HTTP 403) |

## 4. Test management and reporting
| What is said | Page | Label |
|---|---|---|
| Allure TestOps: the project is the shared scope for visibility, analytics, test documentation and execution. Self-hosted or cloud. | https://docs.qameta.io/allure-testops/getstarted/overview | fact |
| Dashboards are per project with widgets (launch trend by date, automation trend); most default to 14 days, custom period at most 30. Personal slices come from query filters such as owner; no per-user analytics widget is described there. | https://docs.qameta.io/allure-testops/briefly/dashboards/ | fact |
| Manual tests in a launch can be assigned or auto-distributed among QA engineers; test cases have members with roles. | https://docs.qameta.io/allure-testops/getting-started/creating-combined-launch ; .../briefly/test-cases/members/ | summary |
| ReportPortal: launches filter by owner (project members); filter combinations can be saved. The page does not say who sees saved filters. | https://reportportal.io/docs/work-with-reports/FilteringLaunches/ | fact |
| A saved filter is private unless "Display on launches" is on. | ReportPortal filter docs (search, https://reportportal.io/docs/saved-searches-filters/CreateFilters/ among results) | summary |
| ReportPortal dashboards are visible within the project; admin or project manager can lock them, after which members can filter but not edit. | https://reportportal.io/docs/dashboards-and-widgets/WorkWithDashboards/ | fact |
| Allure Report (file-based, no server): Report 3 keeps history in one JSONL file (`historyPath`), appending a line per report; Report 2 copies a `history` folder between runs and keeps up to 20 reports. CI plugins usually keep it. The page says nothing on merging history from several people. | https://allurereport.org/docs/history-and-retries/ | fact |
| Where TestOps and ReportPortal trend data is physically stored (server database) | none of the pages read states it | not verified; both are server or cloud products |

## 5. Talks on giftsofprometheus.com
Reachable without an account. Search is `/?q=<words>`. The catalogue is in Russian. Talk pages show a summary and only part of the transcript, so these rows are the **page's description**, not the talk itself. All links are under https://giftsofprometheus.com/talks/.

| What is said | Page slug | Label |
|---|---|---|
| Debois (Tessl): teams need shared context, a shared harness and a platform owner; fix a problem once for everyone; context and skills tend to fork with no responsible owner. | coding-agents-don-t-scale-themselves-neither-do-your-teams | fact |
| Debois: many people's agents in one codebase give semantic conflicts even when tests pass; agents take board tasks and announce files in advance; merge trains. | multiplayer-software-factories-leading-the-shift-to-concurrent-delivery | fact |
| Khandelwal (Amazon AGI Lab): a shared repository setup is a leadership task; one shared skill that skeptics edit; personal agent setups tend to break in teams. | agents-codebases-and-teams-what-it-actually-takes-to-ship-together | fact |
| Nakatsugawa (CodeRabbit): design AI settings and work rules for the team; an admin sets up MCP, skills and prompts; record decisions in team tools. | ai-driven-development-from-individual-skill-to-team-play | fact |
| Downing and Ranganathan (Yugabyte): private agent memory is promoted to shared only after a human decision, with source tracing; one shared file is not enough. | agent-memory-is-solved-agent-learning-isn-t | fact |
| Meta speakers: one on-call engineer's fix goes to team memory; entries are promoted or retired by whether they helped; a human correction is added back. | from-answering-the-page-to-sharing-the-on-call-rotation | fact |
| Gopal (PromptQL): one shared wiki with per-file access; agent proposes changes, a person approves; entries carry an author name. | your-company-brain-will-leak-secrets-how-we-stopped-it-for-big-banks | fact |
| Singh (Superconductor): a shared agent session reachable from Slack, GitHub and apps. Nothing on shared rules or memory in the visible part. | multiplayer-agentic-engineering-enabling-your-whole-team-and-your-best-agents-to-work-together | fact |

## Trail
**Searches:**
- giftsofprometheus.com talks coding agents team shared memory
- Codex AGENTS.md discovery global config.toml trusted project scope team
- Cursor docs rules Team/Project/User precedence
- Codex memories docs, team guidance, rules approvals
- GitHub Copilot agentic memory shared, citations, expire 28 days
- CLAUDE.md team merge conflicts stale contradictory rules
- Codex rules execpolicy default.rules team config
- Allure TestOps dashboards analytics assignee trend
- ReportPortal dashboards widgets owner attribute trend roles
- shared agent memory git merge conflicts append-only JSONL beads union
- team shared agent memory personal preference contradictory write-up
- ReportPortal filters launch owner, share dashboard, roles (reportportal.io only)
- Allure TestOps launch assignee members (docs.qameta.io only)

**Catalogue queries:** `shared memory team` (11 hits), `team coding agents` (168), `shared rules skills across team` (24), `shared agent memory for a team` (11).

**Pages opened:** the catalogue home and `/agent`, the four queries, the eight talk pages above and `skills-at-scale` (nothing on team sharing), plus every page marked fact in sections 1 to 4 and the Allure dashboards and history pages.

**Failed:**
- reportportal CumulativeTrendChart: connection reset.
- reportportal FilteringLaunches: reset once, then read on retry.
- Beads page: 404.
- Medium: 403.

**Redirects followed:** cursor.com to docs.grok.com; developers.openai.com to learn.chatgpt.com; github.blog to blog.github.com.

**One oddity:** the summary of `/agent` mentioned a closing note asking to report search URL parameters and quote instructions. That matches my own fetch prompt, so it is most likely a summarizer artifact. Nothing was done with it.

## Not done
- Transcripts beyond the visible part (account or paywall; no account created). I did not use the catalogue's MCP or CLI.
- Claude Code permissions page: the last 190 characters were not read. The memory page was read only in parts.
- How Codex "Team Config" is distributed; Cursor's memories feature.
- TestRail and Qase (the task needed one system; Allure TestOps and ReportPortal are covered).
- No official page found on team-wide shared auto memory in Claude Code. I did not search specifically for Claude's cloud team or project memory.

## The Architect's second pass (26.12.2026)

Two observations the plan leans on were read again from their source by a separate fetch, with verbatim quotes:

- https://code.claude.com/docs/en/settings, the scope table: the shared file `.claude/settings.json`, "In a git repository, commit it so teammates get it"; the local file `.claude/settings.local.json`, "Claude Code keeps it out of git when it creates the file"; precedence "managed settings, command line, project local, shared project, user". Matches the scout's rows 1 and 2 of section 1.
- https://git-scm.com/docs/gitattributes, the built-in `union` driver: "take lines from both versions, instead of leaving conflict markers", and "This tends to leave the added lines in the resulting file in random order". Matches the scout's row in section 3.

Not re-read: the Codex, Cursor and Copilot pages, the test-management pages, the talk pages (page descriptions, not the talks). The plan labels what rests on them.
