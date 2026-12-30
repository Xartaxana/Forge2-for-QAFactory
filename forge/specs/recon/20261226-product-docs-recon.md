# Product documentation and its upkeep: what forge has, what others do (W-849DJU)

Written by the Architect, session 2cf7c849, 26.12.2026, for the owner's question W-849DJU. A survey and a proposal
for the talk about intent. It is not a goal document and decides nothing. The external material was read by the
Architect directly, with no scout map first: the scout role has no web or `gh` tool (journal `dispatch_skipped`).

## 1. What forge has today (measured)

| kind of text | home | what keeps it true |
|---|---|---|
| intent, the target picture | forge/BOOT.md, forge/FACTORY.md, forge/PRINCIPLES.md | the owner's word, by hand |
| a change: plan, spec, review, recon | forge/specs/ (1371 tracked files), forge/archive/ (786) | moved to the archive when applied |
| state of the work | forge/worklist.yaml | worklist.py, the board |
| rules | CLAUDE.md, forge/COORDINATOR.md, factory/RULES.md | refs.py, words.py check, the size ratchet |
| as built: what the product does today | none | nothing |

Counts: `git ls-files forge/specs`, `git ls-files forge/archive`, counted 26.12.2026 in the main checkout.

- F1. There is no text that says what the factory does today. FACTORY.md is the target picture by the spec (its own
  opening says so); the work list says which card is open; the answer to "what works now" is in neither.
- F2. The two state lines that existed were false. The FACTORY.md paragraph "Состояние" and the README.md status
  line both said the factory has no tools folder; `git ls-files factory/tools` gives 162 files, the first added
  2026-12-15 (`git log --diff-filter=A --format=%cs -- factory/tools`). FACTORY.md was changed 42 times since
  2026-12-01 and last on 2026-12-25 (`git log --since=2026-12-01 --format=%h -- forge/FACTORY.md`), so the line
  stood through an edited document. Both lines and the map's "almost empty" label are corrected in this commit.
- F3. Co-change, a proxy. Of 255 commits on the local main since 2026-12-10 that touch `factory/tools/` or
  `factory/cmd/`, 62 also touch a factory text (forge/FACTORY.md, README.md, factory/START.md, factory/RULES.md,
  factory/craft/) and 13 touch FACTORY.md. Command: `git log --since=2026-12-10 --name-only --format=@@%h`, counted
  by a script over its output. Many of those commits need no text change (tests, refactors): the number says how
  often a text moves with code, not how many texts are false.
- F4. Documents for the person: L-325JGZ, open, P2, release 2.0.0; the record holds only its title.
- F5. The same pattern already works in forge for another object: forge/mechanisms.json holds one row per
  mechanism, owed in the commit that adds it, and the `size` job is red without it; refs.py resolves every document
  key; the opening of COORDINATOR.md makes the commit that lands a card remove its `not built` marks.
- F6. COORDINATOR.md, Owner's words and questions: a new main document needs the owner's word and a row in the
  sibling register. COORDINATOR.md, Package changes: a factory CHANGELOG, once kept, is kept as fragments.

## 2. What others do

| system | where the current truth lives | what updates it | what shows a missed update |
|---|---|---|---|
| dd-sdd | `docs/specs/`, one page per feature | step 8 of dd-delivery, before the RFC is archived | nothing: instructions only |
| OpenSpec | `openspec/specs/`, by capability | the change holds delta specs; archive merges them | an optional verify step, run by the agent |
| Spec Kit, Kiro, BMAD | no lasting home: the spec lives for the change | -- | -- |
| Kiro, steering and hooks | product, tech and structure files | a hook on a file event runs an agent prompt | -- |
| BMAD, document-project | generated `docs/` | a full rescan regenerates from the code | -- |
| agents after a merge | the docs folder | reads merged changes, opens a docs PR or none | a periodic audit agent scores the docs |

- dd-sdd (revision 0111ec20a563). Three folders: `docs/rfc/` active RFCs, `docs/rfc/archive/` done ones,
  `docs/specs/` what is really built. Discovery reads `docs/specs/` first and states the task from the current
  system. Delivery step 8 writes the final behaviour, decisions, deviations from the RFC and limits into the related
  spec pages, replacing outdated sentences, and says so explicitly when behaviour did not change; step 9 archives the
  RFC. A spec page: implemented behaviour, decisions, deviations from the RFC, verification with links to tests,
  known limits and next steps. The RFC gets a Test Instructions section, steps a stranger can follow. It is all
  skill text; no code checks that step 8 was done or done truthfully. `references/updates.md` is about updating the
  installed skills (base, local and incoming trees), not about documentation.
