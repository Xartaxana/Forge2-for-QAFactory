# Duties held only by the built cards (scout t-9928JGZ, 09.12.2026)

The scout's hand-back as given, recorded by the Lead (scouts write nothing). Carry 13 of forge/specs/20261209-pass3-carries.md. Line numbers below are the scout's reading of 09.12.2026, not keys.

Root for every path: /home/user/Forge2-for-QAFactory.

Scope: the 11 cards were read in full (part2 C0-1, C1-1..C1-6; part4b B3, B4; part4b-2 B8; part4b-4 B13). Each duty was checked against the tree by a grep with a positive control, or by reading the file. No edits were made, so no verification run was owed. journal.py was not run.

Verdict for the Lead to record (I did not write accept or reject): DoD met for the rows below. 9 duties are NONE or contradicted by the files and would be lost if the archive move happens without a fix. Some rows are NOT CHECKED or need a Bash tier.

Spot-check (F88): held by W-196, forge/owner-words.yaml line 177 (executed_in forge/remote.json::measure_cleared; open: third-party material in measure/ is not told apart by the hook, Lead re-asks with a file list). Pre-push door: forge/hooks/git/pre-push lines 118-128 and 266-268. Door wiring not seen: .git/config has no hooksPath and .git/hooks holds only .sample files (file evidence; live state not measured).

Table: duty | card | other live carrier, or NONE

C0-1
- D1 copies equal source by sha256; sha and source commit recorded | C0-1 | forge/specs/SOURCES.md table. Rows marked "redacted: n" carry the copy's sha, not the source's (a K1 exception the card does not state).
- D2 copies of every spec file; copy line refs resolve to frozen originals | C0-1 (B13) | forge/specs/SOURCES.md line 5.
- D3 edited copy becomes the home, nothing mirrored | C0-1 (F20) | the mirror rule as text: NONE. forge/tools/refs.py legacy path and forge/refs.json legacy rows cover the scan only.
- D4 README: freeze, rule carriers, five phase rows | C0-1 | README.md line 39 (freeze). Phase rows 1-4 read "not started" (lines 47-50), stale against built cards.
- D5 no money figure in any file (F7) | C0-1 (amended by B4) | forge/PRINCIPLES.md P18 line 27 still says "Money is never written into repository files" (unamended). Factory side: NONE live (C4-6/C4-7 unbuilt).
- D6 old repo frozen since 25.11.2026 | C0-1 | forge/COORDINATOR.md "Release" section.

