verdict: blocker -- 2 blocking findings (F1 a standing RULES line still sends every finding to the report; F5 Q22 "take" quietly drops four of the old redaction classes); 9 non-blocking; failure_class: recon

# Critic verdict t-2119: factory problems apart (draft 3ee0e9e)

Reviewed: `forge/specs/20261130-factory-problems-apart-draft.md` at 3ee0e9e on w/t-2119 (35,659 bytes, under the 40,000 cap). Base 9ef12f4 is not origin/main (df88df3) but is its ancestor. The commits since then touch none of the quoted texts; part 5's only change there is a forge readers line.

## Verdict lines

- part 1 (places): fit_with_fixes -- all 18 quotes match their carriers; my own search found one missed place, which blocks (F1), one missed borderline place (F2) and a plan sibling (F11).
- part 2 (events): fit_with_fixes -- E1-E10 trace to their carriers; the three events with no producer (E3, E5, E10) are confirmed, but E4 is a fourth (F3), and A6's `template_missing` is an eleventh event (F2).
- part 3 (option b): fit_with_fixes -- (b) keeps one home per fact and adds no store; the cost is stated wrong and the journal half repeats figures C4-6 already has (F4).
- card C4-9: blocker -- Q22 hides a narrowing (F5). Q10 and Q11 are judged on half their purpose (F6, F7). Old details are missing: a broken-table refusal (F8) and the skip of the packer's own output (F10). The card decides FK7 in advance (F9). W-235: kept by K2 and C3-5 K6, once F1 is fixed. W-239: kept, no retro and no question after a story.
- forks: FK7 is the owner's. FK1 is the Lead's, apart from one sub-question for the owner. FK2-FK6 the Lead can close; FK4 and FK5 are already decided by W-235 and AR-16.
- class completeness: I walked the surface "text a person reads": RULES whole, frame 2a-2f, C3-5 and its amending cards (grep `report line|in the report|report's`), A6, C4-5, A28-A30, A35, the plan 1в and v1.6 retro lines. The redaction surface: the old `collect-redaction.json` keys against `factory/data/secret-patterns.yaml`.
- one road: fit -- no language, project or host is excluded. Axis 8 (host transcripts) goes through the host profile and gives a gap line.
- duplication and consistency: F4 (a second cut and refusal figure in one dashboard). none found for a second reader of `record.yaml`: the card reads through C3-1's loader.
- code quality: n/a (draft, no code).
- probe: none -- plan/draft gate, no new behaviour in code.

## Findings

F1 (blocking). RULES "Delivery and reporting", third line, ends: "every finding, bug or gap reaches the report under its own owner". The draft leaves it as is. The draft's "RULES lines touched" names only the reason line, the first line of "Text shown to a person" and the not-ready reason line. Failure scenario: the C3-5 builder walks RULES (RULES "Changing the factory"), reads that a factory-owned finding reaches the report under the owner `factory`, and puts a factory section back. That contradicts W-235, PL17 and PL18. Smallest fix: add PL19 with text such as "every product, person or environment finding, bug or gap reaches the report under its own owner; a factory-owned one is a `factory_findings` row and reaches the collector (W-235)". Add the line to the RULES lines touched and to C4-9's amends.

F2 (non-blocking). Card A6 (Language, part 4) gives a launcher-built form with no template for the chat language the report line «asked in English: no template for <lang>» and says «the missing template is a finding `template_missing`». C3-5's edge «template in English: no <lang> template» (F4) is the same class. Part 1 has neither as quoted or left, and part 2 has no event for `template_missing`. Smallest fix: one "left" bullet in part 1 (a story effect: she was asked in English), or put it in the FK3 class. Add E11 `template_missing` (A6) with a kind row, or `other`.

F3 (non-blocking). E4's writer ("the refused performer, by judgment, through `record.py add`") is the draft's own inference. C3-6 K3 says only: refused, door «add a key row (factory finding)», which is the text of a door, not a writer. So four events have no producer, not three. Smallest fix: mark E4 "NO PRODUCER (door text only)" and name its writer in the "Gaps closed by C4-9" line.

F4 (non-blocking). The Minus of option (b) says "C4-6 grows one view and a project-wide `--all` read". C4-6 Delivers already has `dashboard.py --story <id>|--all`, `--out <file>`, view rows in `dashboard.yaml` (`id`, `group_by`, `figures`), "refusals by label (`unknown` when unlabelled)", `working_file_opened` and passes. A1 (part 4) already gives "cuts per stage and cap". Part 3 item 2 recounts these journal facts in a second figure. Smallest fix: restate the cost as one `dashboard.yaml` view row that reuses the existing figures, plus one new figure (`factory_findings` rows by `kind` and stage, her words under them). No second count of the same journal fact.

