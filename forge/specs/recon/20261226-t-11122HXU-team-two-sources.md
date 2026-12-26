# Scout digest t-11122HXU: Pi Roam and SpannerCG, how they make people and agents work together (26.12.2026)

The scout's final message, verbatim, taken from its transcript by a script. Run as general-purpose for web tools. The Architect's second pass stands at the end.

t-11122HXU, scout digest. Done for both sources; facts only. Labels: **F** = read in the page or file itself (raw text, or the lines a grep returned). **S** = by summary. **P** = promised or planned, not seen built. Verification after the last step: the table names of both SpannerCG schemas were re-listed, with 0 tables named claim/lease/session/agent/task/message (positive control: the registry schema matches heartbeat/epoch 4 times). Versions re-read: SpannerCG 0.1.19, Pi Roam 1.12.0.

Paths: `R:` = github.com/earendil-works/pi/blob/main/apps/roam/ ; `S:` = github.com/cloudspannerecosystem/spannercg/blob/main/

# 1. Pi Roam (https://pi.dev/roam)

| what is said | page or file | F/S |
|---|---|---|
| **a)** A shared space to build software or agentic apps (coding agent, shared mail and calendar, a game) and use it together. Maker: Earendil Inc. Calls itself alpha, open source | pi.dev/roam; LICENSE | F |
| a) One "Pi" per person: a server on that person's machine, one worker process per session, everything else is plugins on two libraries, Chord (objects, store) and Durable (agent runtime) | R:docs/README.md, R:README.md | F |
| **b)** Others join one person's Pi by invite; it is not a sync between per-person copies. Shared: places (workspaces), sessions and their transcripts, markdown documents, canvas boards, roles | R:docs/things.md, R:plugins/sign-in/README.md, plugin list in R:README.md | F |
| b) Per person: preferences, read marks, chat-mode choice (per person, session and device), composer draft (per device), own sign-ins | R:plugins/sessions/README.md, R:docs/sessions.md | F |
| b) Per machine: config (`pi.json`, plugins), data, logs, cache. Agents' files (AGENTS.md, mcp.json, skills, prompts) sit in `~/.config/pi` on each machine the agents work on. A session can be Private | R:README.md | F |
| **c)** The state is on the owner's server, in local SQLite stores in the data directory. One `ThingsStore` owns the permission and things tables and is their only writer. A search index is in `server/search.sqlite` | R:docs/things.md, R:README.md | F |
| c) Nothing has to be paid for. Radius is an optional paid Earendil service for remote access and sharing; no price was seen | pi.dev/roam | F |
| c) Backup plugin has a Radius target | R:plugins/backup/README.md (grep) | F |
| **d)** Server writes are transactions; the permission check runs inside the commit step, so a write does not land on access that changed meanwhile | R:docs/things.md | F |
| d) A session's model choice: of two changes at once, the last wins | R:docs/sessions.md | F |
| d) Markdown documents: one live text edited by people and agents at once, named cursors, no versions and no Save. The merge algorithm was not found in what I read | R:plugins/markdown-documents/README.md | F |
| d) Locks: `server.sock` is the lock against a second server on the same directory; a session worker takes a `processLock` before opening its store, so a successor waits | R:docs/base.md | F |
| d) Chord has a `sync` module marked experimental: a store's outbox commits are uploaded to a remote and applied on another copy. Directory-backed implementations are "for development and tests". Whether Roam uses it was not checked | github.com/earendil-works/pi/blob/main/packages/chord/README.md | F |
| **e)** A person signs in per browser or device with a token, shown once and stored as a hash; no cookie. Owner link: one use, 10 minutes. Invite link: makes a new person who types their own name, so the name is a label and access comes from holding the link | R:plugins/sign-in/README.md | F |
| e) Through the Radius relay, a token signs in only as the identity the relay verified | same | F |
| e) Local command channel sends no token: the trust boundary is the OS user | R:README.md | F |
| e) Agents act as a session's agents with their own roles. Agent messages carry a sender block naming the session. The server records the admitted person as an input's author | R:plugins/agent-to-agent/README.md, R:docs/sessions.md | F |
| e) Roles: Viewer, Participant, Editor, Admin (and None); a role at a place applies to everything below unless it is Private | docs.earendil.com/pi/latest/roam | S |
| **f)** "Who is here": presence, one entry per open tab. Nothing is stored or timed; a closed tab, dropped link or lost access removes the person | R:plugins/sessions/presence.ts, R:docs/sessions.md | F |
| f) Canvas shows who has a board open, plus cursors | R:README.md | F |
| f) Messages to a busy agent queue (follow-up); only the sender takes a queued message back; Stop returns queued typed messages to their authors' composers | R:plugins/sessions/README.md | F |
| f) Agent-to-agent: a session's agent can send, ask (answer), stop and list other sessions' agents, within an "agent network" of a place and the target's inbox setting (`open` or `replies`) | R:plugins/agent-to-agent/README.md | F |
| f) Holder disappears: a worker crash or lost link fails the session until a retry or apply; the supervisor restarts a crashed server | R:README.md | F |
| f) No task claim or lease of a work item between people or agents was found. This is limited to the files listed in the Trail, not the whole repo | | not found |
| **g)** Needs Node 26.15.1+ and a browser with the Navigation API; run as a desktop app or a server on an always-on machine; reach it through your own tunnel/proxy or Radius. Listens on 127.0.0.1 by default | R:README.md, pi.dev/roam | F |
| g) Others need network access to the owner's server. Full offline behaviour of a second person was not described (there is no local replica in what I read). Models need a provider sign-in | R:README.md | F |
| g) Windows is "in progress" (ERNDL-1059): it runs, but SSH hosts refuse | R:README.md | F |
| **h)** MIT, (c) 2026 Earendil Inc. Package version 1.12.0, while the page says alpha. Latest monorepo release v1.12.0 on 2026-12-25; last commit under apps/roam 2026-12-26. 129,834 stars and 16,894 forks are for the whole `earendil-works/pi` monorepo, not Roam | LICENSE, R:package.json, GitHub API | F |
| h) The Durable library under it states it is experimental and its API changes without notice | packages/durable/README.md | F |

