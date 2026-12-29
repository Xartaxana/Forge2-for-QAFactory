# Brief: the factory's run on the second measured project, ao3-wrapper (L-745CWD, L-646CWD)

Owner, 29.12.2026 (W-975CWD): the run is prepared in parallel now; it is made before release 2.0.0 and after all changes of the factory. W-793CWD: one story in each test project, told that its code is already merged, story flow against free request by time, spend and quality.

## What is to be ready
Everything but the paid runs: when the last change of the factory is in main, the operator builds the package and starts, with nothing left to write or to repair.

## Ruled by the Lead
1. Three runs, one after another on the one emulator: free agent, free request, story, all on `claude-sonnet-5-6`, the two factory arms on one package. A second story only when the first is void: repeatability was measured on MyBooks.
2. No seeded bugs. The truth table is `measure/ao3-wrapper/truth.yaml` as frozen; what it does not hold is confirmed or refused by the judge on the product, as on MyBooks.
3. The project's knowledge store is made by an onboarding run of the factory, by the pattern of `measure/free-path/onboard/`, before the three runs; its operator answers from the project's own documents and marks each answer as his own.
4. The story's command is `qa-story`, the request's is the free request's; price stop 20 USD a run (W-889CWD); a stop of the factory waits for the operator (`factory_mode: live`), answers by the rules of `measure/ao3-wrapper/answers/README.md` and the sixth pass of `measure/mybooks/seeded/runbook.md`.
5. The old cards of MyBooks are not moved or generalised; the launcher `measure/tools/arm.py` is changed only where a run on this project cannot be made without it, and that is named.

## Measured 29.12.2026
- `python -B measure/tools/arm.py prepare --project measure/ao3-wrapper/project.yaml --arm free --run x --dry-run`: exit 0.
- `C:/QAFactory/ao3-wrapper`: HEAD e0bf9a2785795c5395cfcd39fe6b094085de6b5c, as the card pins; tree clean.
- `measure/ao3-wrapper/stand/stand.ps1 -Action status`: `NO DEVICE`, exit 2; the emulator `ao3-stand`, the apk, the JDK and the SDK are on disk. The emulator was not started: a timed run was going on MyBooks.
- `measure/ao3-wrapper/runbook.md`, steps 1 to 8, never walked on this computer; it covers the arm `free` alone.
- `truth.yaml` holds ten cards: 2 `bug` (1, 7), 4 `not_bug`, 4 `unknown`.
- No card of a story or of a request exists for this project, and no knowledge store.

## Open to the designer
What of the MyBooks pass is tied to a web product (browser server in `mcp_config`, `example_env`, two-build test runs, seeds and leak search, blind outcomes, stand scripts, the scratch scripts of the operator) and what stands in its place on an Android application with one device: how the tests an arm wrote are run by the judge's side, how a green test is shown to fail, how the factory's rule of parallel checks meets one emulator, how the free agent and the factory get the same tools.
