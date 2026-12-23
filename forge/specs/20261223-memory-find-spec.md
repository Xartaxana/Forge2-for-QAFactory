# Card L-97: `forge/tools/memory.py`, the contents of past conversations and one word search

Lead, 23.12.2026. Owner's words: W-713VHO (no vectors), W-715VHO (build it; search in Russian and in English), W-265 and W-272
(the archive), W-290 (a tool of the Lead and the Architect on this machine; no dispatch depends on it).

## 1. What is built and why

An agent finds its way top down: the registries first (`forge/owner-words.yaml`, `forge/worklist.yaml`), then the contents of the
conversations, then the text of one conversation. Two measures (measure/runs/20261222-memory-recall, 20261223-memory-recall-hard)
showed that a plain search of the text finds as much as the index with vectors, so this tool is plain: standard library only, no
database, no model, no network.

Measured facts it rests on (23.12.2026, this machine):
- 749 of 787 records of owner-words.yaml name a session id (8 hex) in `carrier`; `supersedes` of a record holds the id it replaces.
- Live main transcripts: `~/.claude/projects/<folder>/<session>.jsonl`, about 1.2 GB, read whole in 6 s when lines that start with
  `{"type":"api-request` are skipped unparsed. Seven archived main transcripts no longer exist live.
- `entrypoint` does not tell a conversation from a test arm (arms inherit `claude-desktop`): it is not used as the only filter.
- A title is a line `{"type":"custom-title","customTitle":"..."}`; the last one wins; most transcripts have none.
- Codex: `~/.codex/sessions/**/rollout-*.jsonl`; the first line's `payload` has `cwd`, `source` (a dict with `subagent` for a
  subagent), `id`; messages are lines whose `payload` has `role` user or assistant and `content` parts of type
  `input_text`, `output_text`, `text`.
