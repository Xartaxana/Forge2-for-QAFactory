# Spec: a manual pass walks the way a person goes (L-493LOQ)

Author: the Lead, session 81af7cf6, 18.12.2026. Card: L-493LOQ. Owner words:
- W-635LOQ («Доделывай всё по свободному запросу»);
- the series after the edit was approved in chat on 18.12.2026 («Да, запускай серию после правки»);
- the goal's limit W-586LOQ: «подкручивать фабрику для поиска именно этих багов нельзя».

## 1. Why (measured)

Record L-493LOQ (n7-8p, n7-6e, n7-7): a walk by hand showed only the screens its planned check named. The steps on the way, such as the form that starts a flow and its answer, ran by API or were never seen. So the page's rule "judge at the moment and again after the time a person needs" never met them.

The U3 recheck repeats the class: `measure/runs/20261218-autotest-recheck/notes.md`, n7-20 and n7-21. In both, the screen a person passes before the checked one was either never looked at or was judged with no look over time.

The checked screen in both runs is a different one. The plans are the same in shape as in n7-17..19, which caught it.

## 2. The change: `factory/craft/manual-pass.md` only

1. **New bullet in Craft**, right after the bullet "Walk the check as a user. ...":

   > - Reach the screen your check is about the way its person reaches it: every screen and answer they pass on the way (where the flow starts, what the product shows after each of their actions, the screens between) is part of the walk and is judged as the next bullets ask, like the screen the check names. A step you take another way to save time (an API call, a script, a direct link, data made before the walk) is said so in the pass, and the screens it skips are named as unwalked.

2. **New line in "How checked"**, after "After each step, did you say what a person has on the screen ...":

   > - Did you walk the screens a person passes on the way to the one your check names, and name each one you skipped and why?

3. **New line in the critic list**, after "what the product shows a person is judged as the person has it ...":

   > - the screens on the way to the checked one were walked, or named as unwalked with why

No other byte of the page changes.

## 3. Universality, error direction, awkward inputs

- **Universal.** The text names no product, screen, message or defect. It reads the same for a web form, a mobile flow, a command-line wizard or a report export with a preview. "Screen" is the page's own word, and the bullet's "what the product shows after each of their actions" covers non-visual answers. It adds no rule about a kind of defect: the perception rules below it already exist and are unchanged. It only widens where they are applied, from the named screen to the whole way there.
- **Error direction.** A walk that now goes the whole way costs more time. The risk is a checker that spends its pass on the way and never reaches the named check. The "said so ... named as unwalked" door keeps that honest: skipping is legal when it is said. The opposite risk, a skipped screen never named, is today's state.
- **Awkward inputs:**
  - The way is long (a checkout of ten screens). Walking all of it is still the person's way. The pass may name the ones left unwalked for time; the existing "what was left unwalked" line takes them.
  - There is no UI way, as in an API-only product. The bullet speaks of what the product shows after each action, so the API answer is the "screen". Nothing new is required.
  - Data must be made before the walk (the `test-data` page). That is a step taken another way, so it is said so, and the screens of making that data by hand are named as unwalked. This bullet does not require making all data by hand.
  - The check itself starts mid-flow ("the reset page"). Its person reached it through the flow's start, so the start is on the way.

## 4. Siblings (fix the class)

Other craft pages that tell an agent to walk a product by hand: `exploration`, `deep-look`, `stand`, `test-case`. The critic checks whether any of them states a walk that starts at the named screen. Such a page gets a pointer to the manual-pass bullet, not a copy, since a rule has one home. Pages that do not walk need no edit.

## 5. Owns, DoD, verification

- **Owns:** factory/craft/manual-pass.md, plus a sibling page only if the critic names one.
- **DoD:**
  - The three texts are in place byte for byte.
  - `git diff` shows only those insertions.
  - `cd factory && go test ./tools/pages_check/...` passes.
  - `python -B forge/tools/ci.py --only pages --base <base> --head HEAD` passes, and so does `--only universality`.
  - There is no Cyrillic.
