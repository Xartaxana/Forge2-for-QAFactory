# Forge as a standalone framework: the table of rewordings of the general principles (L-705ZSB, fork F1)

Status: a proposal of the Architect, 27.12.2026, shown to the owner in chat; not approved yet. Nothing in `forge/PRINCIPLES.md` changes until her word. Node N12 of the frame (`forge/specs/20261227-forge-standalone-phase1-frame-spec.md`) applies it.

Counted by `grep -o -i factory` over each line of `forge/PRINCIPLES.md`: the fourteen principles read as general hold the product's name 14 times, all in four of them (P13 1, P22 5, P25 1, P31 7). P27 does not hold the name; its examples are about testing. Nine lines ship as they are.

## Ship as they are (9)

P1, P3, P9, P10, P11, P12, P14, P15, P18.

## One word changes (3)

| Principle | Now | Proposed |
|---|---|---|
| P13 | "A person's word carries the factory through any gate" | "A person's word carries the system through any gate" |
| P22 | "When the factory cannot cope"; "a principle of the whole factory"; "(the factory's question form)"; "the factory standing still"; "one for the whole factory" | the same five places with "the system" |
| P22 | "the consequences for the person and for the story of each option" | "the consequences for the person and for the work of each option" |
| P25 | "savings live in the factory's own code and flow" | "savings live in the system's own code and flow" |

The tails "(reworded by the owner's word ...)" stay.

## Split in two (2)

A word swap is not enough here: most of the line is about testing. The general part ships with the forge under the same number; the testing part stays with the factory, word for word, as the factory's own principle that says it is the factory's reading of the general one (decided by the Architect: numbers P33 and P34 in the project's principles file; citations of P27 and P31 stay valid).

**P27, general:** Code owns data, the role owns judgement and outcome, the person owns intent. Code reads the sources, assembles the records, carries the person's words, checks keys and cross-references -- and does NOT decide whether an obligation is closed or whether a result is fit; the role decides that, and a tier above accepts its outcome on meaning with a witness; the person decides at gates what only the person knows. A role's rule is the experience of the craft, not a form procedure. A loss in a handover is cured by code only when DATA was lost; lost judgement is cured by a charter, acceptance and a question upward. What else a change could break is the role's judgement, not code's: a tool gives evidence the role reads as hints, and code never calls its index a conclusion.

**P27, stays with the factory (P33):** what code reads (the ticket, diff, attachments and stand, assembles YAML); what it does not decide (whether a case is fit, whether a red is a bug); a role's rule is a tester's experience (where to look for bugs, techniques, how to write a stable e2e); the radius of a change: a blast-radius tool gives evidence the strategist reads as hints, the radius in the plan is the strategist's conclusion with a reason, and code never calls its index a radius nor judges regression completeness by it.

**P31, general:** The system is universal, not uniform: universal means one way of working that fits every project; uniform would mean making every project look the same, which the system does not do. Different working paths for the same thing are a bug, with no exceptions for languages, projects or cases. A stage is the same stage wherever its material comes from and wherever its result goes. So what a project holds its own way (a source, a place, its own formats, and so on) does not change the idea of the work: the same stage reads from it, writes to it or works according to it; following it is not a second path, and this principle never requires one form of every project. For the builders the principle is also about how the system is written: the same action has one implementation. An exception is possible only by the owner's word.

**P31, stays with the factory (P34):** the path is set by the right way of testing, never by the language (a Python project and a .NET one); the flow of testing a story, and of a bug; requirements are collected in full whatever their source; a bug is first found, then checked and proved, then documented; a project's own format of cases or bugs, its test pyramid, its split by environments; a way that contradicts testing logic is asked, never refused and never silently adopted (factory/RULES.md, Every form of the factory is a default); the example of project knowledge reaching every role one way.

## The other eighteen

P2, P4-P8, P16, P17, P19-P21, P23, P24, P26, P28-P30, P32 stay with the factory, unchanged; the owner may move any of them.