# 2. SpannerCG (https://github.com/cloudspannerecosystem/spannercg)

| what is said | page or file | F/S |
|---|---|---|
| **a)** A shared **code graph** for a team, served from Google Cloud Spanner: a platform team indexes each repo once, engineers' agents read it over MCP. Problem: no local indexing or per-repo setup; source, call paths, blast radius in one call | S:README.md | F |
| a) Repo is in the `cloudspannerecosystem` org, file headers are Copyright 2026 Google LLC; derived from CodeGraph by Colby Mchenry (MIT) | S:README.md, schema headers | F |
| **b)** Shared: the graph of the last indexed commit and a catalog of repos. **Not** shared: working tree and uncommitted changes. Nothing about tasks, notes, agent memory or who is working | S:using-spannercg.md, schemas | F |
| b) Per machine: `~/.config/spannercg/config.json` (`%APPDATA%\spannercg` on Windows), coordinates only; credentials stay with gcloud. Committed to the repo: `spannercg.json` (repoId, exclude patterns) | S:using-spannercg.md, S:repo-management.md | F |
| b) Two roles: platform team writes, engineers only read | S:README.md | F |
| **c)** Cloud Spanner: one `codegraph-registry` catalog database plus one `cg-<repo>` database per repo; Enterprise edition instance, 1 to 3 nodes, paid Google Cloud. Or local Spanner Omni in Docker, meant for single-machine experimentation, not team use | S:README.md, S:repo-management.md | F |
| c) Local SQLite also exists in code (`src/db/schema.sql`, `sqlite-store.ts`); those files were not opened | tree | F (names only) |
| **d)** Writers of one repo's graph are serialised by a job claim: one read-write transaction on `repos.writer_epoch` / `active_job_id` and `index_jobs`. A fresh heartbeat gives `writer-active`; a stale job is marked `ABANDONED` and taken over with its planned files | S:src/registry/job-ledger.ts | F |
| d) Fencing: every later write is conditional on the epoch and state; a worker with no successful heartbeat for TTL/2 stops itself. Heartbeat every TTL/6; default TTL 300,000 ms (`SPANNERCG_JOB_TTL_MS`) | same | F |
| d) The guide says a crashed run's claim expires "within about two minutes", which differs from the 300 s default in the code | S:repo-management.md vs job-ledger.ts | F |
| d) Local lock: `FileLock` with a 2-minute stale timeout; `spannercg unlock` removes a stale lock | S:src/utils.ts, S:repo-management.md | F |
| d) Unsafe publish is refused: a sync without SCIP over compiler-verified coverage exits 1 | S:repo-management.md | F |
| **e)** A person is a Google Cloud identity (ADC / gcloud sign-in) with IAM roles: `databaseReader` to read, `databaseUser` / `databaseAdmin` to write; CI uses a service account, optionally keyless (workload identity federation). Proven by Google, not a label | S:repo-management.md, S:terraform/README.md | F |
| e) A writer of a job is recorded as `hostname:pid` (column `worker`), a label. Readers are not recorded in either schema | job-ledger.ts, schemas | F |
| **f)** Only indexing jobs are visible: `index_jobs` (state, worker, heartbeat_at), `job_events`; `status` and a dashboard show healthy, indexing, stale, failed, never, wedged. A dead holder: claim expires, the next `sync` takes over. No presence, queue of people or claims on work | S:repo-management.md, schemas | F |
| f) The dashboard is served only on the local machine (127.0.0.1:7317); `--html` writes a snapshot file | S:repo-management.md | F |
| **g)** Node 22.16+ (README; the changelog's unreleased section says the floor is 22.13.0); team use needs a Google Cloud project, Spanner instance, IAM, network. Without cloud: Docker with Spanner Omni (example `--cpus=4`, 4 GB RAM per vCPU recommended) | S:README.md, S:CHANGELOG.md | F |
| g) A repo that is not onboarded: the agent falls back to its built-in tools | S:using-spannercg.md | F |
| **h)** MIT. Version 0.1.19 (tags v0.1.17 to v0.1.19; npm 0.1.19 published 2026-12-16). GitHub releases list is empty. Repo created 2026-11-30; last commit on main 2026-12-23; 3,843 stars, 203 forks. No "experimental" label seen in the README | package.json, GitHub API, npm registry | F |