F5 (blocking). Q22 says "take", but the take is narrower than the old filter and does not say so. The old `references/collect-redaction.json` holds `secret_key_names`, `header_names` (`authorization`, `cookie`, `x-api-key`...), `credential_url_regex`, `private_ip_ranges`, and the project's own `secret_content_patterns` (config, `machine_facts.py`). C4-9 takes secrets only from `factory/data/secret-patterns.yaml`: 18 rows of path globs and token regexes. Its new table holds paths, users, hosts and e-mails only. Probe on that table, three inputs, zero rows matched (described in words, so that the new rows do not match this file): a JSON object whose password key holds a 10-character value; an https URL that carries a user name and an 8-character password before the host; an authorization header line with a bearer value of 19 characters. Each would reach the archive the person sends outward, and K3 ("a secret ... planted") would pass on a token-shaped secret. Smallest fix: Q22's reason names each old class and where it goes. Key-named values, auth headers, credential URLs and project patterns become rows of the one secret table through its owner card C1-5, which keeps AR-15. Or each goes to `collect-redaction.yaml` as non-secret, or is named as dropped with its residual. K3 plants one input of each class.

F6 (non-blocking). The edge «the receiver sees a half-written journal's last whole line only» has no producer. Q10 drops, as superfluous, the old rule "the boundary is the last `\n`" (collect_pack docstring) together with the byte-prefix tails. Packing whole files copies the partial last line. Smallest fix: Q10 keeps the last-newline boundary for `*.jsonl`, or the edge says that the last line may be partial and the receiver drops it.

F7 (non-blocking). Q11's reason answers only the case of a copied project. The old `project_id` (a hash of remote plus path) also let the receiver tell apart the archives of one project after redaction turns its name into `<project>`. Smallest fix: keep a hash `project_id` in the passport (Q12), or state that the receiver links no archives. Either way the Lead picks with the reason written.

F8 (non-blocking). An old edge is missing. A broken loops or sets table "refuses the whole collect", with the reason "packing without its redaction rules would send unredacted data" (`_REFUSAL_TAIL`). C4-9's edges cover only a residue after a broken table (K3), not an unreadable table before packing. Smallest fix: one edge, "`collect-sets|loops|redaction.yaml` or the secret table unreadable -> refused, nothing written, the door names the file".

F9 (non-blocking). The card decides FK7 in advance. C4-9 amends `conductor.md` with «her words about the factory ... -> `person_words`» and lists `person_words` in the kind enum. FK7 says this needs the owner's word on TQ-46, which is a "берём" in the Lead's assessment, not a `W-` record. Smallest fix: mark the conductor line and the `person_words` kind "after FK7", or leave them out until the word comes.

F10 (non-blocking). The packer's own output is not skipped. Archives and `mark.json` live under `<work_root>/collect/`, and the sets glob under `work_root`. The old `never_content` had `state/collect/**`. Without a skip, the second `pack` packs the first archive, and K5 ("only the manifest and `unchanged` rows") fails or K7 lists it as an unknown file. Smallest fix: a sets row `collect/*.zip`, `collect/mark.json` -> skip "the packer's own output". The words files stay taken.

F11 (non-blocking). A plan sibling of PL2-PL4: the open-items line «известно только, что цена видна на дашборде и в ретро (P18)» still names the retro as a place where the price shows. Smallest fix: amend it to «на дашборде» (W-239), or list it under "left" with its reason. The «утренний вопрос 3 (ретро — по желанию)» in the v1.6 record is history and may stay.

## Seam and class notes

- Growth. Beyond the old skill and the owner's words the card adds: `ask.py --scope project` (required by AR-16; FK5 names the cost), `factory-problem-kinds.yaml` (data, AR-1), the view (asked for by W-238), and the conductor line (F9). Nothing else. The old mechanics it drops (prefix tails, `--extra`, activity capture, `install_id`) shrink it. No finding beyond F9.
- Superfluous verdicts: Q6, Q8, Q14 and Q17 hold. Q10 holds except for the boundary (F6). Q11 holds only in part (F7).
- Old rows missing from the table, besides F5, F6, F8 and F10: `--json`, exit codes 0/1/2, `excerpt_lines`, the redactor's decoding limits (`unescape_rounds`, `percent_rounds`, `max_json_depth`). The last three belong to F5's fix: the read-back must see an encoded secret.
- The variety walk is present (axes 8, 9, 10, 13; the rest are named "none" with a reason).

