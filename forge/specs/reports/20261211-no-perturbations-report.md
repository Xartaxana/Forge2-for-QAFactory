# t-10088PKP: perturbations.yaml removed, four ways become deep-look examples

dispatch check: clean (readers outside owns are archive/records; exploration.md names perturbations in a sentence, not owned, see snag)

New rule (deep-look Craft):
> Invent the ways to break the flow from what you see in this product: its requests, fields, saves, sessions and its own specifics. The examples below are a start, never a list. A list of such ways the project keeps is read fresh as its practice, and each entry handed to you gets its outcome (done, or not applicable with why).

Also changed: the oracle rule said "the oracle sentence of the axis"; it now says the "what must hold" of the closest example.

Examples added (end of page):
- A failed request: the server answers 500, or never answers. The page stays alive, the error is told in words, and nothing is lost silently.
- Keyed input: type 12 one character at a time, erase the whole value, paste it, type past the limit, try 0 and -1. The value is kept whole, focus stays, and a refusal is in words.
- A reload right after a save: the page shows what was saved and nothing else.
- State built as a guest, then sign in: nothing the guest built is lost or doubled.

Files: factory/data/perturbations.yaml deleted; `data` key removed from every craft-pages.yaml row (json load/dump indent=2; the diff also drops the comma after `"seeded_set": null` on those lines, as JSON requires); mechanisms.json row removed by line edit.
mechanism paths touched: factory/data/perturbations.yaml, factory/data/craft-pages.yaml, forge/mechanisms.json. axes: not a mechanism change in behaviour (a data file and its index row removed, no gate added). tier: builder. carry: C2-4 -> skipped, no rows move.
snag: factory/craft/exploration.md names perturbations -> reads a removed file -> reword it (not in owns).
similar: grep -ril perturbation factory/ forge/mechanisms.json -> exploration.md (not owned, snag), deep-look.md (fixed), craft-pages.yaml (fixed); control: same grep found the 3 known files.
friction: n/a -- no tool a role calls.
