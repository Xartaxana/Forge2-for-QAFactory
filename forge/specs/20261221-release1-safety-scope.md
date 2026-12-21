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

## Rulings on the address check plan review (critic t-10757IMT, forge/specs/reviews/20261221-t-10757IMT-address-check-plan-review.md), the Architect 21.12.2026
The plan drew a blocker again, and its blocking findings share one root: an address with no scheme, the walk of a web call's input, and her answer across ports. The plan is cut once more before its fix round; these lines replace rulings 2 and 5 above and the order line.
- An address is only a word that opens with `scheme://`, in a command whose command word is a listed sender. A word with no scheme is never an address: `host:port`, `user@host`, `host:path` are the remainder, named once.
- The first sender list: `curl`, `wget`, `http`, `https`. The remote-shell and copy programs leave it: their operands carry no scheme, so the check asked a question and caught nothing (finding 9).
- A call of kind `web` is not judged for addresses in this release: remainder, named once (findings 10, 11).
- No project knowledge is read by the check. The door's move that needs no person: "use a local address, or leave it out and name it in your answer".
- A target is a host and a port. The port is the explicit one or the scheme's data row; a scheme with no row and no explicit port is refused by `Canon` with the door "write the port". No any-port rule (findings 2, 3 (ii), 9).
- Finding 1 as stated: a bracket pair is an IPv6 literal and goes to `Canon`; an authority holding `$`, a backtick, `{`, `}`, `*` or `?` is built.
- Finding 3 (i): the ask drops only local targets; a verified one stays in the question with the line "allowed now; keep_closed closes it". The last row of the same host and port stands; a target row is keyed by host and port, never by glob and branch.
- Finding 4: both nodes are built after the proof node, in the draft's own serial order; Node 1 carries `Needs: the hook command, registration and proof merged`.
- Findings 5, 6, 7, 8, 13: fixed as the review states.
- Finding 12: (i) named in the step's line; (ii) dropped: the seams interface table is parked with the full plans, each node's card carries its own seams.
- Finding 11: the estimate is re-based on the cut; the ceiling of 250 code lines for both nodes stands.
- The hook command's fix round exports the shell reader's command split; Node 2 calls it and does not own `shell.go`.
- Question 1 of the draft's second revision (the size): (a). The ceiling was set on the cards, and the cards stand at 170 and 78 nonblank code lines; the built size is expected near 420 by the overrun measured on this slice's three built nodes. Her verified road stays: without it no stand over the network can be tested. The audit at twice a card's estimate applies to each node as to any other.

## The second measured harness (owner's word W-684IMT, 21.12.2026; record L-562IMT)
Item 2 stands as written: a ready profile only. The owner adds one more row we measure ourselves: Codex.
- First the measurement (builder t-10760IMT): measure/runs/phase4/free-path/safety/e0-hooks-codex.md, in the form of e0-hooks.md. What an experiment of 24.11.2026 in the old repository found on this machine is its starting point, to be measured again: the hooks file of a trusted project, a refusal by exit code lost on the way through the shell that runs the hook, a refusal printed on stdout honoured, a failing hook letting the call pass.
- Then one node after the hook command is merged: the profile's verdict row gains the form the measurement proves for this harness, the hook renders every refusal by that row (the unreadable-input refusals too, since a failing hook there lets the call pass), and `factory/data/hosts/codex.yaml` is filled from the record. A property the record leaves unmeasured stays `unknown:` with its reason, and the road stays on the approved copy for what rests on it.
- The proof node proves the row as it proves the first one. The harness's own trust step is its own question to the person, not the factory's (her decision of 24.11.2026 as the old repository's notes record it).
- Nothing else of the parked profile plan returns: the factory drafts no row itself.

## What the measurement of the second harness changes (record measure/runs/phase4/free-path/safety/e0-hooks-codex.md, builder t-10760IMT, accepted 22.12.2026)
The second bullet of the section above is replaced: on the measured version a refusal by exit code 2 with a text on stderr is honoured, so the hook's verdict form needs no second form. What the row needs instead:
- the registration place `<project>/.codex/hooks.json` and the harness's own two trust steps (project and hook), which are the person's, named to her once;
- the editing tool `apply_patch`: the path is inside the patch text, with no path key, so the hook needs a reader of the paths a patch names;
- on Windows the harness runs commands in PowerShell, a dialect the shell reader has no rows for; without them the proof node names the shell point unproved there and the road stays on the approved copy;
- a failing hook lets the call pass, the same direction as the first harness;
- a subagent's calls carry the parent's session id and an agent id.
A designer drafts the node or nodes for this row with an estimate and returns the forks, first of all whether the PowerShell rows are built for the first release; the owner is given the estimate before anything is built.

## The simple address check leaves the first release (owner's word W-687IMT, 22.12.2026)
Item 4 of "What the first release holds" is withdrawn: after two plan blockers (reviews of t-10757IMT) and an expected built size near 565 code lines the owner moved the simple check to the rest of the addresses, priority 3, record L-563IMT. Nothing is built for it. The sections of this file that brief and rule that check are parked with its draft. What stands in its place: the release names once, where it names the remainder, that the factory does not check where a command sends. The collect door stays its own node and no longer waits for an address node; the second harness's row is ordered against the hook nodes only.

## This file is superseded (decision D-87IMT, owner's words W-688IMT, W-689IMT, W-690IMT, 22.12.2026)
The hook line leaves the factory and the approved-copy requirement with it; one check at stage exit by the project's version control takes their place. Every section above that plans a hook node, a profile row for a hook, the second harness's hook rows or an address point is history. The live plan is the draft the designer writes from forge/specs/20261222-safety-code-review.md and forge/specs/recon/20261222-t-10763IMT-hook-removal-map.md.

