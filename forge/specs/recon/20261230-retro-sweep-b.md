# Scout digest t-11693EIN, verbatim (retro sweep of 30.12.2026)

t-11693EIN digest (scout, read only). Repository: C:\QAFactory\forge2-repo, main checkout as it stands. No edit was made, so no verification run was needed; no journal.py run.

## Q1. refs check and measure/runs

(a) What refs.py reads as a reference, for a file under measure/runs:
- forge/refs.json::scan lists only CLAUDE.md, AGENTS.md, .claude/agents/**/*.md, .claude/skills/**/*.md, forge/*.md, forge/specs/*.md, forge/worklist.yaml, forge/project/*.md. No measure/ glob is scanned for keys or paths.
- A .ts file is a code file: forge/refs.json::code_kinds holds `{"glob": "**/*.ts", "comment": "//"}`. refs.py::code_files: `for row in cfg["code_kinds"]: for rel in matching(root, rels, [row["glob"]]): out.setdefault(rel, row["comment"])`.
- refs.py::owes_card: `if own["forge_home"]: return True` (comment: "At home every code file owes a card line"). forge/project/project.json sets `"forge_home": true,`.
- refs.py::card_ids_of: "The ids of the card line within the first 3 lines, or None." The card line is matched by Forms.line: `card:\s*(...)`.
- A missing card line is a finding (refs.py::card_line_findings). The only door is an allow row whose token is `card line`. refs.py::card_line_findings docstring: "the token is what an allow row names: the id, or `card line` when none is named." refs.py::DOOR: "(door: add the record or an allow row in forge/refs.json, or in its twin in forge/project for the project's own files and records%s)".