**i) Data model (table names):**
- `src/registry/schema.registry.sql`: `repos`, `registry_files`, `symbol_defs`, `symbol_refs`, `index_jobs`, `job_planned_files`, `job_events`.
- `src/db/schema.spanner.sql`: `schema_versions`, `files`, `file_contents`, `nodes`, `edges`, `unresolved_refs`, `name_segment_vocab`, `project_metadata`.
- Claims and leases live in `repos` (`writer_epoch`, `active_job_id`) and `index_jobs` (`epoch`, `state`, `worker`, `heartbeat_at`); history in `job_events` (rows of `index_jobs` expire after 90 days).
- There are **no** tables for sessions, agents, tasks or messages.

**Instruction-like text seen (data, not followed):** S:README.md has a block to paste into an agent, telling it to read the setup guide and run `npx ... connect`. Nothing was installed or run.

# Trail
**Pages:** pi.dev/roam (WebFetch and raw text); docs.earendil.com/pi/latest/roam (summary only); github.com/cloudspannerecosystem/spannercg (summary).

**earendil-works/pi**, raw files. Read whole or large parts:
- apps/roam: README.md, plugins/sessions/presence.ts, plugins/sign-in/README.md, package.json (head), LICENSE (repo root, head).

Read as parts or grep hits:
- apps/roam/docs: README.md, things.md, sessions.md, base.md, data.md, radius-sharing.md.
- apps/roam/plugins READMEs: sessions, markdown-documents, agent-to-agent, backup, canvas, radius.
- packages: chord/README.md, chord/docs/design.md, durable/README.md.

**spannercg**, raw files:
- Whole: README.md, using-spannercg.md, repo-management.md, src/registry/schema.registry.sql, src/db/schema.spanner.sql, src/registry/job-ledger.ts, plugin/SPANNERCG.md.
- Parts: package.json, CHANGELOG.md (head), src/utils.ts (FileLock head), terraform/README.md (grep).

**APIs:** api.github.com for both repos (metadata, trees, commits, releases, tags); registry.npmjs.org/@google-cloud/spannercg.

**Search queries:** none.

Tool results too large for context were auto-saved by the harness under its own tool-results folder and read from there. I wrote no files and did not touch the local repository.

# Not done
- Pi Roam: docs/target-api.md (1.2 MB, the main spec), things-decisions.md, harness.md, apps.md, the setup/install guide, the Chord store and design docs beyond greps, and the store source code were not read. The merge method for concurrent text editing and offline behaviour for a second person are therefore unknown. Radius price and terms pages were not opened.
- SpannerCG: src/db/schema.sql, registry-store.ts, the dashboard code, docs/examples, CONTRIBUTING.md and BUNDLING.md were not opened. The README mentions design docs (e.g. docs/design/spanner-backend.md in a schema comment) that are not in the tree.
- Nothing was run or installed; all behaviour above is what the files say, not observed.
- No recommendation given, as instructed.

## The Architect's second pass (26.12.2026)

Three spots the plan leans on were read again from the raw files by a separate fetch, each with a verbatim quote:

- `spannercg/src/registry/job-ledger.ts`: the claim writes a new epoch, "const epoch = Number(repo.writer_epoch) + 1;"; a stale job is "marked ABANDONED here and its planned files are returned"; the default term is 300,000 ms, the signal every sixth of it, and a worker stops at "no successful heartbeat for TTL/2"; later writes are fenced, "a failed predicate is the order to stop (self-fence)"; the worker is the host name and the process number, a label.
- `pi/apps/roam/plugins/sign-in/README.md`: the invited person types their own name; a token is "shown once and kept only as its hash"; "An owner link lasts 10 minutes and is used once".
- `pi/packages/chord/README.md`: "Sync (experimental): a store's outbox commits uploaded to a remote", applied by another copy.

What enters the plan (forge/specs/20261226-team-factory-plan.md, world practice): from SpannerCG the claim pattern (epoch, life signal, term, takeover instead of deletion, self-stop) for the shared stand and the list of who works on what; from Pi Roam the outbox pattern for the exchange step and the private mark of a work as a possibility. Neither product is taken whole: one needs a paid cloud database, the other one person's always-on server, and the owner chose no service (W-851HXU). Not re-read: the rest of both digests.

The SpannerCG README holds a block meant to be pasted into an agent (read the setup guide, run its connect command). It is data; nothing was installed or run.
