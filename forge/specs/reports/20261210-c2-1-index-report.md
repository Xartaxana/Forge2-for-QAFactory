# C2-1 index report (t-10083PKP)

Rows written in factory/data/craft-pages.yaml: schema, common (rule, manifesto_goal, 6 critic_criteria), 14 pages, 8 not_carried rows (one per id). One row in forge/mechanisms.json.

dispatch check: clean

Sourced:
- common.critic_criteria: A34's amends lines for `common`: A34 L1, L3 (two lines: not-looked/voids, and answer each How checked criterion), L5, A33 L14 (file that will not open), A35 L12 (quote, do not paraphrase). Short rewordings, not verbatim.
- statements: exactly the map's ids. Not used: D-ids (D1, D4) that C2-3's report suggested, since the map's page lines do not give them as page ids.
- critic_criteria: from the builders' index rows (C2-3, C2-4a, C2-5); requirements, questions, report, exploration, deep-look, stand derived from their own Outcome sections (no index row existed). bug: from C2-5 report.
- titles: H1 of the page where it carries the index form; requirements/questions/report titles are mine (their H1 is a bare word); manual-pass, test-code, red-analysis from the builders' reports.

Could not source / left:
- `stages` [] and `seeded_set` null as asked.
- Card marker line "card: C2-1" cannot be a first line: the file is JSON, which holds no comment.
- A34's `common` text has no verbatim wording given; the six lines are my condensation of the cited L-lines.

similar: grep -rl "critic_criteria" factory/ forge/specs/reports -> only the page reports (text, not data); positive control: grep -c "stages" same set found hits; each: differs: no other index file exists.
friction: Read/Grep/Bash about 14 calls, 0 refusals.
carry: C2-1 -> factory/data/craft-pages.yaml (index only; rows stay in the merged pages).
