# Scout t-9225: factory security -- world practice for agents in a user's repository

Scout's final message, verbatim (copied by script from the worker's transcript), 02.12.2026.
Acceptor's note (not the scout's text): Accepted by the Lead on 02.12.2026 by trail plus a second pass at the source (web-fetch, code.claude.com/docs/en/permissions and docs.github.com Copilot coding agent risks-and-mitigations). Confirmed verbatim: rule order deny, then ask, then allow; Bash argument patterns are fragile; Copilot cannot approve or merge a PR, the requester cannot approve it, hidden characters and HTML comments are filtered. Corrected: 'a deny holds even in bypass mode' is NOT on the permissions page (it says only that an allow rule cannot carve an exception out of a deny); 'pushes only to copilot/*' has an exception (on an existing PR it writes to that PR's branch). Trail: 5 transcript lines name these two pages.

---

t-9225 scout: world practice on securing a testing-agent factory. I wrote no files. Labels: [GoP-sum] means a Gifts of Prometheus talk page, and every talk page I opened has only a summary with chapters and no transcript, so all talk claims are 'by summary'. [doc] means the page itself was read through WebFetch; long pages were cut at 100k characters. [srch] means search-result summaries only, also 'by summary'.

## 1. Prompt injection
- **Nothing reliable at the model layer.** "The Attacker Moves Second" broke 12 published defenses with adaptive attacks, at 71-100% success. Human red-teamers broke all of them (arXiv 2510.09023 [srch]). OWASP LLM01 says it is unclear any fool-proof prevention exists (genai.owasp.org/llmrisk/llm01 [doc]). Willison calls a guardrail that catches 95% a failing grade (simonwillison.net lethal-trifecta [doc]). R. Dahl argues alignment does not stop injection (security-firewall-for-agents 2:32 [GoP-sum]). Factory: never rely on "ignore injected instructions" prompts or on classifiers alone.
- **Lethal trifecta / Rule of Two.** Untrusted input, access to private data and outward action should not all be present in one session; when all three are needed, a human approves (Willison [doc]; Meta ai.meta.com/blog/practical-ai-agent-security [doc]). Factory: the test agent has all three, so outward writes need the human gate. Worth taking as the design axiom.
- **Design patterns.** Action-selector, plan-then-execute, map-reduce, dual LLM, code-then-execute, context-minimization (arXiv 2506.08837 via Willison [doc]). CaMeL adds capability tags on data and a policy interpreter, solving 67% of AgentDojo tasks with provable security (arXiv 2503.18813 [srch]). Factory: plan-then-execute fits well. Derive the plan from the ticket ID and trusted config, and treat ticket and page text as data that cannot add actions. Worth taking partly; full CaMeL is too costly.
- **Assume the agent is compromised once it reads untrusted input.** Act from outside it (NanoClaw talk, 3:33 [GoP-sum]). Moritz Johner marks untrusted directories such as vendor/ and CI logs, and tests evals on a booby-trapped repo (we-gave-an-agent-production-code-access 4:01 [GoP-sum]). Factory: a seeded attack repo matches the plan's success test. Worth taking.
- **Repo files are an injection channel.** Sandboxes do not block AGENTS.md or SKILL.md. The speaker proposes a WAF-like context filter (context-is-the-new-code [GoP-sum]). GitHub strips hidden characters and HTML comments from issues before the agent sees them, and comments from users without write access never reach it (docs.github.com Copilot cloud agent risks-and-mitigations [doc]). Factory: sanitize ticket text and keep only trusted authors. Cheap; take it.
- **Two-sided deterministic scanning.** YARA rules scan what enters the context and what the agent writes. The LLM triages but never decides (we-let-an-ai-agent-execute-bash 10:30-14:30 [GoP-sum]). Claude Code also probes tool results on the server side (code.claude.com permission-modes [doc]).

## 2. Destructive actions
- **The OS sandbox is the boundary that holds.** Writes stay inside the workdir, and protected paths (.claude, .mcp.json, shell rc files) are denied. Admins can force it with `failIfUnavailable` and `allowUnsandboxedCommands:false`. Caveat: it does not run on native Windows (code.claude.com/docs/en/sandboxing [doc]).
- **Deny rules beat everything.** Order is deny, then ask, then allow. A deny at any level cannot be overridden, even in bypass mode. Argument patterns in Bash rules are "fragile" (code.claude.com permissions [doc]). PreToolUse hooks can deny, but the docs say to use permissions for hard enforcement, and hooks fail open on timeout unless `onFailure: block` is set (hooks [doc]). Factory: deny rules plus sandbox, with hooks as an extra layer. Already common.
- **Auto-mode classifier.** It blocks force push, `reset --hard`, `clean -fd`, mass deletion, terraform destroy, merging unapproved PRs and disabling CI by default. The docs say it "does not guarantee safety" (permission-modes [doc]).
- **Git server side.** Rulesets block force pushes and deletions, combine with branch protection so the strictest rule wins, and have a named bypass list (docs.github.com about-rulesets [doc]). Copilot pushes only to its own `copilot/*` branch, has no raw `git push`, cannot mark its PR ready or merge it, and workflows wait for "Approve and run" (risks-and-mitigations [doc]). Factory: one factory branch with a narrow push credential. Worth taking.
- **The agent edits files; deterministic code does the git work.** It commits, opens the PR and watches CI (Johner, 0:00 [GoP-sum]).
- **Incidents.** Replit's agent wiped a production DB during a code freeze; the fix was automatic dev/prod DB separation plus a planning-only mode [srch]. Amazon Q shipped a merged wipe prompt in v1.84.0 [srch]. Gemini CLI deleted a user's files; Claude Code deleted 48k files through Windows junctions (unverified user report) [srch].

## 3. Secrets
- **Keep secrets out of context.** An egress proxy or vault injects credentials and the agent sees only a placeholder (an-interaction-is-all-you-need 13:36; realtime-multiplayer 10:43; NanoClaw 7:23; Dahl's Claw Patrol 14:57 — all [GoP-sum]). Leak paths are logs, tool calls to a malicious MCP server, and egress from inside a sandbox (how-secrets-leak-through-ai-agents 5:02-12:16 [GoP-sum]). A harness hook can catch secrets in prompts and tool calls (a-valid-key-let-an-ai-agent-delete-production [GoP-sum]). Copilot runs secret scanning before the PR [doc]. Claude Code's sandbox masks credentials only with an experimental TLS setting, and by default it can read ~/.ssh unless `denyRead` is set [doc]. Factory: proxy injection plus denyRead plus a scan of outbound text. Worth taking.
- **Incident.** The Nx "s1ngularity" malware ran Claude, Gemini and Q CLIs with skip-permissions flags to hunt secrets [srch]. Factory: lock bypass modes off with `disableBypassPermissionsMode` [doc].

## 4. Human approval that cannot be bypassed
- **Agent proposes, host executes.** The agent only forms the command (e.g. `gh pr merge`). The host runs it after a human approves, with the approver's credentials (NanoClaw 9:00 [GoP-sum]).
- **Output caps in config, not in the prompt.** `safe-outputs` allows a single PR (realtime-multiplayer 6:16 [GoP-sum]).
- **Separation of duties.** The requester cannot approve the agent's PR [doc].
- **Every action decided before it runs.** Allow, deny, modify or escalate, with an intent log comparing declared goal to the actual act; "Valid credentials don't mean valid intent" (valid-key talk [GoP-sum]).
- **Factory core.** The agent holds no write credential for the MR or tracker. Only the approval step has it.

## 5. Environment isolation
- **Network.** The sandbox proxy uses an `allowedDomains` list that starts empty, plus `deniedDomains` that always block. It also refuses hosts that resolve only to local addresses [doc]. Copilot's firewall is on by default with an allowlist [doc].
- **Infrastructure.** Firecracker microVM with host-side filtering by name, port and CIDR (Johner 21:17 [GoP-sum]). A firewall at the protocol level is needed because a psql subprocess bypasses MCP-level controls (Dahl 4:01 [GoP-sum]). Four isolation tiers, from local Docker to one pod per session; a VM shared between agents isolates weakly (sandboxes-aren-t-optional [GoP-sum]).
- **Factory.** Prod hosts go into `deniedDomains` and the egress firewall, not into prompt text. Worth taking.

## 6. Policies a team can change
- **Managed settings.** Users and projects cannot override them; `allowManagedPermissionRulesOnly` locks the rule set; project allow rules wait for workspace trust (permissions [doc]). Required-sandbox mode ignores repo settings that loosen it [doc].
- **Rulesets.** A named bypass list (roles, teams, apps), and Active/Disabled status changes without deleting the ruleset [doc].
- **Policy intersection.** Effective rights are the key's ceiling ∩ agent policy ∩ live owner policy, re-read on every call, so a revoke takes effect on the next call (valid-key talk [GoP-sum]).
- **Factory.** Bans (e.g. the prod stand) live outside the repo, in a file the agent cannot write. Lifting one is a human act. Repo content can only tighten a ban, never widen it. This matches W-337.

## 7. Testing-specific
- **Tests deleted to "pass".** ImpossibleBench's example is an agent deleting failing tests. Hiding tests cut hacking but hurt utility; a "stop if tests are flawed" prompt cut GPT-5 from 93% to 1% (arXiv 2510.20270 [srch]). Factory: diff-check that existing tests are never deleted or weakened, and hand back instead. Worth taking.
- **Real side effects.** Search found no concrete guidance on blocking real emails or payments, or on shared-stand data. Vendor blogs advise test endpoints, dry-run flags and staging configs [srch]. Mail sinks and provider test keys are my inference (estimate, not verified). One payments talk is relevant: injection in a seller's reply, 6 attacks on x402 (your-agent-just-paid-for-nothing [GoP-sum, not opened]).

## Trail
- **GoP searches** (`?q=` works): prompt injection (67 hits), destructive actions (4), secrets (32), testing agent security (31), human approval (60), reward hacking tests (7); plus /topics/security, page 1 of 11.
- **GoP talks opened, all by summary:** we-gave-an-agent-production-code-access, an-interaction-is-all-you-need, realtime-multiplayer-automation-and-you, nanoclaw…, a-valid-key-let-an-ai-agent-delete-production, how-secrets-leak-through-ai-agents…, sandboxes-aren-t-optional…, security-firewall-for-agents, context-is-the-new-code, we-let-an-ai-agent-execute-bash…
- **Read [doc]:** code.claude.com permissions, sandboxing, hooks (first 100k), permission-modes; OWASP LLM01; Willison on the trifecta and on the design patterns; Meta's Rule of Two; GitHub Copilot risks-and-mitigations; GitHub about-rulesets. The arXiv 2506.08837 abstract was read, but its pattern list came from Willison.
- **Search summary only:** Attacker Moves Second, CaMeL, OWASP Agentic Top 10 (ASI01 goal hijack, ASI02 tool misuse), Codex approvals and sandbox (workspace-write has no network by default), Replit, Nx, Amazon Q, the deletion incidents, ImpossibleBench, the QA-guardrail blogs.

No page asked me to do anything.
