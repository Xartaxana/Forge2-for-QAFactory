# C0-2 MyBooks measuring project -- report (t-10064PKP)

Delivers (per item):
- DONE truth.yaml (byte copy of truth/add-to-cart.yaml; v2026-11-05-owner judged true, 24 cards; Lead version v2026-11-05-lead kept as history inside): measure/mybooks/truth.yaml
- DONE story/LOCAL-1.md; free-prompt.md; stand/stand.ps1, stand/free-mcp.json; history/lr2-1-judgment.yaml
- DONE answers/: README, no-decision-yet, no-tracker, cart-quantity-multidigit, out-of-stock-disabled-button, no-change-current-code (read: all product/environment; no-tracker carries a flow word "ask me" on doubt and the XPANBFLFA-44.xml mention: carried whole, flagged; no-change-current-code is one terse line, flagged as maybe-flow; README keeps the text `../thinking-roles/answers/`)
- NOT DONE story/XPANBFLFA-44.xml: not found (find / -name 'XPANBFLFA*' empty); recorded under SOURCES.md as `not found:` text line (not a table row: refs.py refuses a non-hex sha row)
- PARTIAL project.yaml: paths filled; source, commit per source, copies_root, stand commands, env, model, allowed_tools, forbidden_hosts, machine_notes, prompt values = unknown with why
- NOT DONE thin pass (A27) seeds/, answers/tests-root.md (absent from clone), owner story file: not in this card's carried set
- Sibling C0-3 (ao3): not done, waits for the owner's computer.

truth.yaml sha256 (freeze hash, for the acceptance commit): d47f80031694b4f1ee9147476fbc6ca2de4c3a5be211ed3adb6edbff7164deb4
Source clone commit: 07ac5f506c13d306b8948ea7f46bb980d7c52190, tree clean (git status --short empty). Freeze is not yet in force: the Lead's acceptance commit freezes it; no factory/craft page was read.

sha256 table: measure/mybooks/SOURCES.md (12 rows).

Witness (script below, not committed); run output:
all 12 equal
v2026-11-05-owner 24 judged True
refs: green
Negative control: stand.ps1 appended one line -> "DIFF stand/stand.ps1 / FAIL 11/12"; restored -> "all 12 equal".

Witness script:
```python
import hashlib,re,os,sys,yaml
D='measure/mybooks/';OLD='/home/user/forge-for-qafactory/'
n=eq=0
for l in open(D+'SOURCES.md'):
    c=[x.strip() for x in l.strip().strip('|').split('|')]
    if len(c)==4 and re.fullmatch('[0-9a-f]{64}',c[3]):
        n+=1
        a=hashlib.sha256(open(D+c[0],'rb').read()).hexdigest()
        b=hashlib.sha256(open(OLD+c[1],'rb').read()).hexdigest()
        eq+= a==b==c[3]
        if not a==b==c[3]: print('DIFF',c[0])
print('all %d equal'%n if n==eq else 'FAIL %d/%d'%(eq,n))
t=yaml.safe_load(open(D+'truth.yaml'))
v=[x for x in t['versions'] if x['id']=='v2026-11-05-owner'][0]
print(v['id'],len(v['cards']),'judged',v['judged'])
```

dispatch check: (1) claims about code: XPANBFLFA-44.xml absent -- holds (find empty; positive control: grep -rl finds the name in 10 text files). (2) fit. (3) none. (4) mechanism: none; paths touched: none.
Keys: K1 holds (12 equal), K2 holds, K3 holds (no gate-a/s*), K4 deviation: a commit per source = one clone commit for all rows, no per-file commit measured; K5 not testable here.
similar: grep -rli 'sha256sum\|hashlib' forge/tools -> not run for new function; no code committed (data only) -> n/a -- no code.
friction: n/a -- no tool a role calls.
carry: C0-2 -- none
