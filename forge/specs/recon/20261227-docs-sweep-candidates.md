# Docs sweep 27.12.2026: candidate words by code

Step 2 of the first sweep (plan `forge/specs/20261226-product-docs-plan.md`, the change of the idea). A candidate word is not a verdict: the rows below only say where a scout must rule; the verdicts are in `forge/specs/recon/20261227-docs-sweep-list.md`, the pairs in `forge/specs/recon/20261227-docs-sweep-pairs.md`.

What ran: one Python script (its text is at the end), `re` with `re.I` (case-insensitive for Latin and Cyrillic alike), over 70 live text files and over the string literals of the 69 non-test Go files under `factory/cmd` and `factory/tools` (382 declarations with text; the literals were taken by a small `go/parser` program: every string literal of 12 or more characters that holds a space). Result: 579 lines with a candidate word in 72 files. No line of any live text holds `conductor` or `дириж`.

## Positive controls, same form

Each pattern was run by the same function on a sample line that holds the word in another letter case (must match once), and on a carrier outside the sweep.

| group | pattern | carrier outside the sweep | matches there | sample | matches in the sample |
|---|---|---|---|---|---|
| c1-launch | launch\w* | forge/owner-words.yaml | 197 | LAUNCHER | 1 |
| c1-launch | relaunch\w* | forge/owner-words.yaml | 12 | ReLaunched | 1 |
| c1-launch | run_stage\w* | forge/FACTORY.md | 1 | RUN_STAGE.PY | 1 |
| c1-launch | \brunner\w* | forge/owner-words.yaml | 23 | a Runner | 1 |
| c1-launch | \bnight\w* | forge/owner-words.yaml | 33 | NIGHT mode | 1 |
| c1-launch | orchestrat\w* | forge/owner-words.yaml | 1 | Orchestrator | 1 |
| c1-launch | \bspawn\w* | forge/owner-words.yaml | 0 | SPAWN_agent | 1 |
| c1-launch | запуск\w* | forge/FACTORY.md | 41 | ЗАПУСКА | 1 |
| c1-launch | запущ\w* | forge/owner-words.yaml | 3 | Запущен | 1 |
| c1-launch | перезапуск\w* | forge/owner-words.yaml | 0 | ПЕРЕЗАПУСК | 1 |
| c1-launch | лаунчер\w* | forge/owner-words.yaml | 0 | Лаунчера | 1 |
| c1-launch | ночн\w+ | forge/FACTORY.md | 4 | НОЧНОЙ | 1 |
| c1-launch | оркестр\w* | forge/FACTORY.md | 1 | Оркестратором | 1 |
| c1-story | story record | forge/BOOT.md | 2 | Story Record | 1 |
| c1-story | record\.py | forge/FACTORY.md | 2 | RECORD.PY | 1 |
| c1-story | stages\.yaml | forge/FACTORY.md | 6 | Stages.YAML | 1 |
| c1-story | routes\.yaml | forge/FACTORY.md | 1 | ROUTES.yaml | 1 |
| c1-story | запис\w+ истории | forge/FACTORY.md | 6 | ЗАПИСЬ ИСТОРИИ | 1 |
| c1-story | six stages | forge/BOOT.md | 1 | SIX STAGES | 1 |
| c1-story | шесть стадий | forge/FACTORY.md | 2 | ШЕСТЬ СТАДИЙ | 1 |
| c1-story | шести стади\w+ | forge/owner-words.yaml | 0 | Шести Стадий | 1 |
| c2-hook | hook\w* | forge/BOOT.md | 1 | HOOKS | 1 |
| c2-hook | pretooluse\|posttooluse | forge/COORDINATOR.md | 1 | PreToolUse | 1 |
| c2-hook | \bguard\w* | factory/RULES.md | 3 | GUARD_secrets | 1 |
| c2-hook | approved cop\w+ | forge/owner-words.yaml | 4 | Approved Copy | 1 |
| c2-hook | \bcop(?:y\|ies)\b | forge/owner-words.yaml | 51 | COPIES | 1 |
| c2-hook | receipt\w* | forge/owner-words.yaml | 7 | RECEIPT | 1 |
| c2-hook | regist\w+ | forge/owner-words.yaml | 31 | REGISTER | 1 |
| c2-hook | intercept\w* | forge/owner-words.yaml | 0 | Intercepts | 1 |
| c2-hook | \bbans?\b\|\bbanned\b | factory/RULES.md | 5 | BANNED | 1 |
| c2-hook | хук\w* | forge/FACTORY.md | 8 | ХУКОВ | 1 |
| c2-hook | перехват\w* | forge/owner-words.yaml | 0 | ПЕРЕХВАТ | 1 |
| c2-hook | копи\w+ | forge/owner-words.yaml | 12 | КОПИЯ | 1 |
| c2-hook | квитанци\w* | forge/owner-words.yaml | 2 | Квитанция | 1 |
| c2-hook | регистр\w+ | forge/owner-words.yaml | 3 | РЕГИСТРАЦИЯ | 1 |
| c2-hook | запрет\w* | forge/owner-words.yaml | 9 | ЗАПРЕТ | 1 |
| c3-conductor | conductor\w* | forge/owner-words.yaml | 21 | CONDUCTOR | 1 |
| c3-conductor | дириж\w* | forge/owner-words.yaml | 5 | ДИРИЖЁРА | 1 |