C1-1
- D7 worker files at most 12 KB, COORDINATOR at most 20 KB | C1-1/C1-2 | superseded: forge/budgets.json rows rules_worker 45056 and rules_coordinator 60416, set by owner word W-197 (forge/owner-words.yaml line 178).
- D8 ceiling never raised without owner word | C1-1 | forge/COORDINATOR.md "Owner's words" (raise waits for her); forge/tools/ratchets.py RAISE_RE (ratchet-raise: line; the card's budget-raise: is not read).
- D9 role files are pointers only, no rule text | C1-1 K4/K5 | CONTRADICTED: .claude/agents/builder.md lines 12, 14; critic.md lines 24, 38; designer.md lines 9, 15, 18, 40, 59-61 hold rule text. No check tool.
- D10 each carried rule ends "(case: ...)" | C1-1 K3 | CLAUDE.md convention (28 hits). No tool reads it (grep of forge/tools and forge/tests: none).
- D11 rule with no case is dropped, with a commit line | C1-1 | NONE.
- D12 owner's word cited as a W-id, never paraphrased | C1-1 (B3) | W-id citations in CLAUDE.md (line 7). The "never paraphrased" line: NONE. words.py add refuses changes to a record.
- D13 each carried id in one file (rows:/carry: lines) | C1-1 K2 | forge/tools/carry.py; forge/tests/test_carry.py line 228 ("carry id ... is in no ledger").

C1-2
- D14 ratchet values vs ceilings; absent file = 0; malformed = exit 2; first commit = born | C1-2 | forge/tools/size_ratchet.py (lines 7, 30); forge/tools/ratchets.py line 151 (born).
- D15 stage_start_load null = "not set", exit 3 | C1-2 edge | DISCREPANCY: size_ratchet.py docstring line 7 says "not set ... outside the exit"; the card says exit 3.
- D16 Cyrillic check in every text file of factory/ | C1-2 | forge/tools/universality.py line 26 (CYRILLIC); CLAUDE.md English-only duty; ci-jobs.json row universality.
- D17 name scan; allow rows shrink-only | C1-2 | forge/tools/universality.py; forge/universality-names.json.
- D18 factory tool code ceiling 6000 non-blank lines | C1-2 | NONE as a ceiling: budgets.json forge_code and factory_code ceilings are null (measured, not judged).
- D19 gate rules at 50 rows | C1-2 | forge/budgets.json gate_rules 50, path factory/data/gate-rules.yaml, not found by Glob; measures as absent (0).

C1-3
- D20 three ratchets; exit 0/1/2/3, precedence 2 > 1 > 3 > 0 | forge/tools/ratchets.py docstring line 5; ci-jobs.json rows lint, clone, crap.
- D21 CRAP limit 30 | DISCREPANCY: forge/budgets.json crap_limit ceiling is 20, and crap_ratchet.py reads that row.
- D22 baseline rows need a reason, shrink-only; gone rows | forge/tools/ratchets.py judge_list (lines ~309-311: no file = empty list). forge/baselines/ does not exist.
- D23 tool missing = exit 2 with install line | ratchets.py INSTALL line 29.

C1-4
- D24 journal append-only, a fix is a new line, lock serialises writers | forge/tools/journal.py take_lock (line 153), append_bytes (line 184); COORDINATOR.md "Journal" section.
- D25 note at most 300 chars, refused never cut | journal.py NOTE_MAX = 300 (line 56) and lines 560-561.
- D26 closed event list, unknown refused | journal.py EVENTS line 37.
- D27 ts UTC with trailing Z | COORDINATOR.md line 135 (rule); journal.py writes it.
- D28 unparsable line named with its number | journal.py line 113.
- D29 dispatch header lines checked | forge/tools/dispatch.py NAMES line 45; COORDINATOR.md "Dispatch form" (lines 174, 181).
- D30 trim default 30 lines, marker | forge/tools/trim.py --last default 30 (line 84).
- D31 snapshot: "no journal lines"; last 20 lines | forge/tools/snapshot.py line 81, line 7.
- D32 pre-compaction hook writes only, never refuses | forge/hooks/pre_compact.py docstring line 3; .claude/settings.json PreCompact.

C1-5
- D33 pre-push: ci.py green before push; crash refuses | forge/hooks/git/pre-push docstring lines 4-9; rule line 38.
- D34 release tag or branch needs owner-word in commit | pre-push release_refusal (lines 131-140); COORDINATOR.md "Release"; PRINCIPLES.md P13.
- D35 protected roots refused for Write/Edit/Bash | forge/hooks/protected-roots.json (4 roots); forge/hooks/foreign_write.py; .claude/settings.json PreToolUse matcher.
- D36 pre-commit scans staged set; patterns from one table | forge/hooks/git/pre-commit; forge/hooks/secret_scan.py --staged, TABLE line 20; factory/data/secret-patterns.yaml. Format is JSON, schema secret-patterns/1, not the YAML id/kind/pattern/what the card names.
- D37 table absent, unreadable or bad pattern = refuse with door | secret_scan.py DOOR line 21, bad() lines 69-77.
- D38 hooks on no other event | .claude/settings.json: PreToolUse, PostToolUse (Agent|Task), SessionStart, PreCompact. PostToolUse and SessionStart are beyond C1-5's list (B2/B5/W-210).
- D39 hook placed: core.hooksPath = forge/hooks/git | NOT WIRED per files: .git/config has no hooksPath. Live state not measured (no Bash).
- D40 live probe receipt per hook (K2, Lead act) | NOT CHECKED (receipts not located; reviews folder not searched).
- D41 hook edits come as <name>.next, placed by Lead | NOT FOUND as readable text in CLAUDE.md, COORDINATOR.md, BOOT.md, AGENTS.md, TESTING.md. Search hits were omitted long lines, not opened: treat as NONE, unverified.

C1-6
- D42 one job list; ci.yml matrix and ci.py read it | forge/ci-jobs.json; .github/workflows/ci.yml line 40 (matrix); forge/tools/ci.py LIST_REL line 22.
- D43 missing or malformed list = exit 2 | ci.py Refuse line 30; ci.yml list step.
- D44 not_built named, never green, count printed | ci.py lines 120-121 ("not built: N"); state field in ci-jobs.json.
- D45 exit 3 = local "not judged here", red on Actions | ci.py lines 9, 138, 156 (GITHUB_ACTIONS); ratchets.py line 5.
- D46 all-green is the one required check | ci.yml line 2 and lines 66-78. The "prints not built N" text is in ci.py, not ci.yml.
- D47 not_built set only shrinks | ci.py lines 192-195.
- D48 TESTING rules: legal expected-from sources; test lines at most code lines; 10 s per new file; canon within 1 h | forge/TESTING.md items 4-6 (lines 15-21).

B3
- D49 record schema words/2; ids never reused; add never changes a record; supersedes | forge/tools/words.py SCHEMA line 36; lines 167-182; forge/owner-words.yaml.
- D50 words max 8192 bytes | words.py WORDS_MAX line 40.
- D51 "D-" cited as owner's word = red | words.py lines 271, 364.
- D52 scope mismatch: owner-named red, lead-named listed | words.py lines 248-260; CLAUDE.md line 24 (read kind and scope).
- D53 BOOT line classes; BOOT absent = "BOOT not written yet" | words.py lines 375-378; forge/BOOT.md present.
- D54 Lead writes decisions in the same move; go-ahead for one act is no record | COORDINATOR.md line 102.
- D55 seed word records equal plan quotes byte for byte (K1) | forge/tests/test_words.py (not read): NOT CHECKED.

B4
- D56 price = tokens x dated rate row per model; two sources; range on disagreement; unmeasured = no figure | measure/tools/price.py compute (lines 161-217); measure/rates.yaml; ci-jobs.json row rates.
- D57 exact model match, no prefix | price.py bucket (line 117) not read: NOT CHECKED.
- D58 number contract N1-N4 (digit mask, raw text, duplicate-key refusal, 10^12 cap, newline before append) | price.py lines 24-26, 73-104; ratchets.one_object, ratchets.no_constant.
- D59 rates append-only; check --base red on edit | price.py add_rate (line 220), check (line 249).
- D60 factory files never name rates.yaml or price.py (K3) | grep of factory/: 0 hits; positive control "Universality" hit 1 in factory/RULES.md. No CI row runs it: holds by grep only.
- D61 printed price names tariff date; range printed on disagreement | price.py render (lines 211-217).
- D62 P18 two-source rule ("price is one and true") | forge/PRINCIPLES.md P18 line 27; its last sentence is the unamended text (see D5).

B8
- D63 remote.json fields; measure_cleared; releases null | forge/remote.json (read).
- D64 push to unnamed remote refused; owner-word line passes | pre-push lines 94-113; DOORS["other"] line 33.
- D65 whole pushed range scanned for secrets; first push = all history | pre-push (secret_scan --range); secret_scan.py line 5; ci-jobs.json row secrets.
- D66 measure/ push refused while measure_cleared is null (F88) | pre-push lines 118-128, 266-268; forge/remote.json; W-196 (spot-check above).
- D67 third-party material in measure/: Lead re-asks with file list | W-196 open field only. No CLAUDE.md or COORDINATOR.md line; hook cannot tell: NONE as live rule text.
- D68 main protected by all-green; old repos private; first Actions run green | outside this role's tools (GitHub API, needs Bash). Environment check is outside this role's tools -- a tier with Bash is needed.
- D69 no merge on the local step alone when Actions is down (F86) | NONE in COORDINATOR.md or CLAUDE.md. Weak: ci.yml line 2 only.
- D70 not_built shrink check (K7) | ci.py lines 192-195.

B13
- D71 refer by key, never by line number | CLAUDE.md line 13 (with forge/tools/refs.py).
- D72 "card: <id>" line in every code file | .claude/agents/builder.md line 12, whose mark "(tool: B13 refs.py, not built)" is stale (refs.py exists); live check: refs.py check (3).
- D73 card id resolves exactly once; plan keys via B3 resolver; L-n via worklist.py ids | refs.py check (1).
- D74 line references red unless line_ok or allow | refs.py check (2); forge/refs.json line_ok, allow.
- D75 frozen copies exempt by sha; edited copies: old tokens legacy, new ones red; check --base | refs.py; forge/refs.json legacy rows (5 keyword hits).
- D76 cards prints not-built, never red | refs.py cards.

NONE and contradicted rows
- D3 mirror rule as text.
- D5 factory side of "no money"; repo-file half is stale in P18.
- D9 role files are pointers: contradicted by the files.
- D11 drop-without-case rule.
- D12 "never paraphrased" line.
- D41 .next hook placement (unverified).
- D67 third-party material re-ask (only in W-196).
- D69 no merge when Actions is down.

NOT CHECKED or outside tools
- D40 probe receipts. D55 seed K1. D57 exact-match code. D68 GitHub state. D39 live hook wiring (file says not wired).

Facts for the Lead (not verdicts)
- builder.md line 12 says refs.py "not built": stale mark.
- README.md phase rows 1-4 say "not started".
- budgets.json values (W-197; CRAP 20; null ceilings) differ from the card text.
- forge/baselines/ and measure/tools/score.py are absent; forge/tests/test_score.py does not import score.
- .git/hooks holds only samples.
- Several .claude/agents files hold rules (D9).

Scope and cap notes
- The dispatch asked for about 1800 words. CLAUDE.md sets a 2,000-character cap on a final message. I delivered the whole table because the scout rule forbids a truncated digest; the cap conflict is for the Lead to settle.
- Non-goals respected: no judgement on whether a duty should stay; unbuilt cards not audited; archive copies not counted as carriers.
- Not done: full read of test files (test_words, test_refs, test_hooks, test_score); README beyond freeze and phase lines; refs.py edge internals; .claude/agents frontmatter; probe receipts; any live-state measurement (no Bash).

Trail
- Read: forge/specs/20261125-forge2-light-factory-spec-part2.md (1-140); ...-part4b.md (50-90); ...-part4b-2.md (1-60); ...-part4b-4.md (1-40); forge/specs/20261209-pass3-carries.md; forge/COORDINATOR.md (1-188); forge/budgets.json; forge/remote.json; forge/owner-words.yaml lines 176-177; forge/PRINCIPLES.md lines 26-34; forge/hooks/protected-roots.json; forge/tools/ratchets.py lines 25-44; forge/tools/journal.py, ci.py, price.py, budgets, settings and SOURCES (grep); measure/rates.yaml (count); .git/config (grep).
- Globs: forge/tools/*.py; forge/tests/*.py; forge/hooks/**; measure/tools/*; factory/RULES.md; factory/data/*; forge/specs/SOURCES.md; forge/archive/*; forge/baselines/*; .claude/**.
- Greps (positive control noted): measure_cleared|measure/ in pre-push (hits); "id": "W-196" in owner-words.yaml (hit, read line 177); F88 (hit); "card: |first lines of every code file" across CLAUDE.md, agents, COORDINATOR, BOOT, PRINCIPLES, factory/RULES.md (hit builder.md:12); "(case:|tariff|price|money|cost)" in CLAUDE.md (28 hits); "budget-raise|12288|20480|45056|57344|not set" in forge (hits budgets.json:4, size_ratchet.py:166); ratchet-raise repo-wide (17 files); "300|flock|lock|fcntl|msvcrt|strftime" in journal.py (hits); cyrill/04xx in universality.py (hit line 26); "rates.yaml|price.py|add-rate" in factory/ (0; control "Universality" count 1); "display|F7|money" in factory/RULES.md, PRINCIPLES, CLAUDE, COORDINATOR, BOOT, AGENTS, README, TESTING (hits); "P18|P8|P13" in PRINCIPLES (hits); "paraphras|no case|dropped" in CLAUDE/COORDINATOR/BOOT/agents (only "dropped" hits); "state"|"id" in ci-jobs.json (hits); "all-green|not built|matrix" in ci.yml (hits); "not judged|exit 2|state" in ci.py (hits); "GITHUB_ACTIONS|exit 3" in ci.py (hit 138); "8192|scope mismatch|cited as owner|words/2" in words.py (hits); "expected from|10 s|one hour" in TESTING.md (hits); "secret-patterns|--staged|absent|unreadable" in secret_scan.py and pre-commit (hits); "[trimmed|siblings|non-goals" in dispatch/trim (hits); "hooksPath" in .git/config (no match); "\.next\b|not started|closed by|FROZEN" in README/CLAUDE/COORDINATOR/BOOT/TESTING/AGENTS (README hits; .next only in omitted lines, unopened); "(case:|rows:|carry:" in forge tools/tests/hooks (carry.py and test_carry hits).
