# Brief: the person enters the factory by a command (W-627LOQ, L-490LOQ)

Lead's brief to the designer, 17.12.2026. Measured carrier: `measure/runs/20261217-n7-entry/notes.md`.

## Why

Six N7 runs on the NX head (U3, sonnet, launch confirmed). In four of them the entry was left for the model to choose: the shipped entry line plus START.md, a clarified entry line, START.md without its launch ban, and a project skill the model could pick. The agent read START.md every time and worked alone, so `factory free start` ran 0 of 4 times. A hook that opened every message did start the stages, but the chat agent tested on its own in parallel, on the same stand and in the same folder. In n7-6e the person called a skill with `/qa-factory <request>`. The chat agent wrote the request, ran `free start` and then only `free wait`, four times. The code-started stages found U-D1 and U-D3.

The owner's word W-627LOQ, verbatim: «Первый вариант. Когда человек обращается к фабрике он идёт через команду, дальше фабрика решает флоу стори это или свободный запрос. Дальше, по ходу этапов человек уже не пишет команд а просто общается, но фабрика уже включена». Her follow-up: «Я думала если человек включает скилл командой, то агент уже просто запускает фабрику».

## What to design

1. **The command the factory ships.** A command the person calls by name, with the request as its argument. Specify:
   - its text as data, English, host-neutral words;
   - the host's form of it as a host-profile row (provision 8: code never knows the harness). For claude-code this is a project skill at `.claude/skills/<name>/SKILL.md` with `name` and `description` front matter; that form is measured in n7-6e and its text is in the notes' run row. For codex the row stays absent or unknown until measured;
   - how `host_adapter register --print` prints it beside the entry line, since automatic registration stays disabled and the operator, or `measure/tools/arm.py`, places it;
   - what START.md and the entry line say once the command exists. They must stop telling the agent to choose to run `free start`; they name the command for the person.
2. **The factory decides story or free.** One factory verb is the command's single call. It takes the request and decides which flow runs. Today a story starts only from an assignment (`FACTORY_STORY`, `record start --story --route`, see `local/caller.go::FreeTicket` and `SessionTicket`), and a free request starts by `free start`. Name the signal code can read and the direction of the permissible error: a story read as free loses the story's gates, a free request read as a story asks for sources it has none of. A fork you cannot settle comes back as a question with a recommendation.
3. **"The factory stays on".** After the command the person just talks. The chat agent is the go-between: it waits on the stages, shows a stage's question, passes her reply with `free said`, and answers from the record at the end. While the stages run it does not test, edit the project or reset the stand itself. Specify where this text lives, how a later message reaches the open request (the skill's instructions, or code that can see an open request), and what happens when she writes something that is not an answer.
4. **Edges.** Every limit and every empty or absent input, each with its invariant:
   - the command called with no request;
   - a second command while a request is open;
   - a host with no command form;
   - the agent-led road, where launch is not confirmed and the fallback stays as built: the command must lead to it;
   - Windows (`factory.exe`);
   - the request text with quotes, newlines or over 1 MiB.

## Givens

- `forge/FACTORY.md`, `factory/RULES.md` whole, `forge/BOOT.md`;
- `factory/START.md`, `factory/data/craft-pages.yaml` (`entry_line`), `factory/data/hosts/claude-code.yaml`, `factory/data/hosts/codex.yaml`;
- `factory/tools/host_adapter/adapter.go::register`, `factory/tools/free/free.go::start`, `factory/tools/local/caller.go`, `factory/data/routes.yaml`;
- `measure/tools/arm.py::install_factory`, which places the entry line and must place the command too;
- `measure/runs/20261217-n7-entry/notes.md`, and in `/home/user/mybooks-runs/n7-6e/` the skill file that ran and the chat agent's transcript under `harness/`.

## Out of scope

- The stage chain (`free run`, gates, checkers): unchanged.
- No tuning toward the U3 defects.
- No auto-registration.
- The story flow's own stages.
