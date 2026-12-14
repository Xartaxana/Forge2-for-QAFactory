# N8 early probe: Codex transcript evidence (L-440AMX)

**Result, 2026-12-14:** `unmeasured: no approved sanitized Codex export available for this probe`. This is an input inventory, not a harness run; N8 is open.

**Decision before phase 1в:** Does one supported host version expose grounded session identity, timestamped usage, and distinct request boundaries that let us attribute two free requests to the same ticket without guessing? If yes, capture only the proven profile fields and keep a sanitized fixture. If any link is absent or ambiguous, keep that figure unmeasured; the remaining dashboard work can proceed. Set a 30-minute cap for the first authorized read and stop once the decision is made or the cap is reached.

**What was checked:** the public checkout at `7451c6b`, on Linux in Dot. `git ls-files` surfaced a Codex-named Forge journal, host profile metadata, and a seeded transcript. The journal's top-level keys are Forge workflow fields, not host usage events; the seeded transcript is a fixture. A tracked search for `token_count|event_msg|total_token_usage` under `measure/runs` and seeded JSONL matched no input for this probe. As a control, the [existing measurement](../20261213-transcript-usage-read/notes.md) does carry Claude Code usage evidence and explicitly leaves Codex unmeasured. These checks do not establish that an export is unavailable anywhere else.

**Revisit:** use one approved export containing only relevant record types, pseudonymous stable identities, timings or offsets, and usage. Keep the raw export out of the repo. Compare with a separately emitted host figure where available; another reader of the same export is not independent. Verify resume, compaction, children and the full MyBooks dashboard at N8 acceptance, not by extrapolating from this inventory.

**Pilot:** [L-30 and L-437PKP controls](../20261214-evidence-sdlc-controls/notes.md) exercised the same decision-first method on two existing Forge cards. They are isolated probes, not card acceptance.
