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
