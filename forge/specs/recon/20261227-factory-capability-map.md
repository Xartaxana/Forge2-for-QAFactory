# Capability map of the light test factory, as built on 27.12.2026

Phase 0, step 3 of `forge/specs/20261226-product-docs-plan.md` (v4). Drawn by the coordinator of the cloud session 1e5c3234 from the inventory (`20261227-factory-inventory.md`) and the ten scout digests beside this file (`20261227-t-<task>-<slug>.md`); every cell rests on a digest, and the digest names the file and symbol. Paths in the "stored" column are relative to the project root; `.light-factory` is the work folder (`factory/tools/paths/paths.go::Marker`).

**The page list in the last column is a proposal for the owner.** She confirms the list and says what matters most in the product. The overview and the free-request page are written before her answer (plan v4: the overview is needed under any list, the second page is the sample); every other page waits for it.

## The map

| Capability | Commands (inventory items) | Data tables | What is stored, and where | Where the product stops and asks the person | Proposed page | Digest |
|---|---|---|---|---|---|---|
| Install and setup | `install`; `version`; `host_adapter list`, `host_adapter register` | `hosts/claude-code.yaml`, `hosts/codex.yaml`; the command texts in `craft-pages.yaml` (`common`) | the package copy `.light-factory/factory/`; the receipt `.light-factory/install.json`; `.light-factory/.gitignore` (first install, inside a git repository); staging `.light-factory/factory.incoming/` | never asks; refuses with the next step: a digest that differs from the approved one, a leftover of a cut install (`--after-cut`), a package inside the work folder; `register --print` only prints, the person or the agent places the text into the harness | `docs/install.md` | t-11135ERL |
| The free request | `free start`, `free next`, `free status`, `free resume`, `free said`, `free ask`, `free ceiling` | `free-stages.yaml` (stages, ceilings), `assignments.yaml` (briefs and printed texts), `gate-rules.yaml` (T1-T5) | the request record `.light-factory/free/<id>/` (`request.md`, `plan.json`, `answer.md`, `work.json`, `checks/<k>.md`, `save.json`, `onboard.json`, `questions/`, `briefs/`, `pages/`, `index.md`, `stages.jsonl`, `baseline.json`); `.light-factory/ceilings.jsonl`; `.light-factory/opened.jsonl`; `.light-factory/reply.md` | an open question of a stage (`waiting`); a dead end (`retry` or `stop`); a ceiling (`go_on` or `stop`); files changed outside the allowed places at the last exit (`keep` or `undo`); a request to write into the product repository (`allow` or `deny`); a start while other requests are unfinished (held unless `--new`) | `docs/free-request.md` (written in this pass) | t-11136ERL, t-11137ERL |
| Project knowledge and onboarding | `knowledge add`, `knowledge list`, `knowledge set`, `knowledge stale`; `free start --onboard` | `knowledge-keys.yaml`; the `free_onboard` row of `free-stages.yaml` | `.light-factory/knowledge.yaml` (an event history: rows, keys, stale marks, the onboarding marker); a copy of the live rows in each request record (`knowledge.md`) | onboarding asks its questions once, at most ten over the project; an ordinary request is refused until the project is onboarded; the keys `secret_patterns` and `areas` are taken only from the person's answer | `docs/knowledge.md` | t-11138ERL |
| Safety and stop | `stop` (`--lift`) | `secret-patterns.yaml` | the stop flag `.light-factory/stopped.json`; the opened places `.light-factory/opened.jsonl` | while the flag stands every command is refused except `version`, `install`, `stop`, `journal tickets` and `free status`; text holding a secret is refused or masked; nothing in the product repository is open for the agents' writes without the person's `allow` | `docs/safety.md` | t-11139ERL |
| Dashboard and cost | `dashboard page`, `dashboard archive`, `dashboard show` | `dashboard.yaml`, `rates.yaml`; the transcript fields of the host profiles | `.light-factory/dashboard/index.html`, `weeks.json`, `archive.json`, `build-error.txt`, `build.log`; an optional person-written `.light-factory/dashboard/rates.yaml` | never asks; a model with no rate row shows the word `unmeasured`, never a number | `docs/dashboard.md` | t-11140ERL |
| Request journal and collect | `journal tickets`, `journal refile`, `journal remind`; `collect words`, `collect finding` | none of its own | `.light-factory/requests/journal.jsonl`; `.light-factory/collect/words/`, `.light-factory/collect/findings/` (and `collect/paths`, `collect/doubt`, `collect/return`, written by the free request) | never asks; a reminder of unfinished requests is printed at `free start --new` (default term 7 days); secrets are refused (`refile --about`) or removed with a notice (`collect`) | `docs/journal-and-collect.md` | t-11141ERL |
| Craft pages | no command of its own; the pages reach an agent through `host_adapter register` (the entry line) and through the briefs of a free request | `craft-pages.yaml` (38 actions, 33 pages); `factory/craft/*.md` (33 files) | copies of all pages and an index in each request record (`pages/<id>.md`, `index.md`) | never asks | `docs/craft-pages.md` | t-11142ERL |
| The story route | not built: no command, stage table, record or route table carries it | none | none; built beside it: a ticket name on a request (`--ticket`, `FACTORY_STORY`) and the delivery word of `save.json` (`ready`, `ready after your checks`, `not ready`, `not decided`) | — | no page now; one line "not built" in the overview; a page appears together with the route | t-11143ERL |

