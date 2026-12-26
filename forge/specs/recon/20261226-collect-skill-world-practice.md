# Scout digest t-11121CWD: world practice of bringing reports about a tool back to its makers (26.12.2026)

Saved verbatim by the Architect from the worker's hand-back. The scout ran as a general-purpose worker on the scout's model, for its web tools.
The Architect's own check of one observation: https://nextjs.org/telemetry opened 26.12.2026; the page says that with NEXT_TELEMETRY_DEBUG=1 the data is not sent and is only printed to stderr. The digest's row holds.

t-11121CWD scout digest. Read-only web recon. No local files read or written, no accounts, no installs, no project terms sent (queries were general words only). Nothing edited, so no verification run applies. journal.py not run.

Method note: WebFetch returns a small-model summary of each page, so wording is not verified verbatim. I used no quotes. "read" = page opened and its answer taken from that fetch; "by summary" = only a search-result snippet or a fetch note, not the page itself.

Catalogue (giftsofprometheus.com): reachable, Russian-language, 1,811 talks, search box with ?q= parameter. Hits: "телеметрия" 23 results, "диагностика" 12, "обратная связь агент" 99. No talk is primarily about support bundles, bug-report upload, or crash grouping for tools. Talk pages were not opened individually; talk facts below are from listing snippets.

## (a) How a tool in many projects brings problem reports and usage facts back