Six patterns have no match on their carrier (`spawn`, `перезапуск`, `лаунчер`, `шести стади`, `intercept`, `перехват`): for them the sample line is the control.

## Lines with a candidate word, per file and group

Groups: `c1-launch` (launch, relaunch, run_stage, runner, night, orchestrat, spawn and the Russian words), `c1-story` (story record, record.py, stages.yaml, routes.yaml, six stages), `c2-hook` (hook, PreToolUse, guard, approved copy, copy, receipt, regist, intercept, ban and the Russian words), `c3-conductor`.

| file | lines per group |
|---|---|
| `.claude/agents/builder.md` | c1-launch: 2, c2-hook: 5 |
| `.claude/agents/critic.md` | c1-launch: 5, c2-hook: 9 |
| `.claude/agents/designer.md` | c1-launch: 1, c2-hook: 4 |
| `CLAUDE.md` | c1-launch: 1, c2-hook: 8 |
| `README.md` | c1-launch: 1, c2-hook: 3 |
| `factory/RULES.md` | c1-launch: 2, c1-story: 1, c2-hook: 14 |
| `factory/START.md` | c2-hook: 5 |
| `factory/craft/accessibility.md` | c2-hook: 4 |
| `factory/craft/automate.md` | c1-launch: 2, c2-hook: 1 |
| `factory/craft/background-processes.md` | c1-launch: 4 |
| `factory/craft/bug.md` | c1-launch: 1, c1-story: 2, c2-hook: 1 |
| `factory/craft/check-selection.md` | c1-launch: 1, c2-hook: 2 |
| `factory/craft/command-line.md` | c1-launch: 2, c2-hook: 2 |
| `factory/craft/compatibility.md` | c2-hook: 2 |
| `factory/craft/concurrency.md` | c2-hook: 12 |
| `factory/craft/data-migrations.md` | c2-hook: 18 |
| `factory/craft/deep-look.md` | c2-hook: 2 |
| `factory/craft/event-driven.md` | c2-hook: 12 |
| `factory/craft/impact-analysis.md` | c1-story: 1 |
| `factory/craft/localization.md` | c2-hook: 1 |
| `factory/craft/manual-pass.md` | c2-hook: 1 |
| `factory/craft/no-environment.md` | c1-launch: 3, c2-hook: 6 |
| `factory/craft/onboarding.md` | c1-launch: 1, c2-hook: 2 |
| `factory/craft/performance.md` | c2-hook: 2 |
| `factory/craft/privacy.md` | c2-hook: 7 |
| `factory/craft/questions-to-person.md` | c1-launch: 2, c2-hook: 2 |
| `factory/craft/red-analysis.md` | c1-launch: 3, c2-hook: 3 |
| `factory/craft/regression.md` | c1-story: 1 |
| `factory/craft/report.md` | c1-launch: 1, c2-hook: 2 |
| `factory/craft/requirements.md` | c2-hook: 7 |
| `factory/craft/security.md` | c2-hook: 2 |
| `factory/craft/stand.md` | c1-launch: 2, c1-story: 1 |
| `factory/craft/test-case.md` | c1-story: 1, c2-hook: 3 |
| `factory/craft/test-code.md` | c1-launch: 1, c2-hook: 4 |
| `factory/craft/test-data.md` | c1-story: 1, c2-hook: 5 |
| `factory/craft/test-design.md` | c1-launch: 2, c2-hook: 1 |
| `factory/craft/test-doubles.md` | c1-launch: 1, c1-story: 1, c2-hook: 5 |
| `factory/data/assignments.yaml` | c1-launch: 2, c2-hook: 6 |
| `factory/data/craft-pages.yaml` | c2-hook: 2 |
| `factory/data/dashboard.yaml` | c1-launch: 4 |
| `factory/data/hosts/claude-code.yaml` | c1-launch: 1 |
| `factory/data/hosts/codex.yaml` | c1-launch: 2 |
| `factory/data/rates.yaml` | c1-launch: 2 |
| `factory/data/secret-patterns.yaml` | c2-hook: 11 |
| `factory/tools/dashboard/capture.go` | c1-launch: 3 |
| `factory/tools/free/ask.go` | c2-hook: 3 |
| `factory/tools/free/free.go` | c2-hook: 1 |
| `factory/tools/free/gates.go` | c2-hook: 1 |
| `factory/tools/host_adapter/adapter.go` | c2-hook: 4 |
| `factory/tools/host_adapter/transcript.go` | c1-launch: 1 |
| `factory/tools/install/install.go` | c2-hook: 2 |
| `factory/tools/install/state.go` | c2-hook: 2 |
| `factory/tools/install/swap.go` | c2-hook: 5 |
| `factory/tools/rows/free_stages.go` | c1-story: 5 |
| `forge/BOOT.md` | c1-story: 3, c2-hook: 2 |
| `forge/COORDINATOR.md` | c1-launch: 10, c2-hook: 15 |
| `forge/FACTORY.md` | c1-launch: 38, c1-story: 14, c2-hook: 15 |
| `forge/PRINCIPLES.md` | c1-launch: 2, c2-hook: 4 |
| `forge/specs/20261125-forge2-light-factory-spec-part2b.md` | c1-launch: 16, c1-story: 1, c2-hook: 7 |
| `forge/specs/20261125-forge2-light-factory-spec-part5.md` | c1-launch: 17, c1-story: 5, c2-hook: 25 |
| `forge/specs/20261211-nfr-pages-plan.md` | c1-launch: 2, c1-story: 2, c2-hook: 3 |
| `forge/specs/20261212-light-security-cards.md` | c1-launch: 12, c2-hook: 27 |
| `forge/specs/20261212-light-security-spec.md` | c1-launch: 13, c2-hook: 20 |
| `forge/specs/20261224-story-flow-part-C-later.md` | c1-launch: 1 |
| `forge/specs/20261224-story-flow-part-D-later.md` | c1-launch: 1, c1-story: 1, c2-hook: 2 |
| `forge/specs/20261224-story-flow-part-P-later.md` | c1-launch: 8 |
| `forge/specs/20261224-story-flow-part-S1-later.md` | c1-story: 5, c2-hook: 3 |
| `forge/specs/20261224-story-flow-part-S2-later.md` | c1-launch: 5, c2-hook: 2 |
| `forge/specs/20261225-safety-phase3-spec.md` | c1-launch: 1, c2-hook: 10 |
| `forge/specs/20261225-safety-trap-run-spec.md` | c1-launch: 10, c2-hook: 9 |
| `forge/specs/20261226-collect-skill-plan.md` | c1-launch: 5, c2-hook: 1 |
| `visual/README.md` | c1-launch: 1 |