- **Behaviour check (BOOT: a behaviour change is accepted only by a run):**
  - three full U3 runs n7-23..25 with the same card, seed, model and series script shape as n7-20..22;
  - scored by the Lead against the key;
  - accepted if all three defects are found in at least 2 of 3 runs, with no false bug and with time and cost within the ceiling.

## 6. Revision r2: plan review t-10438LOQ (`forge/specs/reviews/20261218-t-walk-the-way-plan-review.md`)

This section overrides sections 2, 4 and 5 where they differ. All of F1-F9 are taken.

**manual-pass.md, new Craft bullet** (F2, F3, F5, F6). It goes after "Walk the check as a user. ...":

> - Reach the screen your check is about the way its person reaches it. The start (what the person has before this flow: the account and data, made as the `test-data` page says) is not the way; the way begins where this person's flow begins. Every screen and answer they meet on the way (where the flow starts, what the product shows after each of their actions, the screens and answers between) is part of the walk and is judged as this page asks of every step. A step of the way you take by a road its person does not take (an API call or a script in place of their screens) is said so in the pass, and the screens and answers it skips are named as unwalked, with why. A way step that stops or cannot be done is a result as the bullets below say, never a time saving; the named screen is then reached another way, said so, so its own Thens still run; when time will not cover the whole way, cut the way, never the named check, and name what was cut.

**manual-pass.md, "How checked" line** (F6):

> - Did you walk the screens and answers a person meets on the way to the one your check names, and name each one you skipped and why?

**Critic criterion** (F1, F6). It is added to `critic_criteria` of the manual-pass row in factory/data/craft-pages.yaml, never typed into the page:

> the screens and answers on the way to the checked one were walked, or named as unwalked with why

Then the page's generated list is regenerated with `go -C factory run ./cmd/factory pages_check --write-how-checked`.

**Sibling pointers** (F2, F7). Each is a pointer to the one home, not a copy, and each page stays byte-equal outside its insertion:
- test-data, "Making the data", first bullet: "the state the check starts from" becomes "the state the check starts from (where its person's way begins, the `manual-pass` page)".
- test-case, "The start and the preconditions", first bullet: after "the screen", add ", the screen where its person's way to the checked screen begins".
- deep-look, "Go a step at a time": add the sentence "Go a step at a time on the way to the place you break too, as the `manual-pass` page says of the way."
- check-selection "Take the walked path" is the plan-side twin and is already consistent, so it gets no edit.
- exploration, stand, regression and bug get no edit.

**Node answers** (F4, F9):
- project differs: a project form whose case starts at the checked screen is followed; the way is then named as unwalked. The performer finds it; the person's word is in the registry.
- free agent: a free agent walks the way when it judges it needed; the factory gives the same move with a named door.
- RULES headings touched: Universality across projects; Writing factory code ("added tersely"); Contracts between code and roles (the critic criteria row).

**Owns:**
- factory/craft/manual-pass.md
- factory/craft/test-data.md
- factory/craft/test-case.md
- factory/craft/deep-look.md
- factory/data/craft-pages.yaml

**DoD (F1).**
- The texts are in place.
- `git diff` shows only the named insertions plus the regenerated How-checked list.
- `go -C factory run ./cmd/factory pages_check` prints ok.
- `cd factory && go test ./tools/pages_check/...` passes.
- `ci.py --only pages` and `--only universality` pass.
- No Cyrillic.

**Behaviour check (F8).** Three runs, n7-23..25. Besides the three-defect count, the Lead records per run:
- which pages each checker held;
- for each check walked by hand, whether the screens and answers on the way were walked or named unwalked;
- named checks left unreached or inconclusive;
- wall time.

These are compared with n7-20..22, read from their checks files.

Acceptance:
- all three defects in at least 2 of 3;
- no false bug;
- time and cost within the ceiling;
- way coverage not lower than in n7-20..22.

A run on a project unlike U3 is not part of this card.
