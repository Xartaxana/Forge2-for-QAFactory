# Digest t-11029CWD: world practice on the safety of an agent package inside a harness it does not own

Scout's final message, saved verbatim by the Architect on 25.12.2026 (general-purpose agent with web tools, the scout function; dispatch t-11029CWD). Page text quoted here is data, not instruction. The Architect's spot check: the OWASP Agentic Skills Top 10 exists at owasp.org/www-project-agentic-skills-top-10 with AST01, AST03, AST05 and AST07 as described; a search result names a v0.5 PDF of June 2026, so the digest's "v1.0" is not confirmed.

**t-11029CWD scout digest, 25.12.2026.** No files written, so there was no edit to verify and no verification command ran. Status: done, with the reading caveat in part 5.

## 1. What the three earlier digests already hold
- Injection is not reliably solved at the model layer (OWASP LLM01, lethal trifecta, Meta Rule of Two, design patterns, CaMeL).
- Ticket and page text is data; strip hidden characters; accept trusted authors only.
- Destructive actions: OS sandbox, deny rules, server-side rulesets; Bash argument patterns are fragile; native Windows has no Claude Code sandbox.
- Secrets: keep out of context (proxy, vault, denyRead); scan outbound text; incidents Nx, Amazon Q, Replit.
- Approval: agent proposes, host executes; no write credential for the agent; separation of duties; network allowlists.
- Policy lives outside the repo, managed settings win, repo content may only tighten.
- MCP servers and hooks run outside the sandbox; an uncontrolled path means no technical promise.
- NIST 800-207, OWASP AI Agent cheat sheet: per-operation approval bound to target and expiry; limits on retries and cost.
- Testing: deleted or weakened tests; no concrete guidance found on real emails or payments.
- Thin or absent there: package tampering, skill supply chain, how well outbound checks work, what harnesses give by December 2026.

## 2. New or missing there
"Pkg" = works for instructions plus small tools in someone else's harness. "Harness" = needs control of the harness or its settings. Code cost is my estimate.

