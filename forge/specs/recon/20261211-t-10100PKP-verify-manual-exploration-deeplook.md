# t-10100PKP: verification of the manual-pass / exploration / deep-look digest

Digest: forge/specs/recon/20261211-t-10093PKP-practice-manual-exploration-deeplook.md (proposals 2, 22-31 of forge/specs/20261211-craft-practice-proposals.md). Pages re-read: factory/craft/exploration.md, deep-look.md, manual-pass.md, plus bug.md and report.md for overlap. Every source was fetched with curl and read as extracted text (pdftotext for PDFs); quotes are copied from those texts.

## Gaps

G1 oracles beyond the requirement -- CONFIRMED. Read https://developsense.com/blog/2012/07/few-hiccupps. Quote: "Oracle principles are, like all heuristics, fallible and context-dependent; to be applied, not followed." On a Standards inconsistency: "At least each would be an issue, until those responsible for the product declare whether to follow" it. Fair reading: raising it as a question citing the source is exactly what the source says (an issue, not a bug); the list is open ("This isn't an exhaustive list"). Page: not held -- exploration and deep-look say only that silence is a question; neither names the source.

G2 mission sentence -- CONFIRMED via another source. The cited MoT page is unreachable (see hosts). Read https://www.satisfice.com/download/session-based-test-management (Bach, SBTM article, PDF). Quote: "each session is associated with a mission--what we are testing, or what problems we are looking for." The three-part form "explore X with Y to find Z" (Hendrickson) is not verified by reading; the mission itself is. Page: not held -- deep-look's hypothesis line is per probe, not a session aim.

G3 investigate a breach -- CONFIRMED; partly held on bug.md. Read https://bbst.courses/rimgen/. Quotes: "Identify the shortest number of critical steps necessary." / "Highlight who will be affected by the bug and explain how the bug will affect them." Also "Make sure the failure is reproducible by anyone who follows the steps". Page: bug.md already holds "Keep the fewest steps that still show it", impact as "damage to a person", and repro or "not repeatable"; manual-pass and deep-look do not ask for it at the moment of finding. The proposal's [~] label is fair.

G4 hidden variables -- UNCONFIRMED. Tried https://medium.com/@andrey.dobra/lessons-learned-from-explore-it-by-elisabeth-hendrickson-e251229c08e2: host medium.com refused by the proxy; the book Explore It! is not on a reachable host; no allowed host carries the obvious/subtle/indirect variables text. Page: not held (deep-look names requests, fields, saves, sessions; not an address parameter, stored data, counts or time as variables).

G5 never and always -- UNCONFIRMED. Tried https://medium.com/@andrey.dobra/lessons-learned-from-explore-it-by-elisabeth-hendrickson-e251229c08e2 (medium.com refused); the Hendrickson cheat sheet on www.ministryoftesting.com is behind a bot challenge. Page: not held as a rule; deep-look's merge-loss line uses such an oracle implicitly.

G6 follow the data -- CONFIRMED. The wiki web page is refused (GitHub API bound to session repos); read the same page by cloning https://github.com/SAP/fundamental-ngx.wiki.git, file Exploratory-Testing-Tours.md (section "14. Fedex Tour"). Quote: "follow specific pieces of data through the various part of the software ... check that all parts properly interact with the data." The MoT cheat-sheet half (CRUD zero/one/many) is unconfirmed. Page: not held -- deep-look's "seams" and "counts computed twice" are near it but do not say to follow an entered value to where it is shown.

G7 bring up the error messages -- UNCONFIRMED. http://www.math.uaa.alaska.edu/~afkjm/cs470/handouts/breaking.pdf: host does not resolve (DNS). No allowed host holds Whittaker's attack list that I could locate. Page: not held as a probe; manual-pass judges a message only once it appears.

G8 accessibility quick look -- CONFIRMED, with a wording note. Read https://www.w3.org/WAI/WCAG22/quickref/. Quotes: 2.1.2 "focus can be moved away from that component using only a keyboard interface"; 1.4.4 "text can be resized without assistive technology up to 200 percent without loss of content or functionality"; 4.1.3 status messages "can be presented to the user by assistive technologies without receiving focus". 2.4.7: "a mode of operation where the keyboard focus indicator is visible." Fairness: the rule is a fair quick form; two notes for the page wording -- 4.1.3 cannot be seen on screen, it is read from the role or properties (status, alert, live region) in the markup or accessibility tree; 1.4.4 is about text resize, browser zoom to 200% is the usual way to check it. kapa99.com (vendor) not fetched, not needed. Page: not held -- manual-pass has no keyboard, zoom or status-role check.