- The archive: `C:/QAFactory/memory-archive`; `manifest.jsonl` rows carry `store` and `rel`; the bytes are at
  `<archive>/<store>/<rel>.xz` (lzma). A path there may pass 260 characters (`\\?\` prefix on Windows).
- The converter used in the measure: `measure/runs/20261223-memory-recall-hard/chats_text.py`.

variety: the tool belongs to the forge, never to the factory package; hosts read: Claude Code and Codex transcripts.

## 2. Requirements

R1 **Where.** The memory folder is `--memory D`, else env `FORGE_MEMORY`, else `memory-archive` beside the MAIN checkout of the root's
repository (from a linked worktree too). Absent folder: exit 2, one line naming the three ways. The text goes to
`<memory>/text/<session>.txt`, the contents to `<memory>/text/contents.md`, the state to `<memory>/text/state.json`. The folder must not
lie inside a git work tree: exit 2 (the texts are private, W-265). Nothing in `<memory>` outside `text/` is ever written or deleted.

R2 **Which conversations.** Main transcripts only (no `subagents/`, no Codex subagent), whose first `cwd` is the parent folder P of the main
checkout, or lies in a git repository that stands directly in P (a `.git` entry). `entrypoint: sdk-cli` is left out. So test arms under
`P/mybooks/...`, copies and temp folders stay out. Sources: the live stores; and, for a main transcript the live store no longer
has, the archive.

R3 **Refresh.** Runs by itself at the start of every command, and as `memory.py refresh`. A source with unchanged size and mtime
is not read again. A text whose source has gone is kept. A line that is not JSON is skipped. A file that cannot be read is named on
stderr and the rest goes on. Writes are atomic (temp file, `os.replace`), so a parallel run never reads half a file. An excluded
source is remembered in the state too, so it is not re-read each time.

R4 **Text form.** One block per message: `### <n> <YYYY-MM-DDTHH:MM> <user|assistant>` and the text, where n is the line of the source; no
tool calls, no tool output. Texts that the host put in a user message (a block that is wholly `<system-reminder>...</system-reminder>`, a
`<task-notification>`, a compaction summary marked `isCompactSummary`, `isMeta` rows) are left out: they are not her words and repeat old text.

R5 **Contents.** `memory.py contents [--since YYYY-MM-DD]`: one line per conversation, newest first:
`<first date>..<last date> | <session 8> | <host> | <title> | <messages> | <record ids named>`. Title: the last custom title, else the first
line of the first user message, cut at 80 characters. Ids: W-, D-, L- ids named in it, most frequent first, at most 12, then `+<n>`.
The same table is written to `contents.md`.

R6 **Search.** `memory.py find --ru "<term>; <term>" --en "<term>; <term>" [--since D] [--limit N]`. Both languages are required: without one, exit 2
and one line saying which is missing (W-715VHO: the forge's records are English, her words are Russian). `--ru none` or `--en none`
is the explicit pass, for a name written one way. A term is one or more words; synonyms are separate terms, split by `;`. A term matches a unit (a message, or a
registry record) when all its words are in it, in any order. Matching: case-folded, `ё` = `е`, a word matches from the start of a word
in the text; a word of 6 letters or more is cut by its last 2 letters (a crude stem, so «манифеста» finds «манифест»); a word in
double quotes, or one that holds a digit, matches whole and uncut.

R7 **Answer of `find`**, in this order, plain text, UTF-8 on any console:
1. `== records`: matching records of owner-words.yaml and worklist.yaml: id, date, kind or state, the first 160 characters of the text around the
   first match, `replaced by <id>` when a later record's `supersedes` names it (live ones first), and the text file of its session when there is one, else
   `conversation not on this machine`.
2. `== conversations`: ranked by the number of different terms matched, then by matching messages: first and last date, session, title, `<messages> messages, terms: <the terms matched>`, then
   up to 2 best messages as `<path>:<line> <date> <role>: <120 characters around the match>` (line = the line in the text file, so that Read opens it).
3. `== nothing found for`: every term with no match at all, so a miss is seen.
Limit: 12 records and 10 conversations by default (`--limit N` sets both); what is left out is counted on a `cut:` line. No match at all: exit 0 and the line
`nothing found: try other words; a miss is not a proof that it was never discussed`.

R8 **On the path.** (a) `forge/hooks/session_start.py::WHERE`: the `owner words:` line becomes one line naming both `words.py` and
`memory.py find --ru --en`, when: before leaning on 'the owner decided', a new idea or a spec; the block's own limits (10 lines, 1000 B) hold.
(b) `.claude/skills/idea-goal/SKILL.md`: in step 2 of the workflow the rule: before the scouts, search the topic by words and synonyms in Russian and in
English with `memory.py find`, and write in the document the queries and what was found, a miss included; the template's facts section gets the line
`Память: <запрос ru> / <запрос en> -- <что найдено | ничего>`; the self-check gets its box.
(c) `forge/tools/dispatch.py new --role designer` prints one fact line after the header with the same command; no refusal.
(d) `forge/mechanisms.json`: the row of `forge/tools/memory.py`; its detector is a new line in `forge/calibration.md`: of the window's plans and specs, how many carry
the `Память:` line, and were there cases where the owner said "we already discussed it".

## 3. Edges

- E1 A transcript being written now (this session): the last line may be cut; it is skipped and read on the next run.
- E2 An empty conversation (no message left after R4): not in the contents, no text file.
- E3 A term of only spaces or `;`: dropped; no term left in a language: as if the language were missing.
- E4 A term with regex characters (`C++`, `a.b`, `(x)`) is literal.
- E5 `--since` malformed: exit 2, the form named.
- E6 A registry that does not parse: `== records` prints `not judged: <why>`, the conversations are still searched, exit 0.
- E7 The state file broken: a full rebuild, one line on stderr.
- E8 Codex and Claude sessions whose first 8 characters are equal: files are named by the full id; the short id is printed long enough to differ.

## 4. Acceptance (the Lead's run on real data, not a test)

- A1 First refresh under 60 s; `find` after it under 5 s.
- A2 Of the session ids in owner-words.yaml carriers not marked cloud, the share that opens a text file; every one that does not is listed.
- A3 `find` on the six hard questions' topics (questions.json) names the conversation the key names.
- A4 No file of the repository holds conversation text; the test uses its own folders only.

## 5. Tests

`forge/tests/test_memory.py`, one story over a made-up home (Claude live, Codex, one archived-only transcript, one arm to leave out) and a tiny
registry pair; rows by R2-R7 and E1-E8, strongest first; no more test lines than code lines; under 10 s; no real home is read (the home is an argument or env).

## 6. Not done, and why

- The archiver itself stays outside git: L-76 (open) moves it. Documents and specs are not searched: they are in git and Grep reaches them.
- `recall.py`, the index and the vectors stay as they are, unused (W-713VHO: not deleted).

## 7. Revision 2 (23.12.2026, after the Lead's trial on real data)

The trial query «ручной проход скрипт; повтор прохода; запись экрана» / "manual pass script; replay" did not show 5744189a, the conversation that holds the answer, in the first ten: a term matched any long
message that held its words anywhere, conversations were ranked by the count of terms, and the excerpts stood around a chance word.

- R4 (added): her answers on a question card are her words. A user row with `toolUseResult` holding `questions` (list) and `answers` (dict) gives one `user` message: per answer
  `<question> -> <answer>`. Fourteen such rows stand in the forge transcripts. Confirmed as built: `queued_command` messages are read, a queued and a typed message of equal words are both kept (review F5); the host blocks left out. A text's first line is `form <n>`.
- R5 (added): a Codex title is never the host's first block (`# AGENTS.md instructions ...`): the first line of her own first message.
- R6 (changed): a term of several words matches when all its words stand within one line and within 200 characters of each other, in any order. The unit of a match stays the message (the record).
- R7 (changed): conversations are ranked by the sum over the matched terms of `idf * (1 + ln(matching messages))`, `idf = ln(1 + conversations / conversations holding the term)`; no other weights. Records: live first, then by the
  sum of the idf of their matched terms over the records, then newest. Best messages: by the same idf sum, then `user` before `assistant`, then newest. An excerpt stands around the tightest window of the rarest matched term and begins at a word's start.
- E7 (changed): after a broken state file a text whose source has gone stays in the contents and in the search, taken from the text file itself, and is not overwritten by an older archive copy that is shorter.
- A3 (changed): the trial query above also shows 5744189a among the ten; and the six topics are run with terms taken from the question texts alone.

Correction after the second build: the trial's expectation (A3 changed, first half) is withdrawn. 5744189a holds two messages, and none holds the words of any trial term; the terms were the Lead's guess, and
with terms from the question's own text it is first. A miss by foreign words is what the synonyms of the rule and the `== nothing found for` line are for. Added to R4: the host's `# AGENTS.md instructions` block of a Codex
conversation is left out of the text too, not only of the title.

E7, the rule as built (review r3, M3): a longer text of the current form is always kept, whatever became of its source, because a transcript only grows (0 of 183 archived transcripts with several recorded sizes ever shrank). Known cost: a
transcript that was cut back shows its new messages only when it outgrows the old text, and words removed from a transcript on purpose stay in its text file; deleting that text file has it made anew.
