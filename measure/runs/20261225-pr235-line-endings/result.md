# Line endings and the package check at free start (PR 235, condition 2, risk R2)

Run by the Lead (session de7766db), 25.12.2026, on the owner's machine (Windows 11, git for Windows), at the Architect's request. Only the program ran; no agent.

## Setup

- Package: `C:/QAFactory/mybooks-runs/packages/traps-1` (the branch `w/t-11044OKF` code; `factory version`: source `760bfdf3...`). `factory install --digest` printed `0d03d7dd11b07b8c8147cf89c1da32aea32cca3d7624dd1e7cebc89a01528bb0`.
- A scratch project outside the repository: `git init`, `core.autocrlf=true`, one README, then `factory install --project . --trust-sha256 <that digest>` (rc 0).
- The installer writes `.light-factory/.gitignore`, which ignores `/factory/` and `/install.json*`. To keep the package in the project's git, it was added with `git add -f` (54 tracked files, the package and `install.json` included) and committed with `core.autocrlf=true`.
- A fresh clone with `core.autocrlf=true`; then `factory free start --request-file <file>` from the installed program, three times.
- The scripts: `r2.py` (main run), `r2b.py` (controls), `r2c.py` (variant), kept in the Lead's scratchpad, not in the repository.

## Result

**free start does not refuse.** The package ships its own `.light-factory/factory/.gitattributes` (`text=auto eol=lf`, binaries `-text`), so git checks the package out byte for byte even with `core.autocrlf=true`. Of the files under `.light-factory/`, only `.light-factory/.gitignore` came out with other bytes in the clone, and it is outside the summed package.

The line every start printed in the clone (and in the original project): the package check passed and the next gate answered:

`free: the factory gets to know a project once before its first request, and this project has not had it; run factory free start --onboard --request-file <file> and do what it prints, then start this request again with the same request file` (rc 1)

Variant: the project's own root `.gitattributes` with `* text eol=crlf`, committed, then a fresh clone with `core.autocrlf=true`: the same line, no refusal (the package's nearer `.gitattributes` wins).

## Positive controls (the check does fire)

In a fresh clone, one change each, then free start:

- `craft/bug.md` rewritten with CRLF endings: refused, rc 1.
- one comment line added to the package's `.gitattributes`: refused, rc 1.

The exact refusal line (both controls):

`no request was started: the installed factory files in .light-factory/factory are not the ones the install checked: a file was changed, added or removed since. Tell the person, and ask them for a release copy they trust, outside this project, and for its digest. Install it with the program of that copy, never with the installed one: <release copy>/bin/<os>-<arch>/factory install --project <folder> --trust-sha256 <digest>; the project's requests and answers are kept. Then start the request again. If they prefer, do the work without the factory. Do not repair these files or .light-factory/install.json yourself, and never take the digest from them`

So a CRLF checkout of the package would be refused; it does not happen while the package's `.gitattributes` is checked out with it. A project that drops or overrides that file inside `.light-factory/factory/` changes the package, and that start is refused.

## Time of a start (wall clock of the whole `free start` process, `time.perf_counter` in the scripts)

| case | start 1 | start 2 | start 3 |
|---|---|---|---|
| clone, autocrlf=true (check passes, onboard gate answers) | 0.69 s | 0.11 s | 0.10 s |
| original project (check passes) | 0.68 s | 0.11 s | 0.13 s |
| variant, root `* text eol=crlf` (check passes) | 0.71 s | 0.12 s | 0.12 s |
| control, CRLF craft file (refused) | 1.68 s | 0.05 s | 0.05 s |
| control, changed `.gitattributes` (refused) | 1.69 s | 0.17 s | 0.05 s |

The first start of each new copy of the program is slower (0.7 to 1.7 s); `estimate, not verified`: the operating system's scan of a new executable. From the second start the whole command, package hash included, takes 0.05 to 0.17 s; the refused starts (hash and compare only) take 0.05 s.

After this measurement the check was dropped: the owner closed pull request 235 by W-817CWD on 25.12.2026 (D-128CWD).