- OpenSpec (revision 4f1cfc7be541; its README, the rest from secondary pages). The change folder carries the delta
  to the capability's spec (added, modified, removed requirements); archiving merges the delta into the main spec
  and moves the change to the archive. The Thoughtworks radar notes that the persistent spec still needs discipline.
- Böckeler, martinfowler.com: three levels, spec-first, spec-anchored, spec-as-source; every tool is spec-first, and
  the upkeep of the spec over time is mostly left open. Forge today is spec-first with a large archive.
- Agents after a merge (GitHub gh-aw daily doc updater and audit, vendor guides): a person merges the docs change;
  the pages report false alarms of naive scanners; the quality depends on a link from code to the page it describes.
- arXiv 2610.27381 studies 29,669 pull requests written by agents in 2,585 repositories and takes the absence of
  a documentation change as the sign of drift, the same proxy as F3; its findings were not read.

## 3. The Architect's proposal (not decided)

- A. One kind of fact has one home. The fourth home, as built, is added; the target documents hold no state lines.
- B. As-built pages go by capability, not by card (OpenSpec), in the dd-sdd page form: what works now, how to check
  it (a command or a test), deviations from the spec, limits, what is not built. For the factory they are the
  documents for the person of L-325JGZ.
- C. What code can say, code says: the command list from the program's own help, stage, route and gate tables from
  `factory/data/`, forge tools and CI jobs from forge/mechanisms.json and forge/ci-jobs.json. A generated block is
  regenerated and compared in CI. Prose is kept for meaning: what it gives, limits.
- D. The update travels with the change. A card or dispatch that changes behaviour carries one answer,
  `docs: <page> -- <what changes>` or `docs: none -- <why>`, in the form of the `project differs:` and
  `free agent:` answers factory cards already carry; the builder writes the page in the same branch, the critic
  reads it against the diff, acceptance returns a hand-back without the line. No later docs card (No tails).
- E. Two detectors. A co-change check on a map from code paths to pages, first a counted warning read at the weekly
  calibration, red only on evidence of a leak (COORDINATOR.md, Cost of a mechanism). A truth audit at the weekly
  calibration and before a release: a scout reads each page against the code and the program's output and counts
  the false sentences.
- F. One experiment before machinery: one page for the free request, written by hand; a week later the audit counts
  its false sentences. That number says whether D and E are needed as rules and checks or D alone is enough.

## 4. Not taken

- Spec as source (Tessl): the code is generated from the spec. Against the measured acceptance and minimum code.
- A hook on every file save (Kiro): it stands in the agent's way and costs tokens on every write.
- Regenerating the docs from the code as the main way (BMAD): it describes the code, not what the product gives.
  It stays as the audit of E.
- A page per feature slug (dd-sdd): such pages stay change-shaped. Pages by capability instead.
- The 3000-word RFC cap and the two-track names: forge has the designer's cap and the eight-step rule.

## 5. Open for the owner

Who the first reader is (the person who installs the factory, the owner, or both); which product comes first (the
factory, or forge itself); whether a Russian reading of the pages is needed while the package stays English.

## Trail

- dd-sdd, by `gh api`: the tree; README.md whole; skills/dd-delivery/SKILL.md whole; references/updates.md whole;
  docs/specs/dd-sdd-setup-assistant.md whole. Not read: skills/dd-discovery, skills/dd-review, the archived RFC.
- OpenSpec, by `gh api`: the README lines that name archive, sync, verify and specs. Not read: its docs site.
- Web search, seven queries, results read as summaries: spec-driven tools compared; documentation drift and agents;
  OpenSpec archive and delta specs; Kiro steering and hooks; the arXiv paper; Böckeler's three levels; BMAD
  document-project.
  Sources: martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html; thoughtworks.com/radar/tools/openspec;
  github.github.com/gh-aw/blog/2026-09-10-agent-of-the-day; kiro.dev/docs/steering; arxiv.org/abs/2610.27381.
- Forge, read: README.md, forge/FACTORY.md (opening, sections 12 to 14), forge/COORDINATOR.md, forge/carriers.json,
  forge/refs.json and forge/mechanisms.json (openings), the L-325JGZ record; searched: the rule files and
  forge/tools for stale, drift, freshness, case-insensitive: hits in the ratchet, archive and memory code and in two
  COORDINATOR.md rules (the `not built` marks; a stale status caught by a spot check); no tool or rule among the
  hits checks a document against the code.
