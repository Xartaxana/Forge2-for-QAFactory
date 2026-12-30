# Sources of the files in measure/ao3-wrapper/

Source folder: `C:/QAFactory/forge-repo/experiments/ao3-wrapper/factory-vs-free-agent/`. It has no commit in the old forge
repository (`git log --oneline -- experiments/ao3-wrapper` printed no line on 24.12.2026; the same command over
`experiments/mybooks` prints commits), so the source commit column says so and the sha256 is the only pin.

Byte copies (`cp`), none edited. Paths in the source column are relative to the old forge repo.

| file | source path in forge-repo | source commit | sha256 |
|---|---|---|---|
| story/LOCAL-1.md | experiments/ao3-wrapper/factory-vs-free-agent/story/LOCAL-1.md | none (not committed) | 76a3cb18ac44a2fc377da2a396e4eb3faf9e804228dfd18ece33efe90a34cfb4 |
| stand/stand.ps1 | experiments/ao3-wrapper/factory-vs-free-agent/stand/stand.ps1 | none (not committed) | 94fd8e2686127a031e0bf2dab85fbd4e288f3b9d7d12560bf44234fb793d18bb |
| answers/README.md (edited 29.12.2026, L-745CWD; the sha256 is of the source) | experiments/ao3-wrapper/factory-vs-free-agent/answers/README.md | none (not committed) | 79e8ad63685068e31dcfdaefa36535354840f99191f058b6502935ce7d8df3cd |
| answers/no-decision-yet.md | experiments/ao3-wrapper/factory-vs-free-agent/answers/no-decision-yet.md | none (not committed) | 0ddf67ab701e54dbf121a2b8b70d15bb219eb22c4794d4ec77f199a85c9bbfd6 |

Not byte copies: `free-prompt.md` is rebuilt from the filled prompt `runs/free-prompt-final.md` (F15 (a); it carries no
money figure): the story text, the device, the apk path, the reset and status commands became placeholders (the sentence that followed
the story stays as text), a heading, a preamble and the two `=====` lines were added. `truth.yaml`, `project.yaml` and `disputed.md` are new. On 29.12.2026
(W-793CWD) `free-prompt.md` got one paragraph more: the code is already merged, in the words of `../mybooks/seeded/prompt-free.md`.

Read as sources, not carried (the line numbers in `truth.yaml` are of these bytes):

- `experiments/ao3-wrapper/factory-vs-free-agent/runs/free-prompt-final.md` (commit: none (not committed)): sha256 23fe3e60f73b204546dcbf5471a8dee33e6f0f503178db25c4c794f1e00d62de
- `experiments/ao3-wrapper/factory-vs-free-agent/factory-vs-free-agent.md` (commit: none (not committed)): sha256 070915a0bf8d5be0b564036467bf5cfeac05838b105e3493ee9b650115f8c4b2
- `experiments/ao3-wrapper/factory-vs-free-agent/notebook.md` (commit: none (not committed)): sha256 70d4528560fdf24a5ad9ad8682035803965ae6003cda2df2aaab5eb1e9e361bd
- `C:/QAFactory/ao3-wrapper/DESIGN.md` (commit: e0bf9a2785795c5395cfcd39fe6b094085de6b5c): sha256 482d1561ac75150dd15c5e34391d74b4c8cef6db86e6aa0b8aa5de8037f1556d
- `experiments/ao3-wrapper/factory-vs-free-agent/RUN-INSTRUCTIONS.md` (commit: none (not committed); source of project.yaml): sha256 842193779e5fc28272720af6cfcd7f975ae08e0c941a581bf1112e442818c20b
- `C:/QAFactory/ao3-wrapper/CLAUDE.md` (commit: e0bf9a2785795c5395cfcd39fe6b094085de6b5c): sha256 ff931561ceca9cd797695ee7e2f2da64c6380c382aaef57c0b66317b1757d3e2
- `C:/QAFactory/ao3-wrapper/PROJECT.md` (commit: e0bf9a2785795c5395cfcd39fe6b094085de6b5c): sha256 9a44cb76d3c0897f19ee78cf5afe859d9e5fb892fd1c2831dea77fca266aacc5
- `C:/QAFactory/forge-repo/docs/tasks/specs/20261124-mocks-plan.md` (commit: 7a21eee7c, 24.11.2026): sha256 86342b5b50c033bdbebe1b8837aa23b6cd5d9fc0198692852bcc6ef1f301ec83

`notebook.md` and `factory-vs-free-agent.md` were never committed: their dates rest only on the file time (both last
written 25.11.2026 01:16) and the stamps written inside (up to 01:15). This is weaker than a commit date.

Dates of the card sources: the two tables carry 24.11.2026 and 25.11.2026 (file times 25.11.2026); DESIGN.md, CLAUDE.md and
PROJECT.md are of the product commit of 27.10.2026. The first commit of any `factory/craft/*.md` file is ae926605, 10.12.2026 18:09:04 +0000.

Not found: `answers/no-tracker.md` (answers/README.md names it as a file laid down at the first such question; the source
folder has none; written 29.12.2026). Not carried by design (card C0-3 Left behind): `answers/gate-a-*`, `s1-*`, `s5-*`, `notebook.md`,
`factory-vs-free-agent.md`, `RUN-INSTRUCTIONS.md`, `runs/`.
