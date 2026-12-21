# The first release's safety set, narrowed (Architect, 21.12.2026)

Owner's word: W-683IMT, 21.12.2026, to the Architect's question (journal slug `release-scope`). It narrows W-661LOQ to W-666LOQ for the first release; those words stand for the work after it. W-667LOQ (L-519LOQ before the release) is not touched: it rests on the hook slice, not on the profile.

Why: the plans of the harness profile and of the addresses got plan blockers again at revisions 8 and 5 (reviews t-10754IMT, t-10753IMT), no code exists for either, and the scout's count of the full set is about 3475 code lines (forge/specs/recon/20261221-t-10750IMT-release-safety-inventory.md). The shell reader, the one node of the kind built so far, drew 25 findings in two reviews. The common root is judging free text of commands and files. The first release keeps what guards an honest agent's mistake on a harness we measured ourselves, and the owner's trial on a project comes sooner.

## What the first release holds
The threat sentence of the slice stands unchanged.

1. **The hook, whole**, by the cards of forge/specs/20261219-free-road-safety-hook-draft.md and its second part, with the rulings of the seams file that name these nodes: the opened rows (built, t-10755IMT), the shell reader (built, t-10756IMT), then the hook command, the registration with her one yes, and the proof of the hook points with the availability per road. Order: `hook command -> registration -> proof`.
2. **A ready profile only.** A harness is served by a row of `factory/data/hosts/` that we measured ourselves. The hook's `hook` object of that row is the profile; a harness with no such row, or whose row says `unknown:`, is told so once in plain words and works on an approved copy, as the proof node's card already says. Nothing is drafted, probed or promoted for an unfamiliar harness in this release.
3. **The chat-led road on a measured harness** (L-519LOQ, W-667LOQ): after the proof node, as its record says.
4. **A simple address check on explicit outward calls.** One hook point judges two kinds of call and nothing else: a call of kind `web`, and an `exec` call whose command word is a sender named in data. Its literal address operand passes when it is local or the person verified it; otherwise the call is refused with a move that needs no person, then the ask. The check is by the project's known targets, never by words in the address (W-665LOQ). Its spec is drafted by a designer from the brief below and read by a critic as a plan before any build.
5. **The one secret door of collect**, if it stands without the outgoing-text node; the designer of item 4 says whether it does.

## What moves to after the release and the owner's trial
Each is named once in `host_unproven`'s text where a person would otherwise assume it is guarded.
- The profile for an unfamiliar harness: drafted profiles, the launch probe of a drafted profile, the transcript and chat-side proof of a drafted profile, the hook speaking a drafted form, the harness check run when an unknown harness or version is met, the ancestry check, and their text in START.md. Their plan is forge/specs/20261219-free-road-safety-hook-profile-draft.md with part B and the r8 amendment; review t-10754IMT is where its next round starts.
- The address check beyond explicit outward calls: an address in any other command text, an address a write adds to a file, the search for the project's live site, the proof steps that need a drafted profile. Their plan is forge/specs/20261219-release-addresses-outgoing-draft.md with the r5 amendment; review t-10753IMT is where its next round starts.
- Outgoing text: the bodies of a sending call through the secret table.

The rulings of the seams file on the r8 forks of part A and on the closed choices of the addresses r5 amendment are parked with those amendments. A builder of the hook nodes reads the seams file's interface table and the sections that name its node, not the parked ones.

## Brief for the designer of the simple address check
Output: one spec file, at most 15,000 bytes, at most two nodes, a code estimate at most 250 nonblank lines in all. Forks come back as questions with a recommendation.
- Read: the addresses draft (goal, facts, the cards of the targets node, the hook point node and the proof node), its r5 amendment and review t-10753IMT (which findings fall away with the cut, which still bind), the second part of the hook draft (the hook command's card: binding, kinds, doors), the shell reader as built (`factory/tools/hook/shell.go`: the prefix words, the command word, the operands), `factory/data/hook-points.yaml`, `factory/data/knowledge-keys.yaml` (`verified_targets`, `mock_base`, `stand`), the opened rows as built (`factory/tools/opened`, the ask at the ban in `factory/tools/free/ask.go`).
- Judged: a `web` call's address input; an `exec` call whose command word, after the reader's prefix words, is in a data list of senders, and then only its literal operands that are an address with an explicit scheme or a host. Nothing else in the text is read for addresses.
- Passes: a local target (a data row) or a target the person verified; the ask reuses the opened rows' question and answer mechanism where it fits, and says so where it does not.
- Refused: with a door whose first move needs no person (the local stand or the mock base when the project's knowledge names one), then the ask line; at night and in a comparison run no ask.
- Proof: at most one step added to the proof node's probe (a refused send), run when `exec` is granted; no step that needs a drafted profile.
- Direction of error: unsure about an operand of a named sender -> refused; a sender the data does not name, an address built from a variable, an address inside a script or a written file -> the remainder, named once.
- Each node carries `project differs:` and `free agent:` answers, its edges with their invariants, test rows strongest first, red-before, DoD and an estimate.

## Rulings on the address check draft's forks (designer t-10757IMT, forge/specs/20261221-release1-address-check-draft.md), the Architect 21.12.2026
- Question 1, where her verified target is stored: (a), a target row in the opened store, written only by `free said`. The knowledge key `verified_targets` stays unwritten until the full plan.
- Question 2, a host with no scheme: (a), only a host the project's knowledge names; any other dotted word is the remainder.
- Question 3, no ask unattended: (a), the hook always prints the ask line and the ask itself refuses in a comparison or night run with a door that needs no person.
- Question 4, the first sender list: (a), without the version-control program; it is named in the remainder.
- Question 5, a web call's refusal: (a), judged and named as not proved; `Guarded` is unchanged.
- The collect door is its own small node, built by the card "Collect on the view, one secret door" of the full addresses draft without its need of the outgoing-text node; it follows Node 2.
- Order: Node 1 is built once the hook command is merged (they share adapter.go); Node 2 after the proof node.