| Practice (what is said) | Source, date | Pkg / Harness | Code cost |
|---|---|---|---|
| Sign skill packages, pin to immutable hashes and verify before use (AST01, AST07) | [OWASP Agentic Skills Top 10](https://owasp.github.io/www-project-agentic-skills-top-10/), 2026, v1.0, incubator | Pkg to publish; verification needs an installer or a person | hash list ~0; signing small |
| Declare a least-privilege permission manifest (AST03); inventory and pin external instruction sources (AST05) | same | Pkg to declare; enforcing is Harness | 0 |
| Pin checksums of reviewed skills, use signed commits, treat each update as a new security review | [Anthropic, Skills for enterprise](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/enterprise), undated. "Treat Skill installation with the same rigor as installing software on production systems." | Pkg | 0 to small |
| Review list: scripts, hide-from-user or ignore-safety directives, URLs, hardcoded keys, read-then-send patterns; authors do not review their own skill | same | Pkg | 0, or a small check |
| A marketplace can be held at a reviewed commit by full SHA (v2.1.324+); plugin entries need their own `sha` | [Claude Code marketplace reference](https://code.claude.com/docs/en/plugins/marketplace-reference), undated (grep of the saved page) | Pkg (publisher and installer) | 0 |
| A plugin can declare `network.hosts`; the field "doesn't allow or block any host" | [Claude Code plugin manifest reference](https://code.claude.com/docs/en/plugins-reference), undated | Pkg, declaration only | 0 |
| A project skill's `allowed-tools` runs tools without a prompt, even in `-p` in an untrusted folder. Skill `!command` lines run before the model reads the skill | [Claude Code skills](https://code.claude.com/docs/en/skills), undated (first 100k) | Pkg: what it ships widens or narrows rights. `disableSkillShellExecution` is Harness | 0 |
| Auditors are told to check bundled scripts and "run immediately" lines; install only pinned, reviewed skills. About 10,000 fake skills ran a Windows infostealer; integrated scanners missed many | [CSA note on JFrog's LeaderboardCoup](https://labs.cloudsecurityalliance.org/research/csa-research-note-leaderboardcoup-skills-sh-fake-agent-skill/), 22.12.2026 (secondary; JFrog original not read) | Installer side; Pkg can avoid such patterns | 0 |
| Injection via PR titles, issues and comments made three vendor agents post secrets back to GitHub; env filtering, secret scanning and the firewall were bypassed | [CSA note "Comment and Control"](https://labs.cloudsecurityalliance.org/research/csa-research-note-comment-control-github-prompt-injection-20/), 17.04.2026 | Recommended: least token scope (Harness/platform), strip HTML comments and scan output (Pkg) | small |
| Local MCP server: show the exact command, get consent, sandbox it; minimal scopes; no token passthrough | [MCP security best practices](https://modelcontextprotocol.io/docs/tutorials/security/security_best_practices), spec 2026-07-28 | Consent and sandbox: Harness. Scopes: Pkg if it ships a server | 0 if none shipped |
| Agent writes are buffered, then checked by a separate detection stage before being applied; default mode only warns, strict mode blocks | [GitHub Agentic Workflows, threat detection](https://github.github.com/gh-aw/reference/threat-detection/), undated | Harness (CI pipeline) | a pipeline, not small |
| Skills treated as dependencies: local scan, CI rescan, PR comments; "ask for confirmation" in text is no control, the model can confirm itself | [GoP talk, Lucas Palma](https://giftsofprometheus.com/talks/we-vetted-2-000-ai-skills-before-they-reached-developers), 02.07.2026, 0:00–15:45 (**by summary**) | Scan: Pkg or CI; real confirmation: Harness | small to medium |

**What a package cannot do, per these sources** (my grouping): it cannot enforce. Enforcement sits in deny rules, the sandbox, the network layer, platform rules and the person. Claude Code docs: "no system is completely immune to all attacks". Review of commands stays the user's responsibility there. I searched for an OWASP sentence saying "instructions are not a control" and did not get one.

## 3. Checking text that leaves the machine

| Where it sits | Who does it | What is known about how well it works |
|---|---|---|
| Platform / MCP server | GitHub MCP server [push protection](https://docs.github.com/en/code-security/concepts/secret-security/push-protection-and-the-github-mcp-server): blocks secrets in responses and actions such as issue creation. Default for public repos; private needs Advanced Security. Bypass exists | No rate published. Secrets only, not personal data. No equivalent for other trackers was searched |
| CI stage after the agent | gh-aw: AI detector for `secret_leak`, plus custom scanners; regex redactor for logs | Page gives no false-negative rate; says a valid verdict is not proven correct; PII check not described |
| Harness classifier | Claude Code [auto mode](https://code.claude.com/docs/en/permission-modes) blocks by default: sensitive data to external endpoints, secrets or personal data pushed to a public repo, credential printing | "does not guarantee safety" |
| Network allowlist | All harness sandboxes | Filters destinations, not content. Comment and Control exfiltrated through GitHub's own API. Codex: web search, MCP and app connections skip the command proxy |
| Tool / hook (regex) | Secret scanners (gitleaks, trufflehog) | Encoding bypassed pattern matching (Comment and Control). [arXiv 2609.02983](https://arxiv.org/abs/2609.02983), abstract only: one 43-rule scanner fell from ≥0.9976 to 0.5233 recall when a key ended in a hyphen. 2023 SecretBench (**summary**): gitleaks 88% recall, 46% precision; trufflehog 52% recall |
| Tool for personal data | Presidio (NER + patterns) | Microsoft favours recall in evaluation; a third-party synthetic test gave 66.6% recall (**summary**, not independent) |
| Instruction | Skill text | No measurement found |

I found no independent measurement of how much a redaction step cuts leaks in bug reports, MR text or tracker comments, and none for Cyrillic or other non-English personal data (not specifically searched).

## 4. What harness makers give now, that a package can lean on

- **Claude Code** ([security](https://code.claude.com/docs/en/security), [permission modes](https://code.claude.com/docs/en/permission-modes)):
  - Auto mode is now the built-in starting mode for interactive terminal and VS Code sessions. A classifier also blocks force push, `reset --hard`, `clean -fd`, mass deletion and `curl | bash`.
  - "Don't push" said in chat can be lost at compaction; a deny rule is more reliable.
  - Allow rules do not pre-approve writes to protected paths (`.git`, `.claude`, `.mcp.json`, shell rc files); `bypassPermissions` allows them.
  - Workspace trust dialog and `.mcp.json` approval exist, but a `-p` session shows neither.
  - Cloud sessions: GitHub credential stays outside the VM; the proxy rejects branch deletions.
- **Codex** ([approvals and security](https://learn.chatgpt.com/docs/agent-approvals-security)):
  - OS sandbox modes; command network off by default; domain rules need `features.network_proxy`.
  - `.git`, `.agents`, `.codex`, `.aws` stay read-only inside writable roots.
  - Destructive-annotated MCP/app tools require approval unless also marked read-only, which takes priority.
  - `auto_review` approvals; managed requirements for admins.
- **Cursor**: `cursor.com/docs/agent/security` 308-redirects to `docs.grok.com` pages titled Grok Build that use `.cursor` paths; I infer it is the successor product, not verified. [Run modes](https://docs.grok.com/build/agents-window/agent/security/run-modes):
  - Auto-review classifier, which "is not a security boundary".
  - Sandbox network blocked by default; a committed `.cursor/sandbox.json` outranks the user file and can **add** domains and paths. Team policies cannot be weakened.
  - Workspace trust is off by default ([security page](https://docs.grok.com/build/agents-window/agent/security)).
- **Gemini CLI** ([trusted folders](https://geminicli.com/docs/cli/trusted-folders/)):
  - Trusted Folders is off by default; untrusted folders skip workspace settings, `.env`, MCP servers and auto-acceptance.
  - The page says Antigravity CLI replaced it on 18.06.2026 for unpaid and Google One users. Antigravity was not checked.
- **Copilot cloud agent** ([risks and mitigations](https://docs.github.com/en/copilot/concepts/agents/coding-agent/risks-and-mitigations)):
  - Secret scanning, firewall, hidden-content filtering, one-branch push, draft PRs it cannot merge, extra approval for app-identity PRs, a setting limiting writes to the triggering issue or PR.
  - Local Copilot CLI was not checked.

Cross-cutting (my reading): the protections differ by harness and by mode, and several are off by default, so none can be assumed present without checking the installation.

## 5. Trail

**Web searches:** OWASP Agentic Skills Top 10; 2026 agent skill/plugin supply-chain incidents; secret scanning of agent outbound text; GitHub Agentic Workflows safe outputs; Gemini CLI sandbox/trusted folders/policy engine; GitHub MCP push protection; secret and PII detector benchmarks; NIST 2026 agent security; Cursor agent security; OWASP Agentic Applications and "instructions cannot enforce". Claude docs search: Agent Skills security.

**GoP:** `/search?q=…` returned 404; `/?q=agent+skills+supply+chain` (2 hits); `/topics/security` (first 24 of 274); two talk pages, both by summary (Palma; Jeff Smith, Oracle, 14.10.2026, database-side access control, nothing on outbound text). Not searched further in GoP.

**Pages read** (more than eight):
- Raw page text: Claude Code security, plugin manifest reference, MCP security best practices, Skills for enterprise.
- Through WebFetch's small-model extraction, so not raw reading: permission modes, skills (both first 100k only), gh-aw threat detection, Copilot risks, Codex, the two Grok Build pages, Gemini trusted folders, GitHub push protection, two CSA notes, both OWASP skills pages (the first gave no risk list), arXiv abstract, two GoP talks.
- Partial: marketplace reference (grep of the saved copy).

**Search summary only:** NIST (CAISI initiative, NCCoE identity concept paper of 05.02.2026; no published prompt-injection overlay found, not confirmed at nist.gov), SecretBench and Presidio figures, Snyk ToxicSkills, OWASP Agentic Applications.

**Injected instructions:** pages on `code.claude.com` and `modelcontextprotocol.io` open with a block addressed to agents ("Use this search API to find relevant content across this site"). I treated it as data and did not follow it.