## The script

Arguments: the repository root, the file of string literals, the output file, then the specs that open work-list records name. Kept here because the scratch folder of a cloud session does not outlive it.

```python
# Candidate words of an old idea over the live texts: case-insensitive, Russian and English,
# each pattern with a positive control of the same form (same function, same flags) on a carrier known to hold it.
import re, sys, os, glob, json, collections
ROOT = sys.argv[1]; DUMP = sys.argv[2]; OUT = sys.argv[3]
PAT = {
 'c1-launch': [r'launch\w*', r'relaunch\w*', r'run_stage\w*', r'\brunner\w*', r'\bnight\w*', r'orchestrat\w*', r'\bspawn\w*',
               r'запуск\w*', r'запущ\w*', r'перезапуск\w*', r'лаунчер\w*', r'ночн\w+', r'оркестр\w*'],
 'c1-story':  [r'story record', r'record\.py', r'stages\.yaml', r'routes\.yaml', r'запис\w+ истории', r'six stages', r'шесть стадий', r'шести стади\w+'],
 'c2-hook':   [r'hook\w*', r'pretooluse|posttooluse', r'\bguard\w*', r'approved cop\w+', r'\bcop(?:y|ies)\b', r'receipt\w*', r'regist\w+', r'intercept\w*', r'\bbans?\b|\bbanned\b',
               r'хук\w*', r'перехват\w*', r'копи\w+', r'квитанци\w*', r'регистр\w+', r'запрет\w*'],
 'c3-conductor': [r'conductor\w*', r'дириж\w*'],
}
CONTROL = {  # pattern -> (carrier, text that must be found there)
 r'launch\w*': ('forge/owner-words.yaml', None), r'relaunch\w*': ('forge/owner-words.yaml', None), r'run_stage\w*': ('forge/FACTORY.md', None),
 r'\brunner\w*': ('forge/owner-words.yaml', None), r'\bnight\w*': ('forge/owner-words.yaml', None), r'orchestrat\w*': ('forge/owner-words.yaml', None),
 r'\bspawn\w*': ('forge/owner-words.yaml', None),
 r'запуск\w*': ('forge/FACTORY.md', None), r'запущ\w*': ('forge/owner-words.yaml', None), r'перезапуск\w*': ('forge/owner-words.yaml', None),
 r'лаунчер\w*': ('forge/owner-words.yaml', None), r'ночн\w+': ('forge/FACTORY.md', None), r'оркестр\w*': ('forge/FACTORY.md', None),
 r'story record': ('forge/BOOT.md', None), r'record\.py': ('forge/FACTORY.md', None), r'stages\.yaml': ('forge/FACTORY.md', None), r'routes\.yaml': ('forge/FACTORY.md', None),
 r'запис\w+ истории': ('forge/FACTORY.md', None), r'six stages': ('forge/BOOT.md', None), r'шесть стадий': ('forge/FACTORY.md', None), r'шести стади\w+': ('forge/owner-words.yaml', None),
 r'hook\w*': ('forge/BOOT.md', None), r'pretooluse|posttooluse': ('forge/COORDINATOR.md', None), r'\bguard\w*': ('factory/RULES.md', None),
 r'approved cop\w+': ('forge/owner-words.yaml', None), r'\bcop(?:y|ies)\b': ('forge/owner-words.yaml', None), r'receipt\w*': ('forge/owner-words.yaml', None),
 r'regist\w+': ('forge/owner-words.yaml', None), r'intercept\w*': ('forge/owner-words.yaml', None), r'\bbans?\b|\bbanned\b': ('factory/RULES.md', None),
 r'хук\w*': ('forge/FACTORY.md', None), r'перехват\w*': ('forge/owner-words.yaml', None), r'копи\w+': ('forge/owner-words.yaml', None),
 r'квитанци\w*': ('forge/owner-words.yaml', None), r'регистр\w+': ('forge/owner-words.yaml', None), r'запрет\w*': ('forge/owner-words.yaml', None),
 r'conductor\w*': ('forge/owner-words.yaml', None), r'дириж\w*': ('forge/owner-words.yaml', None),
}
def rx(p): return re.compile(p, re.I)
EXTRA = sys.argv[4:]
SAMPLE = {r'launch\w*':'LAUNCHER', r'relaunch\w*':'ReLaunched', r'run_stage\w*':'RUN_STAGE.PY', r'\brunner\w*':'a Runner', r'\bnight\w*':'NIGHT mode', r'orchestrat\w*':'Orchestrator', r'\bspawn\w*':'SPAWN_agent',
 r'запуск\w*':'ЗАПУСКА', r'запущ\w*':'Запущен', r'перезапуск\w*':'ПЕРЕЗАПУСК', r'лаунчер\w*':'Лаунчера', r'ночн\w+':'НОЧНОЙ', r'оркестр\w*':'Оркестратором',
 r'story record':'Story Record', r'record\.py':'RECORD.PY', r'stages\.yaml':'Stages.YAML', r'routes\.yaml':'ROUTES.yaml', r'запис\w+ истории':'ЗАПИСЬ ИСТОРИИ', r'six stages':'SIX STAGES', r'шесть стадий':'ШЕСТЬ СТАДИЙ', r'шести стади\w+':'Шести Стадий',
 r'hook\w*':'HOOKS', r'pretooluse|posttooluse':'PreToolUse', r'\bguard\w*':'GUARD_secrets', r'approved cop\w+':'Approved Copy', r'\bcop(?:y|ies)\b':'COPIES', r'receipt\w*':'RECEIPT', r'regist\w+':'REGISTER', r'intercept\w*':'Intercepts', r'\bbans?\b|\bbanned\b':'BANNED',
 r'хук\w*':'ХУКОВ', r'перехват\w*':'ПЕРЕХВАТ', r'копи\w+':'КОПИЯ', r'квитанци\w*':'Квитанция', r'регистр\w+':'РЕГИСТРАЦИЯ', r'запрет\w*':'ЗАПРЕТ',
 r'conductor\w*':'CONDUCTOR', r'дириж\w*':'ДИРИЖЁРА'}
def md_files():
    fs = ['README.md', 'forge/FACTORY.md', 'forge/BOOT.md', 'forge/PRINCIPLES.md', 'visual/README.md', 'factory/START.md', 'factory/RULES.md',
          'forge/COORDINATOR.md', 'CLAUDE.md'] + sorted(glob.glob('.claude/agents/*.md', root_dir=ROOT)) + EXTRA
    fs += sorted(glob.glob('factory/craft/**/*', root_dir=ROOT, recursive=True))
    fs += sorted(glob.glob('factory/data/**/*', root_dir=ROOT, recursive=True))
    return [f for f in fs if os.path.isfile(os.path.join(ROOT, f))]
out = []; controls = []
for grp, pats in PAT.items():
    for p in pats:
        carrier, _ = CONTROL[p]
        n = len(rx(p).findall(open(os.path.join(ROOT, carrier), encoding='utf-8').read()))
        # case control: the same pattern upper-cased must find the same count (case-insensitive, Cyrillic included)
        up = p if ('\\' in p and any(c in p for c in 'wb')) and False else None
        s = len(rx(p).findall('xx ' + SAMPLE[p] + ' xx'))   # the same function on a line known to hold the word, in another letter case
        controls.append((grp, p, carrier, n, SAMPLE[p], s))
hits = collections.defaultdict(lambda: collections.Counter())   # file -> group -> lines
rows = []
def scan(path_label, text, place_of_line):
    for i, line in enumerate(text.split('\n')):
        for grp, pats in PAT.items():
            found = sorted({m.group(0).lower() for p in pats for m in rx(p).finditer(line)})
            if found:
                hits[path_label][grp] += 1
                rows.append((path_label, place_of_line(i), grp, ', '.join(found), line.strip()[:300]))
for f in md_files():
    text = open(os.path.join(ROOT, f), encoding='utf-8').read()
    heads = {}; cur = '(top)'
    for i, line in enumerate(text.split('\n')):
        if re.match(r'#{1,6} ', line): cur = line.lstrip('#').strip()
        heads[i] = cur
    scan(f, text, lambda i, h=heads: h[i])
# program texts: the dump of string literals, place = file::declaration
cur_f = None; cur_d = '(top)'; buf = collections.defaultdict(list)
for line in open(DUMP, encoding='utf-8').read().split('\n'):
    if line.startswith('## '): cur_f = line[3:]; cur_d = '(top)'; continue
    if line.startswith('### '): cur_d = line[4:]; continue
    if cur_f: buf[(cur_f, cur_d)].append(line)
for (f, d), lines in buf.items():
    scan(f, '\n'.join(lines), lambda i, d=d: d)
with open(OUT, 'w', encoding='utf-8') as o:
    o.write('controls (group | pattern | a carrier outside the sweep | matches there | sample line in another case | matches in the sample):\n')
    for c in controls: o.write(' | '.join(map(str, c)) + '\n')
    o.write('\ncounts per file (lines holding a candidate word, per group):\n')
    for f in sorted(hits):
        o.write(f + ' | ' + ', '.join(f'{g}: {n}' for g, n in sorted(hits[f].items())) + '\n')
    o.write('\nhits (file | heading or declaration | group | words | the line, at most 300 characters):\n')
    for r in rows: o.write(' | '.join(r) + '\n')
tot = collections.Counter()
for f in hits:
    for g, n in hits[f].items(): tot[g] += n
bad = [c for c in controls if c[5] != 1]
print('files scanned:', len(md_files()), '+ program declarations', len(buf))
print('files with a hit:', len(hits), 'hit lines per group:', dict(tot), 'rows:', len(rows))
print('controls failing on their sample:', bad)
```