| What is done | Source | read / summary |
|---|---|---|
| Claude Code: /feedback, /bug and /share send a copy of the full conversation history, code included, to the maker over TLS; the user picks history scope before submitting (current session by default, or 24 h / 7 d of the project's sessions); optional public GitHub issue; opt-out variable DISABLE_FEEDBACK_COMMAND. Separate metrics and error-report channels. | https://code.claude.com/docs/en/data-usage | read |
| Codex CLI: /feedback on by default for local clients; anonymous usage and health data sent to OpenAI by default; config sections [feedback] and [analytics] with enabled=false turn them off; OpenTelemetry export off by default. | https://learn.chatgpt.com/docs/config-file/config-advanced | read |
| Aider: opt-in anonymous analytics (LLMs used, token counts, edit formats, command use, exceptions/errors) sent to PostHog; optional local JSONL log. | https://aider.chat/docs/more/analytics.html | read |
| Homebrew: anonymous analytics, opt-out; `brew gist-logs` uploads a failed formula's build logs plus config, brew doctor and tap output to a gist (needs a GitHub token with gist scope). | https://docs.brew.sh/Analytics ; https://docs.brew.sh/rubydoc/Homebrew/Cmd/GistLogs.html | read |
| Next.js: opt-out telemetry (command, version, machine info, plugins, build duration, page count; MCP tool names and counts in dev). | https://nextjs.org/telemetry | read |
| VS Code: Help > Report Issue (or "Help: Report Issue...") helps add environment details and routes the report to the right repo. Pre-filled version, extension list and system info: by summary of a VS Code issue body only. | https://github.com/microsoft/vscode-wiki/blob/main/Submitting-Bugs-and-Suggestions.md | read (routing); by summary (pre-fill contents) |
| Firefox crash reporter: submitted and unsubmitted reports both listed in about:crashes; submitted reports stored on crash-stats. | https://source.firefox.dev/docs/crash-reporting/index.html | read |
| Replicated / troubleshoot.sh support bundle: an operator runs collection; the bundle leaves the cluster only if the customer shares the tar.gz. | https://docs.replicated.com/vendor/preflight-support-bundle-about | read |
| Ubuntu apport: crash-report default is Manual, user can open Show Details before sending. | https://ubuntu.com/project/docs/contributors/debugging/apport/ | by summary (search snippet only) |
| Gemini CLI: a bugCommand config setting, default is a GitHub issue template URL. No official page opened; a third-party mirror of the config doc was seen in search. | none verified | by summary, unverified |
| flutter doctor: "Show[s] information about the installed tooling." Page is silent on upload, telemetry, or verbose output. | https://docs.flutter.dev/reference/flutter-cli | read (nothing found) |
| troubleshoot.sh CLI: collection by spec file; no upload path described on the pages reached (its own docs and redactor pages were 404 or did not answer). | https://troubleshoot.sh/docs/ | read (nothing found) |

## (b) How a bundle is redacted before it leaves, and who checks it

| What is done | Source | read / summary |
|---|---|---|
| sos clean / mask: obfuscates hostnames, IPv4/IPv6, MACs, keywords and usernames (extras via --keywords, --usernames, --domains); private keys always removed; the same value maps to the same replacement; mapping file kept private by the administrator. Review advised only for archives that keep binary files. | https://mankier.com/1/sos-clean | read |
| sos clean (Red Hat docs): cleaned copy is named so it is identifiable; mapping file written next to the archive. The Red Hat page returned 403 on fetch. | https://docs.redhat.com/ko/documentation/red_hat_enterprise_linux/10/html/getting_the_most_from_your_support_experience/cleaning-an-sos-report | by summary |
| Replicated: built-in redaction of passwords, API token environment variables, AWS credentials, database connection strings and URLs with credentials; custom redactors for bundles only. The page does not say the customer reviews the bundle before sharing. | https://docs.replicated.com/vendor/preflight-support-bundle-about | read |
| troubleshoot.sh redactor list: redactor pages returned 404. Search summary: a known issue where files are not written back when a redactor errors. | https://github.com/replicatedhq/troubleshoot/issues (search result only) | by summary |
| Claude Code: feedback archive redacts API-key and token patterns; error reports redact known secret patterns, file paths and emails before leaving the machine. The /feedback transcript itself is not redacted. | https://code.claude.com/docs/en/data-usage | read |
| Aider: states it never collects code, chat messages, API keys or personal information; identifiers are a random UUID4. | https://aider.chat/docs/more/analytics.html | read |
| Homebrew: records command and option names, not values; one config variable's name and state for some commands; no user identifier or IP field; 365-day retention. | https://docs.brew.sh/Analytics | read |
| Sentry: data-scrubbing overview only; the page lists options (default scrubbing, advanced scrubbing, attachment scrubbing) but no rules and no user-review step. | https://docs.sentry.io/security-legal-pii/scrubbing/ | read (no rule detail) |
| Ubuntu apport: community bug reports say the preview cannot be edited before sending. | https://bugs.launchpad.net/ubuntu/+source/apport/+bug/467872 (search result) | by summary |

## (c) How consent is taken: preview, opt-in, who presses send

| What is done | Source | read / summary |
|---|---|---|
| Claude Code: nothing is uploaded from the transcript-share prompt unless the user selects Yes; declining or "Don't ask again" are separate choices; the /feedback dialog lets the user choose history scope before submitting. | https://code.claude.com/docs/en/data-usage | read |
| Aider: asks on first enabling, default Yes; may ask a random subset of users when no flag is given; answering no disables permanently; `aider --analytics-disable` once. | https://aider.chat/docs/more/analytics.html | read |
| Codex: /feedback on by default; config disables it. A commit in the source (not official docs) shows an upload-consent popup; by summary only. | https://learn.chatgpt.com/docs/config-file/config-advanced | read (default and off-switch); by summary (popup) |
| Next.js: opt-out. NEXT_TELEMETRY_DEBUG=1 prints events to stderr instead of sending them; `next telemetry disable` or NEXT_TELEMETRY_DISABLED=1. | https://nextjs.org/telemetry | read |
| Homebrew: shows a notice before enabling analytics so the user can opt out before any event; HOMEBREW_ANALYTICS_DEBUG=1 prints the request, and debug mode still sends. | https://docs.brew.sh/Analytics | read |
| Firefox: about:crashes shows both sent and unsent reports; the page does not describe the send prompt. | https://source.firefox.dev/docs/crash-reporting/index.html | read (prompt not described) |
| Ubuntu apport: default Manual, user can view Show Details before sending. | https://ubuntu.com/project/docs/contributors/debugging/apport/ | by summary |
| flutter doctor: no consent information on the page. | https://docs.flutter.dev/reference/flutter-cli | read (nothing found) |

## (d) How reports are grouped into a ranked list

| What is done | Source | read / summary |
|---|---|---|
| Sentry grouping: events with the same fingerprint form one issue; default fingerprint from application stack frames, then exception type and value, then message; custom fingerprint rules; grouping strategy versions that apply only to new events; AI-assisted merge of semantically similar new hashes. | https://docs.sentry.io/product/data-management-settings/event-grouping/ | read |
| Sentry issue page: header shows lifetime "seen" and "users affected" totals; the sort is on the issues list, not this page. | https://docs.sentry.io/product/issues/issue-details/ | read |
| Sentry issues list: sort by Events or Users, default Last Seen; new issues get a recency boost halving every 12 h; community thread says frequency uses lifetime totals. | https://docs.sentry.io/product/issues (search result); https://forum.sentry.io/t/feature-request-sort-by-frequency-over-last-x-days/8411 | by summary |
| Sentry CLI: issue list `--sort freq` and `--sort user`, default 90-day window. Third-party page. | https://www.mintlify.com/getsentry/cli/commands/issue/list | by summary |
| Firefox / Mozilla crash-stats: "topcrashes" for each release grouped by signature. | https://source.firefox.dev/docs/crash-reporting/index.html | read |
| Mozilla crash-stats dashboard lists the top 100 crashes by OS; Socorro top-crashers wiki returned an access-denied page. | https://wiki.mozilla.org/Socorro/SocorroUI/Top_Crashers (denied) | by summary (metrics blog) |
| sos, Replicated, Next.js, Homebrew, Claude Code, Aider, Codex: no ranking or grouping mechanism on the pages read. | see the pages in (a) | read (nothing found) |

## (e) How tools for coding agents collect what the agent lacked or where it was sent back

| What is done | Source | read / summary |
|---|---|---|
| Claude Code: /feedback, /bug and /share go through one path with full history; a session-quality rating prompt records only the rating; a transcript-share follow-up uploads the transcript (secret patterns redacted) only on Yes. | https://code.claude.com/docs/en/data-usage | read |
| Codex: /feedback with feedback ID (community post, by summary); OpenTelemetry logs, opt-in, record tool approvals and results; prompts are logged by length only, content redacted unless enabled. | https://learn.chatgpt.com/docs/config-file/config-advanced | read (OTel); by summary (feedback ID) |
| Aider: logs which commands, edit formats and LLMs are used, and exceptions; per-session local log optional. | https://aider.chat/docs/more/analytics.html | read |
| Next.js MCP dev tools: counts of which MCP tools were invoked, with no arguments. | https://nextjs.org/telemetry | read |
| Talks catalogue, search "обратная связь агент" (99 hits) and "диагностика": a talk says a coding agent needs feedback from a browser or curl to check its own work; a talk on software factories says a triage agent's decisions are read and rating and comment signals are collected. Listing snippets only. | https://giftsofprometheus.com/?q=%D0%BE%D0%B1%D1%80%D0%B0%D1%82%D0%BD%D0%B0%D1%8F%20%D1%81%D0%B2%D1%8F%D0%B7%D1%8C%20%D0%B0%D0%B3%D0%B5%D0%BD%D1%82 | read (listing), by summary (talk content) |

## patterns seen in more than one source
- Opt-out by default is the common case (Claude Code, Codex, Homebrew, Next.js); opt-in is the exception (Aider, Codex OpenTelemetry). Read on 4+ sources.
- A debug or dry-run variable shows the exact payload before or instead of sending: Next.js (NEXT_TELEMETRY_DEBUG) and Homebrew (HOMEBREW_ANALYTICS_DEBUG).
- Two channels are split: counts and metadata (Next.js, Homebrew, Aider, Claude Code metrics) versus an explicit transcript or log channel that the user must choose (Claude Code /feedback, Codex /feedback).
- Each channel has its own off-switch (Claude Code separate variables plus a master switch; Codex per-section config; Homebrew and Next.js commands).
- Redaction is a pattern list (secrets, credentials, IPs, usernames, emails, paths); none of the read pages says the user reviews the final bundle before sending, except sos's advice for binary files.
- Grouping is by a signature or fingerprint with counts: Sentry fingerprints and Mozilla crash-stats signatures.

## gaps
- Redactor lists for troubleshoot.sh and the Red Hat sos page were not read (404 and 403).
- Ubuntu apport, Gemini CLI, Sentry sort options and the Codex feedback popup rest on summaries or secondary sources.
- The talks catalogue gave listing snippets only; no talk page was opened.

## verdict (for the Architect)
Each of the five questions has at least two sources, most of them read. Every row above is labelled read or by summary. This digest states no view on what forge 2 should build.

## trail
Queries (WebSearch, standard mode):
1. giftsofprometheus talks search
2. sos report --clean obfuscate option sosreport documentation
3. troubleshoot.sh redactors built-in redactors support bundle
4. Claude Code /bug command what is sent telemetry opt-out docs
5. VS Code "Report Issue" command diagnostics system info extensions attached
6. brew gist-logs command Homebrew gist upload build logs
7. Mozilla Socorro crash signature bucketing crash-stats top crashers
8. Ubuntu apport bug report preview before sending data privacy
9. Gemini CLI /bug command what information is collected privacy docs
10. OpenAI Codex CLI /feedback command upload logs consent
11. Sentry issues list sort by events users frequency "issue stream" docs
12. Sentry grouping-related search via docs pages (see opened list)

Pages opened and read (WebFetch):
- https://giftsofprometheus.com (home) ; ?q=телеметрия ; ?q=диагностика ; ?q=обратная связь агент
- https://troubleshoot.sh/docs/ ; https://troubleshoot.sh/docs/analyze/ (not redaction)
- https://www.sos.org/ (wrong site: unrelated organisation; disregarded)
- https://nextjs.org/telemetry
- https://docs.flutter.dev/reference/flutter-cli
- https://docs.brew.sh/Analytics
- https://docs.brew.sh/rubydoc/Homebrew/Cmd/GistLogs.html
- https://develop.sentry.dev/sdk/event-payloads/ (no answer on user review)
- https://docs.sentry.io/product/data-management-settings/event-grouping/
- https://docs.sentry.io/product/issues/issue-details/
- https://docs.sentry.io/security-legal-pii/scrubbing/
- https://code.claude.com/docs/en/data-usage (read after a docs.anthropic.com redirect)
- https://mankier.com/1/sos-clean
- https://docs.replicated.com/vendor/preflight-support-bundle-about
- https://aider.chat/docs/more/analytics.html
- https://learn.chatgpt.com/docs/config-file/config-advanced (after developers.openai.com redirect)
- https://source.firefox.dev/docs/crash-reporting/index.html (after firefox-source-docs redirect)
- https://github.com/microsoft/vscode-wiki/blob/main/Submitting-Bugs-and-Suggestions.md
- https://github.com/microsoft/vscode/wiki/Issue-Reporting (wiki home only, no answer)

Pages that failed or returned nothing usable:
- https://sos.readthedocs.io/en/latest/ and /cmdline.html (404)
- https://troubleshoot.sh/docs/analyze/redactor/ (404)
- https://docs.redhat.com/en/.../cleaning-an-sos-report... (403)
- https://code.claude.com/docs/en/bug-reporting (404)
- https://wiki.mozilla.org/Socorro/SocorroUI/Top_Crashers (access denied)
- https://docs.anthropic.com/en/docs/claude-code/bug-reporting (redirect, followed above)

Pages known only from search snippets (by summary): ubuntu.com apport docs; Sentry docs issues page; forum.sentry.io feature-request thread; Mintlify Sentry CLI page; Launchpad apport bug 467872; Gemini CLI config mirror; Codex community feedback post.