G9 smoke failure blocks -- CONFIRMED via another source. Cited https://astqb.org/assets/documents/ISTQB_glossary_of_testing_terms_2.3.pdf: host astqb.org refused. Read https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf, 5.1.3. Quote: typical entry criteria include "initial quality level of a test object (e.g., all smoke tests have passed)". The glossary's smoke/intake definitions themselves are not read. Page: not held -- exploration looks at "does it start" but does not say a dead start blocks further stages.

G10 what got in the way -- CONFIRMED. Read https://rapid-software-testing.com/telling-the-testing-story/ and the post it quotes, https://developsense.com/blog/2018/02/how-is-the-testing-going/. Quote: "we must describe the issues that present obstacles to the fastest, least expensive, most powerful testing we can do." Also read the SBTM article above: the session report has an "Issues" section, "questions or problems that relate to the test process". (Wikipedia, the secondary source, refused.) Page: held for exploration ("what you could not reach") and report.md ("could not check"); not held on the target pages manual-pass and deep-look.

## Contradictions

C1 "The oracle is the requirement, never what the product does" -- CONFIRMED. Read https://developsense.com/blog/2012/07/few-hiccupps (History: "consistent with past versions"; Product: "each element ... consistent with comparable elements in the same system") and https://developsense.com/blog/2023/03/consistency-within-product. Quote: "As testers, we don't need requirements documents or specifications to identify problems." The proposed fix (keep the ban only for the changed screen's current behaviour; other screens, history, docs, standards are cited sources leading to a question) is a fair, not stronger, reading: the source calls such an inconsistency a suspicion, not proof.

C2 boundary line as a fixed set -- CONFIRMED (standard half); cheat-sheet half unconfirmed (www.ministryoftesting.com bot challenge). Read https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf, 4.2.2; tried https://www.ministryoftesting.com/dojo/lessons/test-heuristics-cheat-sheet. Quote: "BVA is a test technique based on exercising the boundaries of equivalence partitions. Therefore, BVA can only be used for ordered partitions." Precision for the rewrite: boundary values come from the partitions (a stated or derived ordered range), in 2-value or 3-value form; empty, long, pasted and negative are other classes chosen by the data type, not boundary values. The deep-look line mixes both into one list.

## Held (spot-checked two, plus one)

H-cautious claims -- CONFIRMED. Cited www.developsense.com refused; same file read at https://developsense.com/presentations/2017-03-TestBash-CriticalThinkingforTesters.pdf (slide 45). Quote: "The product works... so far. We haven't seen it fail... yet. ... There is no test for ALWAYS." The pages' "inconclusive, never a pass" matches.

H-error guessing and fault attacks -- CONFIRMED via istqb.org (cited astqb.org refused). Read https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf, 4.4.1. Quote: "Fault attacks are a way to implement error guessing ... create or acquire a list of possible errors, defects and failures". 4.4.3 also confirms checklists "built based on experience".

H-repro or "not repeatable" (extra) -- CONFIRMED at https://bbst.courses/rimgen/ (quote under G3).

## Counts

Items: 12 (10 gaps, 2 contradictions). Confirmed 9 (G1, G2, G3, G6, G8, G9, G10, C1, C2 -- of these G2 and G9 via another source than cited; G3 partly held on bug.md); corrected 0; unconfirmed 3 (G4, G5, G7); held already 0 in full (G3 partly on bug.md, G10 partly on exploration and report.md). Held spot-checks: 2 of 2 confirmed (plus 1 extra).

## Hosts not reached

- Refused by the proxy (CONNECT 403): medium.com, en.wikipedia.org, kaner.com, astqb.org, www.developsense.com (developsense.com without www works).
- DNS failure: www.math.uaa.alaska.edu.
- Site bot challenge (HTTP 403 "Just a moment..."), not the proxy: www.ministryoftesting.com (all three MoT pages).
- github.com wiki web page refused by the session-bound GitHub API; read via git clone of the wiki repo instead.
- Not tried (vendor, form only): kapa99.com. Not tried (not on the allowed list): glossary.istqb.org, testobsessed.com.