## Forks

- FK1: the mechanism is the Lead's (RULES "One action, one way" decides it for (b)). The plus "she can look at it any time" is a reading of W-235 ("пользователю совершенно не нужны дефекты фабрики") that goes beyond the report. Whether the person sees a factory-problems view at all is the owner's sub-question. Ask it with FK7. The draft does not use W-236 ("виджет дашборда который и раньше был", about the By agent view) as an owner's word on this view.
- FK2: the Lead closes it. Place (a) follows the frame layout; phase (i) follows plan row В27.
- FK3: the Lead closes it under W-235 and PL17 (the story effect stays, the factory fact goes to a row): rec (c).
- FK4: not a fork. (b) keeps factory text in a test report, which W-235 forbids; the reader "us" does not change the document's kind.
- FK5: not a fork. (b) breaks AR-16 ("every text to the person via `ask.py`").
- FK6: the Lead closes it. It changes the option wording of an accepted A28 text (P9, FR-3).
- FK7: the owner's word. TQ-46 is the Lead's assessment.

## Spot-checks

- All 18 PL quotes were read in their carriers: plan lines В27, 1в doc 4, the table, block 5 and v1.6; frame 2d, section 5 and F3; part 3 C3-5 rows `test_report` and `retro`; part 7 A27 (C3-2, C3-5); part 8 A29 amends; part 10 L15; RULES (three lines). Each matches, cut with `…` only.
- Owner words W-230 and W-235..W-239 come from `words.py show` (main checkout) and are byte-equal to the draft's table.
- Q19 «да, брать»: in plan row В27. Positive control: the same python search found «зависш» elsewhere.
- Q1 and Q2 (text, price, How to answer), Q3, Q4, Q5 and Q7: old SKILL.md steps 2-4. Q9: `--since install`. Q20: collect_stall K1-K7, `DEFAULT_QUIET_HOURS = 24.0`, loops L1-L8. Q21 and Q26: `never_content` and the unknown-file row. Q23, Q24 and Q25 (part 25,000,000 B, file 16,777,216 B): the docstring and `limits`. Q27: `summary_lines` "at most 12 lines", "delete it if you do not want to send it". Q12: `install_date` and `package_modified`. That is 16 rows checked, all matching.
- Part 2: E1 (frame 2c "Over an `owner: data` rule it also writes `factory_findings`"; C3-3 K6), E2 (A28 (b) "pass, filed as a factory defect"), E3 (part 4 A1, part 5; C4-6 only reads), E5 (frame "Out: `decisions` rows ... F43"), E6 (RULES ban line), E7-E9 (as PL12, PL14, PL15), E10 (TQ-46 row of the topic file, no writer named). All hold.
- Journal kinds `cut`, `drift`, `no_move`, `claim_broken`, `stand_unknown`, which part 3 reads, exist in parts 4, 4-3 and 8. Positive control: `no_move` hits 11 files.

## Trail

- Read: dispatch d-2119c; the draft (whole); RULES (whole); part 3 C3-5 (whole) and C3-6 K3; part 3b C4-1, C4-5 K4 and C4-6 Delivers; frame lines 45, 91, 121, 135, 140, 152, 286 and 330; part 4 A6 (line with `template_missing`); part 8 A28 (b); plan lines 466-470, 758-768, 850-870, 1511-1516, 1747-1750, 2121-2126 and row В27; the topic file row TQ-46; old SKILL.md (whole), collect_pack.py lines 1-80, `summary_lines` and the arguments, collect_stall.py lines 1-40, collect-sets.json and collect-loops.json (whole), and the keys of collect-redaction.json.
- Searches (python `re`, case-insensitive, utf-8; positive control: frame `factory_findings` and plan «Дефекты фабрики» are hit): `factory[ _-]?(defect|finding|problem)|retro(?!\.py)\b|closing question|factory's (own|bookkeeping)|marked as the factory|factory-owned` over spec parts and RULES. `(in|into|under) the (test )?report|report's|report line|named once in the report|in the report` filtered by `factory|floor|host|not built|lease|stand|cap|gap|unknown`, which gave the A6 hit. `ретро|дефект\w* фабрик|бэклог` over the plan.
- Probe of the secret table: python over `factory/data/secret-patterns.yaml` token rows on three samples, output `[] [] []`.
- `git merge-base --is-ancestor 9ef12f4 origin/main` -> ancestor; `git diff --stat 9ef12f4 origin/main` gave part 5 (a forge readers line) and part 9.