(b) Rows naming measure/runs or spec.ts:
- forge/refs.json: 0. Grep `measure/runs|spec\.ts` (content count) on forge/refs.json: "No matches found". Positive control, same tool and file, pattern `forge/tools|forge/specs`: "forge\refs.json:1". The file has no `measure` string at all (Grep `measure` over forge/*.json matched only forge/project/refs.json and project files).
- The twin forge/project/refs.json holds the rows: 106 lines match `measure/runs|spec\.ts`; 106 lines match `"file": "measure/runs`; 106 lines match `"token": "card line"`. Positive control: the same count grep on the same file returned rows.
- Five quoted (forge/project/refs.json::allow):
  1. `"file": "measure/runs/20261228-token-usage/drill.py", "token": "card line", "reason": "a byte copy of the measuring script as it was run; a card line would break the copy"`
  2. `"file": "measure/runs/20261228-token-usage/window.py"`, same token and reason.
  3. `"file": "measure/runs/20261225-story-thin-2/outcome-a/tests/api/cart/cart-api.spec.ts", "token": "card line", "reason": "examinee output of the repeated thin pass (card A27), kept byte for byte (Lead 26.12.2026)"`
  4. `"file": "measure/runs/20261225-story-thin-2/outcome-b/tests/api/cart/add-to-cart.api.spec.ts"`, same token and reason.
  5. `"file": "measure/runs/20261225-story-thin-2/outcome-b/tests/api/cart/cart-afterwards.api.spec.ts"` (file line read; its token and reason not opened).

(c) Folder exclusions:
- refs.py::SKIP_DIRS = `{".git", "__pycache__", "node_modules", ".venv"}`. It is used only in refs.py::tracked, in the walk that runs when git is absent: `dirs[:] = [x for x in dirs if x not in SKIP_DIRS]`. The main path is ratchets.py::tracked (`git ls-files`, None without .git).
- ratchets.py::files_of excludes only `__pycache__`: `if os.path.isfile(...) and "__pycache__" not in rel.split("/")`.
- forge/refs.json top-level keys: scan, code_kinds, card_id, line_ref_aliases, line_ok, allow, legacy, local_roots, path_scan, path_suffixes. No folder-exclusion key. The one line_ok row is `logs/journal/*.jsonl`. forge/project/refs.json holds only allow rows.
- Not refs keys, for context: forge/project/project.json::project_files lists `"measure/**"`. forge/tools/project.py holds `"measure_root": (_path, True, "the folder of measuring runs, held back from a push")`.

(d) Tool that copies run output into the judge's folders:
- measure/runs/20261226-story-thin-3/tools/thin_outcomes3.py. Its header: "Full copies (with images) go to JUDGE (outside the repository)". put() does `shutil.copyfile(src, dst)`; `shutil.rmtree(JUDGE)` runs first. JUDGE defaults to "C:/QAFactory/mybooks-judge-thin-3". It writes text subsets into the run folder RES (measure/runs/20261226-story-thin-3).
- measure/tools/seeded.py writes `judges/` inside run folders: `put_file(os.path.join(ex.out, "judges"), jrow["run"] + ".txt", ...)`. It copies nothing to a judge folder.
- Writes to forge/refs.json: none. Search: Grep `judges|shutil|copy2?\(|copytree|refs\.json` over measure/tools and measure/runs/*/tools; the refs\.json term matched nothing. Positive control: the same grep matched shutil and judges lines.
- Judge-named files under measure/: 5,167 files match `measure/**/*judge*` (judge folders of forge-roles runs, e.g. measure/runs/forge-roles/critic/20261201/judges/...), plus judge_questions.py in three story folders.

## Q2. thin_outcomes3.py and judge_questions.py

- Glob `measure/**/*thin_outcomes*` (positive control: the same glob returns judge files elsewhere): one file, measure/runs/20261226-story-thin-3/tools/thin_outcomes3.py, header `# card: L-646CWD`. No thin_outcomes4 or 5 exists.
- Zero questions for a story: thin_outcomes3.py counts rows and then prints:
  `print("outcome-%s: %d questions with answers" % (letter, n))`
  Before that: `n = 0`, then `for r in rows: if r[0] != run or ...: continue` and `n += 1`. The header-only questions-answers.md is still written. No warning. The exit comes from the last line, `raise SystemExit(1 if left else 0)`, which depends on leftover arm words only. For the quality sample: `if not order: body = ["none written"]`.
  So with 0 questions: a printed count of 0, silent otherwise, exit not affected.
- judge_questions.py has three copies: measure/runs/20261228-story-thin-4/tools, measure/runs/20261228-story-thin-5/tools (header: "The fifth pass's copy: her words are read from `her word ...` in questions.md alone"), measure/runs/20261229-story-thin-6/tools. Each loop ends with `print("outcome-%s: %d groups of questions" % (letter, n))` (line 35 in -4, 36 in -5, 35 in -6). No warning, no exit call, and `if not body: continue`. The zero case is the same in all three.
- Fifth pass (20261228-story-thin-5): its tools folder holds judge_questions.py and even.py. judge_questions.py's header says `Usage: ... (from the repository root, after thin_outcomes3.py)`. This is what the file says; no run record was read.
- Live check 29.12.2026: measure/runs/20261229-live-check. Glob `measure/runs/20261229-live-check/**` lists no tools file (it holds stages.jsonl, questions.md, README.md, out/, questions/). The 20261229-story-thin-6 folder holds judge_questions.py, plain_questions.py and both6.py; the grep for questions/jsonl/README matched neither both6.py nor any other file in its tools. Glob `measure/runs/20261230*`: no folder. Glob `measure/runs/20261228*`: the story-thin-4 and -5 folders.
- Behaviour: the three judge_questions copies share the zero-case path. thin_outcomes3.py is used by none of the live-check or thin-6 folders, as far as the files show.

## Q3. Pre-hand-over check of stages.jsonl against questions.md and README

No tool reads both. Searches: Grep `stages\.jsonl|questions\.md` over measure/tools/**/*.py and measure/runs/*/tools/**/*.py (positive control: it matched the known lines below). Grep `(?i)jsonl|README|questions` over runs/*/tools/*.py.
- measure/tools/arm.py, the function whose docstring starts "(the rows of every stages.jsonl, whether a line was unreadable)": `Path(work, PKG, "free").glob("*/stages.jsonl")`. Reads stages.jsonl in the measured clone only. No questions.md, no README.
- measure/runs/20261226-story-thin-3/tools/brief_cost.py: stages.jsonl appears only in the header comment ("by the `critic` and `fix` fields of stages.jsonl"). No questions.md, no README.
- measure/runs/20261226-story-thin-3/tools/thin_outcomes3.py: `rows = [... io.open(RES + "/questions.md", ...) ...]`. No stages.jsonl.
- measure/runs/20261228-story-thin-4, -5 and 20261229-story-thin-6 tools/judge_questions.py: `for l in io.open(RES + "/questions.md", encoding="utf-8")`. No stages.jsonl. Its FILES listing excludes README by name in the answers folder.
- measure/runs/20261229-story-thin-6/tools/plain_questions.py reads questions-answers.md, not questions.md.
- Compare: no tool compares a stop count to a question count, and none reads the README answers.

## Q4. Work-list records (forge/worklist.yaml, one JSON object per line; state and last history entry read from each record's line)

- L-642XKW | state: done | for: lead | last history note (2026-12-28T03:08:05Z, open to done): "the hook reads a variable set in the same command; the residuals are named in its text"
- L-707ZSB | state: in_work | for: lead | last history note (2026-12-29T05:12:11Z): "The last two pages accepted, project.md and move-from-old-kit.md, on pull request 390"
- L-710CWD | state: done | for: lead | last history note (2026-12-29T14:31:14Z): "The story runs by its own command alone (W-893CWD); in main with pull request 344"
- L-724SKE | state: done | for: lead | last history note (2026-12-29T01:15:19Z): "merged by pull request 382; the counts stay out of this repository's journal by the key journal_tokens; where they go is L-730SKE"
- L-725SKE | state: open | for: lead | last history note (2026-12-30T05:57:29Z): "condition: Владелец добавляет в настройки разрешение на чтение облачных сессий"
- L-730SKE | state: open | for: lead | last history note (2026-12-30T06:05:24Z): "condition: Владелец пишет в сессию с компьютера, тогда Лид запускает пробную облачную сессию"
- L-749ZSB | state: open | for: lead | last history note (2026-12-29T22:16:41Z; the record has two history entries): "number by 3ddd721b-c848-4814-bef6-dfeb48eea2f2"
Row numbers in forge/worklist.yaml: L-642XKW, L-707ZSB, L-710CWD, L-724SKE, L-725SKE, L-730SKE, L-749ZSB each on one line. State lines confirmed by Grep `"state": "[^"]*"` with -n.

## Q5. forge/CLOUD.md and the retro line

- forge/CLOUD.md does not say it. Grep `requests by role and model` on forge/CLOUD.md: "No matches found". Positive control, same file and tool, pattern `(?i)requests by role|by role and model|retro`: matched line 33 ("Three of five retros of 24.12.2026 stood only on their session branches: ...") and line 7 ("...its plan critic [private], by its retro, before the clash was seen").
- The string stands elsewhere: forge/tools/retro.py contains `TX_REQ, TX_ONE, TX_PROSE = "requests by role and model: ", "one-call turns: ", ...`. Grep (positive control: the same pattern matched in retro.py) also finds it in logs/retro/fd592104-3956-41da-8897-e856c5e4a36c.md and other logs/retro files, and in forge/calibration.md.

## Q6. Private numbers

- Search form: Grep `(?i)private|spend|usage` (content, -o), one file each.
  - forge/CLOUD.md: no match. Positive control: the Grep `(?i)\b\d[\d,.]*\s?K\b...tokens` on the same file matched line 7.
  - forge/COORDINATOR.md: one hit, quoted: "- Usage limits roll back on Monday evening." It gives no number. Positive control: the same grep matched "Usage" here.
  - CLAUDE.md: one hit, the word in "since fewer turns spend fewer tokens" (a Worker duties bullet). Not a rule on numbers.
  - forge/project/COORDINATOR.md: no match.
- What stands about numbers: forge/CLOUD.md line 7 states "the cloud Lead used about [private] tokens and its plan critic [private], by its retro" (a case note). A token-usage search with the regex `\b\d[\d,.]*\s?K\b...tokens` found only that line in the four files. No rule in those four files forbids such numbers.
- Pre-commit checks in forge/tools (Grep `(?i)private|spend`, -o): spend.py module docstring: "The page holds conversation titles and the owner's spend, so it is written only where memory.py writes: never inside a git work tree." memory.py refusal: "memory folder %s lies inside the git work tree %s: the texts are private, move it out". project.py: `"spend": (_spend, True, "the token spend page: the project groups by session folder")`. spend-texts.json holds "spend" and "private" as text. No check in forge/tools was found that scans commits for numbers. Grep `(?i)pre.?commit` over forge found about 30 files (for example forge/tools/journal.py, dispatch.py, hooks/session_start.py), none read in full.
- owner-words.yaml: Grep `(?i)private|spend|usage` → 41 lines (positive control: Grep `(?i)forge` on the same file → 784 lines). Not all opened.
- forge/owner-words.yaml::W-931ZSB (kind word; no `text` key; cut to 400 chars across the fields):
  "asked": "the sums of her token usage found on a public branch: may they be public; the Lead's words that he would find a closed place for the count of tokens"
  "open": "No sum of her usage enters a file of this public repository; the shares may. The count of tokens by session (L-724SKE) goes to the private repository of the memory texts (L-730SKE), not into the journal here; executor: lead"
  "words" (owner's words, verbatim): "«оставь» (to the option: keep the history, the new files hold no sums); «мы же собирались хранить память в закрытом репозитории, можно и цифры там хранить»"
- forge/owner-words.yaml::D-175SKE (kind decision), "text" cut at 400 characters (counted by hand): "This amends point 1 of D-35 and says so; it does not supersede it. By the owner's word W-925SKE the texts the memory search reads (<memory>/text, built by forge/tools/memory.py) may be kept in a private repository of the owner, so that a cloud session can search conversations when her computer is not at hand. Nothing else moves: the originals (the xz archive of transcripts), the index and the"

## Trail
Greps: `measure/runs|spec\.ts` (forge/refs.json, count); `forge/tools|forge/specs` (forge/refs.json, count); `measure/runs|spec\.ts`, `"file": "measure/runs`, `"token": "card line"` (forge/project/refs.json, count); `measure` (forge/*.json, content); refs.py patterns exclude|SKIP|glob|startswith (content); `SKIP|exclude|measure|def files_of|def tracked` (ratchets.py); `(?i)judges|shutil|copy2?\(|copytree|refs\.json` (measure/tools and runs/*/tools .py); `stages\.jsonl|questions\.md` (same); `(?i)jsonl|stages|questions|README` (brief_cost.py; runs/*/tools/*.py); `0 questions|...|warn|sys.exit` (thin_outcomes3.py); globs `measure/**/*judge*`, `measure/**/*thin_outcomes*`, `measure/**/tools/**`, `measure/runs/2026122*/**`, `measure/runs/2026122[89]*/**/*.md`, `measure/runs/202612[23]0*/**`, `measure/runs/20261229-live-check/**`, `measure/runs/20261228-story-thin-5/tools/**`, `measure/runs/20261230*`, `measure/runs/20261229*`, `measure/runs/20261228*`, `measure/runs/{...}` (brace form, returned nothing).
Work-list: `"id": "L-(724SKE|725SKE|730SKE|710CWD|642XKW|749ZSB|707ZSB)"` (-o, -n); `"state": "[^"]*"` (-o, -n); `^.{0,40}L-724SKE.{0,60}`. Reads: forge/worklist.yaml lines of the seven records (single-line reads), plus lines 789–790 for context.
Q5/Q6: `requests by role and model` (forge/CLOUD.md; forge/tools/retro.py `.{0,80}requests by role.{0,80}`; logs/retro/*.md; repo-wide `(?i)requests by role` files_with_matches); `(?i)by role and model|requests by` (retro.py count); `(?i)private|spend|usage` on forge/CLOUD.md, forge/COORDINATOR.md, CLAUDE.md, forge/project/COORDINATOR.md; `(?i)private|spend` on forge/tools; `(?i)pre.?commit` on forge; `(?i)spend|private|usage` on forge/hooks; `.{0,120}(spend|private).{0,120}` on forge/tools/project.py; `.{0,100}private.{0,100}` on forge/tools/memory.py; `\b\d[\d,.]*\s?K\b...tokens` on the four rule files; `"id": "(W-931ZSB|D-175SKE)"` and `.{0,600}` on forge/owner-words.yaml; counts of `(?i)private|spend|usage` and `(?i)forge` on owner-words.yaml; globs `forge/tools/*{check,commit,push,secret,private,scan}*`.
Files read whole or in part: forge/refs.json (lines 1–137); forge/tools/refs.py (lines 1–130, 300–390, 530–660 and the functions named above); forge/tools/ratchets.py (160–174, 268–281); forge/project/refs.json (lines 1–12, 150–161); forge/project/project.json (lines 1–30); measure/runs/20261226-story-thin-3/tools/thin_outcomes3.py (all); measure/runs/20261228-story-thin-5/tools/judge_questions.py (all); measure/runs/20261228-story-thin-3 and -6 tool files by grep only; forge/CLOUD.md (lines 1–40); forge/CLAUDE.md line 6; forge/COORDINATOR.md line 106; forge/tools/spend.py (lines 1–32); forge/owner-words.yaml (lines 986 and 992); forge/worklist.yaml (lines 667, 774, 777, 789–792, 797, 816).

## Not done
- No git history was read (no `git log`). The retro's claim that a commit brought 20 spec.ts files and forced hand-added rows is therefore not checked against commits. The state today is what the twin file holds: 106 card-line rows.
- The 106 twin rows were counted, not all opened; only five were quoted. The 41 owner-words lines that match private/spend/usage were counted, not listed.
- measure/runs/20261229-story-thin-6/tools/both6.py and plain_questions.py were not read in full (grep only). Forge/hooks/git/* scripts were not read line by line.
- No tool was run. Results of the thin and judge tools on the live data were not checked; the zero-case behaviour is read from the code.
- Q5 and Q6 searches were by grep; no git or live-state check was made.
- This is a read only report: no judgment on whether any of the above should change.