## The proposed page list (for the owner)

1. `factory/README.md` — the overview: purpose, how a request goes, what the product consists of, where the person stands, what is stored and where, what it does not do and does not guard; three diagrams. Written in this pass.
2. `factory/docs/free-request.md` — the free request. Written in this pass as the sample page.
3. `factory/docs/install.md` — install and setup.
4. `factory/docs/knowledge.md` — project knowledge and onboarding.
5. `factory/docs/safety.md` — safety and stop.
6. `factory/docs/dashboard.md` — dashboard and cost.
7. `factory/docs/journal.md` — the request journal; `factory/docs/collect.md` — collect: what the person and the agents pass to `factory collect`, what requests leave there, and the pack. Two pages instead of the one proposed first (see the owner's word below).
8. `factory/docs/craft-pages.md` — craft pages: what a page is to the program and how it reaches an agent (not the craft itself).
9. The story route: a page appears together with the route.

The owner's word on the list, W-859ERL (27.12.2026): safety is its own page; all the pages are needed and parallel workers may write them. To the question "one page for journal and collect, or two" she answered with a question (is the collecting of findings what gets into collect: yes), so the split into two pages is decided by the Architect of session 1e5c3234 until her word: the journal is the person's list of requests and tickets, collect is notes about the factory itself for its developers, and the two share no command and no file. Work-list record L-689ERL is closed with this word.

## Inventory items by capability (the denominator of the completeness count)

- Commands and subcommands, 24: install and setup 4 (`install`, `version`, `host_adapter list`, `host_adapter register`); free request 7; knowledge 4; safety 1 (`stop`); dashboard 3; journal and collect 5.
- Data files, 10: `assignments.yaml`, `free-stages.yaml`, `gate-rules.yaml` (free request); `knowledge-keys.yaml` (knowledge); `secret-patterns.yaml` (safety); `dashboard.yaml`, `rates.yaml` (dashboard); `craft-pages.yaml` (craft pages); `hosts/claude-code.yaml`, `hosts/codex.yaml` (install and setup).

## Observations the scouts met in code (not page text; for the factory's builders)

Each is a statement of what code and data show, with its digest; none was fixed or judged in this pass (factory code and data are another node's zone).

- The `ban_question` text of `assignments.yaml` says a `deny` keeps the work as a patch under the work folder; no code writes such a patch (t-11137ERL, search `patch` in `factory/tools/free` and `factory/tools/opened`: error strings and one comment).
- The `on_unknown` field of every `gate-rules.yaml` row is parsed and required non-blank; no code branches on it (t-11137ERL).
- The `default` and `since` fields of `knowledge-keys.yaml` are read by no code (t-11138ERL).
- `collect finding --task` checks its value by the ticket-name rule, and the dashboard matches it against a request id (t-11141ERL).
- The reminder of unfinished requests can appear only at `free start --new`: without `--new` the start is held and prints the list (t-11141ERL).
- On the route `answer` the answer is `answer.md` in the request record; no command prints it, and `free status` shows an `answer:` line only from `save.json` (t-11136ERL).
- `factory stop --lift` checks nothing about who calls it; the standing text tells agents never to lift, and that is text, not a check (t-11139ERL).
- The word "authorized" in the package comment of `factory/tools/collect/collect.go` is defined nowhere in code (t-11141ERL).
- After main e8c3879c, from the critic t-11153ERL (`forge/specs/reviews/20261227-product-docs-collect-change-review.md`, Siblings), three more of the same class, each shown by a run or by code:
  - `factory/START.md`, setup step 2: "Git skips `.light-factory/collect/` by the factory's own rule" states no condition; `collect.go::ignore` keeps a person's non-empty `.gitignore`, and git keeps a file it already tracks.
  - `factory/data/craft-pages.yaml`, the `qa-collect` text: "Git skips the folder by the factory's own rule", the same.
  - `factory/data/craft-pages.yaml`, the `qa-collect` text: "their words go into the file as they are, less secrets and addresses"; `hide.go::newHider` also replaces the user name, the project folder's name and home paths in packed words (by code, not run).

## After main e8c3879c (27.12.2026, about 02:00 UTC)

Main moved while the pull request was open (pull request 324, the collect skill, card L-379JGZ). Carrier: the program's usage output on the merged tree and the scout digest `forge/specs/recon/20261227-t-11151ERL-collect-change-against-pages.md`.

- Commands and subcommands are 25, not 24: `collect pack [--questions <word>]` is new (capability "Request journal and collect", now 6 commands). The inventory items are 35.
- `host_adapter register --print` takes `--command <name>`: it chooses which chat command of the package is set up. The package ships a second chat command, `qa-collect` (`craft-pages.yaml`, `common.more_commands`).
- New in the project's folder: `.light-factory/collect/pack/`, `.light-factory/collect/project.txt`, `.light-factory/collect/.gitignore` (one line, `*`, written before every collect record).
- The proposed page `factory/docs/journal-and-collect.md` now has the pack to describe: what it gathers, what it masks and leaves out, and that nothing is sent. The two pages of this pull request name the command, the folder and the second chat command, and say nothing about the pack's masking.
