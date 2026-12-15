# Scout digest t-10358PGG: does the factory package tell the agent to test as a person does? (saved verbatim by the Lead)

Digest t-10358PGG (scout, read-only). Base: /home/user/wt/t-10353PGG/factory/. Keys are relative to it.

ANSWER: Yes in the craft pages, no in START.md. START.md has no rule to test as a person. A free request sees the person-perception rules only if the agent opens the page whose path `context --free` prints. The printed text carries paths only, never the rule text.

(1) Places, verbatim quotes:
- craft/manual-pass.md::Craft: "Walk the check as a user." / "Type as a person types: one character at a time, reading the value and the focus after each" / "Every part of the product meant for people ... is checked as a person perceives it." / "on screen long enough, in words a person can read and act on, not gone or covered before it can be read" / "capture the screen at the moment the message appears and again after the time a person needs, and record how long it stayed" / "for a UI or native visual change, images before and after"
- craft/manual-pass.md::How checked: "Was a message a person must read judged as read, its duration measured, not by its presence?"
- craft/exploration.md::Craft: "Walk as a user."
- craft/deep-look.md::Craft: "look at what is really there (a disabled control, a missing row, an error message are in the page itself" ; "read it as a person would, by the manual-pass rule on what a person must perceive."
- craft/red-analysis.md::Craft: "do what a person would do, a step or a short run at a time, look, decide the next step."
- craft/check-selection.md::Craft: "Whether a person can read and act on what a Then shows is walked by hand, where it is judged as a person perceives it"; "Every function of the story is walked by a check that goes through it as a person does"
- craft/test-code.md::Craft: "Find an element by what a person perceives: its role with its name"; "A field that saves on every change is typed as a person types, not filled whole."
- craft/test-doubles.md::Failures on demand: "Assert the product's outcome (what the person sees, what is stored, ...)"
- craft/stand.md::Craft: "An obstacle the screen shows is cleared and the step run again." (near)
- craft/test-code.md::Craft: "Never automate a check that only shows an element is visible ... it is a smoke observation at most." (near)
- craft/automate.md::Craft: "The permit PDF looks right on a phone" -- handed to a person (near: judgment handed to a person)
- data/assignments.yaml, row stage `product`: "take a first look as a user would, a row per look as you make it" (not in the free row)
- data/craft-pages.yaml, entry manual-pass, critic_criteria: "a message shown to a person is judged as read (duration measured), not by presence" (not printed by context)

(2) Reach:
- START.md: none named. It names `context --free`, the free row, the craft index, and "read the indicated craft pages as needed".
- `context --free` (tools/context/context.go render, renderPointer): prints the free row text, its lines, host status, knowledge, then per action "before you <action text>, read: <paths>". Paths only. The free row text says "Before each, read its listed pages."
- Reached only by opening a printed page: manual-pass, deep-look and exploration/stand by their action paths. Printed under walk-by-hand (test-case, manual-pass, stand, test-data); first-look (exploration, stand); break-flow (test-design, deep-look); analyse-red (red-analysis); choose-checks (requirements, check-selection, test-design); write-test (levels, automate, test-case, test-code, test-data); make-doubles (test-doubles).
- Not printed by free: the assignments `product` row and craft-pages.yaml titles and critic_criteria.

(3) Trail, all case-insensitive (rg (?i) or -i):
- \p{Cyrillic} on factory/: 0 hits. Control, same pattern on /home/user/Forge2-for-QAFactory/forge/BOOT.md: 2 hits.
- Russian words (человек|пользоват|видит|заметн|читаем|секунд|экран|сообщени|глазами|человеку|смотр) on factory/: 0 hits. Control, BOOT.md: 2 hits.
- English: (?i)(\bhuman\b|\bperceiv\w*|\bnotic\w*|readab\w*|\blayout\b|\bscreen\w*|\btoast\w*|disappear\w*|long enough|a few seconds|\bseconds?\b|manual pass|\bUI\b|as a user|user sees|what .{0,15}sees|see what|looks? (right|wrong|at)|\bfont\w*|contrast|flash\w*|time to read) over START.md, craft/*.md, data/*.yaml. Control: "manual pass" hit manual-pass.md. START.md: 0 hits.
- (?i)(message|notice|notification|toast|banner|dialog|shown|colou?r|browser|phone|mobile|typed) over the same globs: reviewed; no further UI-timing rule.
- data/hosts/*.yaml, same perception pattern: 0. Control (?i)(claude|host|profile|hook): 5 and 2 hits.
- data/stages.yaml \bperson\b: 6 hits, all craft-list rows or the owner-decision phrase. Not perception.
- "person" in the package mostly means the owner who decides (e.g. craft/questions-to-person.md); excluded.
- Files read: START.md; craft/manual-pass.md, exploration.md, deep-look.md, red-analysis.md, check-selection.md, test-code.md, test-doubles.md, stand.md, automate.md, levels.md, requirements.md, bug.md, regression.md, test-design.md; data/assignments.yaml, data/craft-pages.yaml (index, manual-pass entry); tools/context/context.go (lines 95-275).

Not done:
- Read matched lines, not every whole page (api-and-contract.md, report.md, test-data.md, bug.md:146-155, regression.md, questions-to-person.md, impact-analysis.md) — judged from match text.
- Did not run `factory context --free`; the reach claim is from the code.
- Only the worktree was searched, not an installed .light-factory copy.
- Did not read knowledge.Context output (project knowledge) or other tools/context files.
