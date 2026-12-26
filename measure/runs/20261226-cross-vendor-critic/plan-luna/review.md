Findings

1. **blocker — `spec`** (`family_of` / probe, spec §2, lines 56–59, 65): `split("-")[1]` does not establish that an ID belongs to the requested family. For example, `other-opus-5-6` and `claude-opus-5-6` both classify as `opus`; if only the former is reported, the probe accepts it as the served Opus ID. That is a false pass on the fail-closed boundary. Specify and check the ID shape or another unambiguous family relation before accepting a match. The supplied canary proves `claude-opus-5-6` was reported, not that every ID with `opus` in position two is Opus.

2. **blocker — `spec`** (tests, §8 lines 135–161; estimate §0 line 21): the plan estimates about 70 code lines and 110 test lines. `forge/TESTING.md` item 5 caps test lines at code lines for the whole branch; the plan’s own estimates therefore exceed the budget by about 40 lines. The table must name rows to omit, weakest first, or reduce its test estimate with a supported premise. No branch additions are listed, so they do not change this comparison.

3. **Q1 — blocker**: requirements and error direction are not fully met because finding 1 permits an unrelated ID through the family probe. Other traced paths are specified fail-closed: probe status, absent family ID, multiple matching IDs, family-name result, resume mismatch, and result-folder claim order.

4. **Q2 — fit**: for the traced cases left silent, the plan refuses probe errors and malformed output, leaves exact IDs and endpoint IDs unprobed, and resolves judge families before judge launches. No contrary consumer behavior found.

5. **Q3 — fit**: the touched data moves are additive at their named fields; the spec leaves `arm.py` and copied drivers in place and assigns the guide changes to existing sentences.

6. **Q4 — fit**: the named neighbouring paths are covered: arm and judge resolution, exact and endpoint IDs, resume versions on both sides, `due`, and records. No sibling-map walk is owed (`siblings: none`).

7. **Q5 — blocker**: the proposed test table exceeds the volume rule as estimated (finding 2). The probe fake does not invoke a harness, as required. The table covers major edges, but lacks a direct empty `modelUsage` mapping case; current plan says that fails at the non-empty-map check.

8. **Q6 — fit**: no reimplementation of the existing JSON reader or launch path is proposed. Probe goes through `call_arm`; parsing uses `arm.doc_of` and `family_of` is the proposed shared family parser. Positive-control grep (`family_names|endpoints`, case-insensitive, under `measure/`) returned hits in the relevant tools and data.

9. **Q7 — fit**: no new implementation body is present to assess for length or nesting; the builder estimate is not a measured diff.

10. **Q8 — fit**: no package diff exists yet; CRLF cannot be assessed at plan stage.

11. **Q9 — fit**: no shrink-only ratchet rows are raised or named as changed.

12. **Q10 — fit; VARIETY — fit**: the plan names I-1 through I-4 and their intended producers/readers. I-1 flows from resolution through specs, fingerprints and result rows; I-2 from pre-claim refusal and no result rows; I-3 through the common launcher and data-key routing; I-4 through exact run IDs and family-valued config. Existing `model_status` compares `models` keys to `[spec["model"]]` (`arm.py`, `model_status`); the probe’s permitted `unmeasured: model (...)` status is therefore consistent when the raw report contains the family’s full served ID, and the plan separately checks the raw report. The broad parser remains the blocker in finding 1. This is a forge tool, not a factory node.

13. **Q11 — fit**: no role judgment is moved into code and no non-craft text is added for a role to read.

14. **Q12 — fit**: probe routing is shared through `call_arm`; exact and endpoint handling use the stated data conditions. No project-specific branch outside the named exits found.

15. **otherwise:** probe error → refuse; missing family → refuse; multiple family IDs → refuse; family-name ID → refuse; unrelated-family side-call ID → ignored when its parsed family differs, but an unrelated ID with the target token in position two reaches the false-pass case in finding 1. Exact and endpoint IDs → no probe. Same family for arm and judge → one cached resolution; different families → separate resolutions. Resume arm or judge version mismatch → refuse; matching version → continue. Mid-exam version change → EXAMS.md stop condition. F1–F4 follow the Lead’s stated choices.

**Seam and class notes:** The moved `Exam(...)` is proposed after the free checks. `preflight`, packet checks and residual calculation precede it and do not read `ex`; the existing constructor reads prior rows and initializes paths/state. Model-dependent `limits`, endpoint check and result claim remain after resolution. No break from that reorder was found by tracing these readers.

**Spot-checks:** The provided canary copy contains `modelUsage` key `claude-opus-5-6`. The current `arm.py::model_status` returns `unmeasured: model (...)` when reported keys differ from the requested model, supporting the proposed probe status gate for a family request. `sets.yaml` has exact IDs in existing `exams[].model` records, while the proposed data test preserves those records and checks config rows separately. Existing `ask_judge` reads `ex.doc["launch"]["judge_model"]` and otherwise falls back to the run fingerprint; the plan updates `ex.doc` before judge calls.

**replacement texts: none**

**Trail:** Read the reviewed spec; `input/words-D-143CWD.txt`; `measure/tools/seeded.py` at `run_model`, `Exam`, `resume_why`, `spec_for`, `call_arm`, `ask_judge`, `run`, `same_model`, `due`, `cleanup`, and `sessions`; `measure/tools/arm.py` at `run_cmd`, `model_status`, `from_json`, `outcome`, and `launch`; `measure/seeded/arms.yaml`; `measure/seeded/forge/sets.yaml`; `measure/seeded/EXAMS.md`; `forge/TESTING.md`; and `input/canary-20261226-runs.jsonl`. Grep positive control: `family_names|endpoints` with `-i` under `measure/` returned matching tool, data, and guide files. No command, test, harness call, or probe was run; live claims and the base SHA remain unverified.
