# Spec: one token spend page for all computers (t-11567ZSB, r1: the fixes of both reviews applied by the Lead)

designer: forge/specs/20261229-spend-all-devices-draft.md
other-vendor: one Codex session on this draft at the commit our plan critic reads; verdict forge/specs/reviews/20261229-spend-all-devices-other-vendor-review.md
Intent: forge/specs/20261229-spend-all-devices-plan.md (L-738ZSB, L-739ZSB). Measurements: forge/specs/recon/20261229-spend-all-devices-facts.md ("facts").

## 1. What is built

Each computer keeps its token counts as one small file per conversation. With a setting, it sends them to a branch of a private git
repository and fetches those of the other computers; the page adds them up and gets a block "Devices". The close of a session sends; a
button on the board sends, fetches and opens the page. With no setting nothing leaves the computer and the page shows it alone.

Success, from the plan: (S1) by day and model the page of two computers is the exact sum of the two pages, one conversation on both
counted once; (S2) after a close on one, one press on the other shows its spend; (S3) no word and no title of a conversation in a sent file.

variety: none -- the tool reads transcripts and git; no product, language or project kind reaches it.
judgment: none. Every check below is code; the person decides where the numbers go (the setting).

| Check added | Owner it serves | Class |
|---|---|---|
| the form of a counts file (`spend_counts.sound`) | data | shape |
| the repository answers without a login: refuse | intent (the person) | safety |
| the address is https and holds no login | intent | safety |
| the counts folder is outside every git work tree | intent | safety |
| the last send is over a day old: a start line | data, a report only | presence |

Nodes: N1 counts and merging, N2 the page (both land together: phase 1), N3 the repository, N4 the button, N5 close and start, N6 cloud (a measuring step only).

## 2. The files on a computer

All of them stand in one folder per computer, shared by its projects: `~/.forge/spend/` (`os.path.expanduser`; "home" below).

| File | Writer | Leaves the computer | What it holds |
|---|---|---|---|
| `setting.json` | the person, or a session on the person's word | no | `{"repository": "https://...", "device": "laptop"}` |
| `own/<YYYY-MM>/<session>.json` | `spend.py` (N1) | as a copy | the counts of one conversation; the month of its first day |
| `state.json` | `spend.py` (N1) | never | per conversation: its transcripts by path, size and mtime; reply ids; title; damaged lines; the rates tag; the token sum of its counts file |
| `shared/<device>/<YYYY-MM>/<session>.json`, `shared/<device>/device.json` | `spend_share.py` (N3), by git | it is the clone | the counts of every device; `{"at": "<UTC time of the send>", "computer": "<16 hex>"}` |
| `last-run.json` | `spend_share.py` (N3) | no | `{"sent": <UTC or null>, "why": ""}` |
| `computer` | `spend_share.py` (N3), once | in `device.json` | 16 random hex digits: whose folder a device's name is |
| `run.lock`, `share.lock` | `journal.take_lock` | no | nothing |

Why a file per conversation and not per device and month: one conversation on two computers is two files of one name, so "once" is a comparison
of two files; an unsound file costs one conversation; the file is also the cache of the pass; and growth. `estimate`: 3 KB a file, 1 KB packed. A send
stores about 3 changed files and the month's folder list anew, 9 KB; a month file would be stored whole, 150 KB. At 10 sends a day a device adds 35 MB a
year against 550 MB. After N1 the Lead measures: `python -c "import glob,os;f=glob.glob(os.path.expanduser('~/.forge/spend/own/*/*.json'));print(len(f),sum(map(os.path.getsize,f)))"`.
The limit is 1 GB of repository, over ten years for two devices; then the person names a new repository, and every computer sends all its own files again.

### The form of a counts file

```json
{"form": 1, "host": "claude", "session": "1f0c2a7e-0000-4000-8000-000000000001",
 "rows": [["2026-12-28", "model-a", "main", "c--work-bakery", "model-a", 1200, 5400, 880000, 41000, 0, 37]],
 "cats": [["2026-12-28", 0, "read", 310000]], "outs": [["2026-12-28", 0, "text", 2100]],
 "buckets": [["2026-12-28", 0, 2, 927600, 37]], "misses": [["2026-12-28", 0, 60000, 1]],
 "launches": [["2026-12-28", "builder", 2]], "peak": 143000, "compactions": 1}
```

`rows`: day, model, agent, folder under `projects` (null for Codex), rate bucket (null when the price module failed on it), then the counts in the
order of `usage_line.KINDS` (in, out, cache_read, cache_write_5m, cache_write_1h), then replies. The other tables have the fields of
`Totals` today, with whole numbers. `host`: `claude` or `codex`. Titles, prices, paths of files and reply ids are not in it.

The names of agents and models come from a transcript. An agent that does not match `[\w:.-]{1,64}` is written `subagent`; a model that does not match `[\w:.@/\[\]-]{1,100}` is written `unknown`, before its bucket is asked. A name of that form is sent as it is. A session name outside `[\w-]{1,80}`
becomes `x-` and 16 hex digits of its sha256. A file is **sound** when: it parses; `form` is 1; `session` is its file name; `host` is one of the two;
every table is a list of rows of the lengths above; counts are `usage_line.natural`; a day is `YYYY-MM-DD`, a real date, not after tomorrow on
the reading computer; a text is at most 260 characters.

### States of each store

| Store | Absent or empty | Cut or unsound | Busy, or gone between two calls |
|---|---|---|---|
| `setting.json` | no sharing | `spend.py`: a line, the page as with no setting but shared files still read; `spend_share.py`: exit 3 | read once per run |
| `state.json` | every transcript is read again | the same, one line | written by `memory.write_atomic` once before the first counts file (refused: the run saves nothing) and last, after them |
| `own/` | made | an unsound file: its conversation is read again; with no transcript left it is counted as unread | a file that cannot be written: `write_atomic` says so, and its state entry is not saved, so the next run reads it again |
| `shared/` | no other device | an unsound file is not counted, the page says how many | a file gone or replaced while read: tried once more, then unread |
| `last-run.json` | "never sent" | the same | one writer, under `share.lock` |
| `computer` | made; the old device name is then refused | the same | one writer, under `share.lock` |

## 3. N1: counts per conversation, and the sum of several devices

owns: forge/tools/spend_counts.py (new), forge/tools/spend.py, forge/tests/test_spend.py, forge/tests/test_spend_counts.py (new), forge/mechanisms.json (one row), forge/TESTING.md (lines "Layer-3 functions": spend_counts.sound, spend_counts.choose)
waits: release 1.0.0. estimate: 240 code lines (spend_counts.py 150, spend.py 90 changed), tests 170.

### Build

1. `spend_counts.py` holds the store (home, setting, state, `sound`, the reading of devices, `choose`) and nothing of transcripts. It never imports `spend`.
2. The folder check: make home, then `memory.memory_dir(home, main_root)`; on `memory.Refuse` or `OSError` there is **no store**: print
   `spend: counts not kept: <home> cannot be used (<why>)`, read every transcript, make the page as today, keep nothing.
3. In `spend.py` split `Reader.__init__`: `sid_of(path)` gives the conversation of a transcript. `collect` groups the files of `band.everything` by it, in the
   order of first appearance, the main file before the workers; a Codex file is a conversation of its own (its uuid, else its file name).
4. Each conversation is read into a `Totals` of its own. All of them share `ids`, `flat`, `roles` and `said`, so a reply is counted
   once over all, as today. `rows` is keyed by folder instead of group.
5. **Only changed conversations are read.** The signature is the sorted list of (path, size, mtime_ns), taken by `os.stat` before the reading. A
   conversation is kept unread when its signature is the state's, its counts file is sound, and its rates tag is current. Before the first reading
   `ids` is filled with the reply ids of every conversation that is not read now, gone ones included.
6. The rates tag is the sha256 of the bytes of the rates table and of the price module's file, never a path or a time, so two checkouts with one table have one tag. It makes a conversation stale only when this run has a price module and the tag differs, or when a row of its file has a null bucket and this run has a price module. A run without one never throws away buckets another project's module named. `band.rates_tag` stays as it is for the band.
7. A conversation whose transcripts are all gone keeps its file and state. **A reply stays with the conversation that counted it**: before the reading `ids` holds the reply ids of
   every conversation of the state, and each gets its own back when its turn comes. When a counted id is not found again (a transcript is gone or cannot be opened), the old counts stay
   and only the new replies are added. A transcript that cannot be opened is left out of the noted signature, so the next run tries it again; a failed write keeps the old state entry. A reply with no id goes by its file, time and size, a Codex reply by its session, time and turn,
   a worker's launch by its file; when the noted token sum differs from the counts file's, the conversation is read again (r3, after the re-review).
   (r2, ruled by the Lead after the code review of 29.12.2026: the first form compared sums and shrank or doubled counts after a loss.) Named limit: with the state file lost, replies of a
   deleted conversation that were copied into another one count twice.
8. A conversation with no counted reply gets a state entry and no counts file.
9. Merge: candidates are the sound files of `own/` and of every `shared/<device>/`. With no `setting.json` no `shared/` is read. A conversation (host and session) that stands in `own/` is not
   looked up in the shared copy of this device's own folder. Of several, `choose` takes the one with the greatest sum of all token counts;
   on a tie own first, then the later `at`, then the folder name. It is taken whole, never mixed.
10. The chosen files are poured into one `Totals`; `facts` (main, sub, replies, first, last) is computed from the rows (agent `main` is the main side),
    for `claude` only. The group is found at this moment from the folder by the project's `spend.groups`, for every device alike;
    `group_of(path, groups)` stays and calls the new function.
11. `total.local` holds every conversation of the state and of every sound device file; `cloud()` stays as it is and so takes from the journal only the
    conversations no file holds. Its rows have device null.
12. Prices: `priced` as today, by this project's table and the bucket of each row. No price is sent or read. A bucket the table does not
    know has no price; with no table there is no money.
13. The run holds `run.lock` while it counts: `journal.take_lock(path, 600)`. After 600 s: a line `spend: another run is counting: its last saved counts are shown`,
    and the page is made from what is saved. After `run.lock` is let go `shared/` is read under `share.lock`, waited for 60 s at most and then read without it: a
    neighbour's `reset` may be midway. No run holds both locks.
14. Titles come from the state. `last` of the page's data is today, as now.
15. Functions others call: `spend.count(root)` counts and saves this computer, returns nothing, raises `memory.Refuse` when there is no store;
    `spend.page_file(root)` gives the path of the page or raises `memory.Refuse`; `spend.main(argv)` as today.

Output of `spend.py`: lines 1 and 2 as today, for this computer, kept conversations included; line 3 `read now: <n> files; kept: <n> conversations`;
with another device, line 4 `devices: <name> <conversations counted>, ...`. Exit codes stay. The docstring says what it writes now.

### Data for the page (contract with N2)

- `rows[i][11]`: the number of the device in `devices`, or null (a cloud row of the journal).
- `top[i][8]`: the same number; `top[i][0]` is the title from this computer's state, or an empty text.
- `devices`: `[{"name", "own", "at", "unread"}]`, this computer first with `at` equal to `generated`; `at` in this computer's time, `YYYY-MM-DD HH:MM`, or null.
  A device with no counted conversation and no unread file is left out (a computer renamed in its setting), this one never.
- A device's name is its folder's, always in lower case: on Windows two names that differ by case are one folder. This computer's is the setting's `device`, else `platform.node()`, with every character outside `[\w-]` made `-`, at most 40, lower-cased, else `computer`. A name Windows reserves (`con`, `prn`, `aux`, `nul`, `com1` to `com9`, `lpt1` to `lpt9`) gets `-pc` at its end.

### Edges

1. One session id on two devices: item 9. Continued on both: the fuller one alone; the other's own part is not added (a named limit, in the docs).
2. No setting: page as today; `own/` and `state.json` are kept (fork F2).
3. A counts file of a newer or older form, cut, or unsound: not counted, `unread` +1 for its device; the rest of the device counts.
4. `shared/` holds plain files or a folder with a name outside `[\w-]{1,40}`, such as `.git`: passed over.
5. A device not heard from for weeks: its counts stay; its `at` tells the age.
6. Two time zones: a day is the day on the clock of the computer that counted; a conversation is taken whole, so no reply falls on two days.
7. A device whose clock is ahead by days: its files are unsound by the day rule and counted as unread, never lost in silence.
8. The price table differs or is absent on one device: items 6 and 12. A row counted without a table has the model as its bucket and is priced at the base rate.
9. Two runs at once: item 13.
10. A conversation grows while it is read: the signature is older than the file, so the next run reads it again.
11. A run killed midway: counts files newer than the state; the next run reads those conversations again.
12. A cloud session in the journal and in a file: item 11, the file wins.
13. A conversation copied into another on ONE computer (a fork): each reply once, by `ids`; which of the two bears it may differ from a full pass, the sum does not.
14. The same copy on ANOTHER computer under another session id, or a fork whose original only one of them has: counted twice, since reply ids are not sent (a named limit).
15. The home folder is inside a git work tree or cannot be written: item 2.
16. Two projects of one computer: one store; the estimates by kind use the settings of the project that read the conversation.

### Tests (test_spend_counts.py unless named)

- test: two homes, each with its own conversations and one shared, fuller on the second: the rows of the joint page by (day, model) equal the sum of the two pages less the poorer copy (S1)
- test: a transcript with one marker word in the title, prompt, reply, tool input and file name read, and with an agent's and a model's name of two words, one of them the marker: no file of `own/` holds the word (S3)
- test: a second run opens no unchanged transcript (`band.objects` watched), a changed one is read, and its data equals a run with an empty store
- test: a fork read again after its original: the sum of tokens stays
- test, table: unsound files (cut, form 0 and 2, another session inside, a negative count, a true for a count, a day after tomorrow, a short row): each unread 1, nothing counted
- test, table: `choose`: fuller, tie to own, tie to the later `at`; a journal session that a file holds is not taken from the journal
- test: all transcripts gone: the counts stay; one worker file gone: they do not shrink
- test: a run without a price module leaves another project's bucket; a changed table has it read again
- test: home inside git, and a held `run.lock` (wait 0): the page is made, one line on stderr
- test_spend.py: `test_groups_and_codex` gets the device; the agent of `test_markup_of_a_transcript...` is now `subagent`; the rest unchanged

docs: written in N2. mechanisms row for spend_counts.py: protects "a conversation on two computers is counted once, no word of it leaves"; origin L-739ZSB; cost, pays: disk space; detector its test; skip "nothing owes its run".
DoD: `python -m pytest forge/tests/test_spend.py forge/tests/test_spend_counts.py -q` green.
Lead's acceptance: the old tool and the new one with an empty store, on this computer: the rows by (day, model) of all days before today are equal; the time of a second run is noted.

## 4. N2: the page and its description

owns: forge/tools/spend.html, forge/tools/spend-texts.json, forge/tests/test_spend_page.py (new), forge/docs/spend.md
waits: nothing (built beside N1 from its contract, lands with it). estimate: 55 lines of template and labels, tests 45, docs 45.

### Build

1. A card `id="devices"`, hidden, after the row with the projects. It shows when `D.devices` has two or more entries or one has `unread`. A bar per device by
   `bars()`: name; tokens by the period and the cache switch, as the projects; beside the name the money and the date text. Journal cloud rows (device null) are one more bar named
   `t.source.cloud`. A device with no tokens in the period is still listed, with 0, since its date matters.
2. The date text: own `t.devices.own`; `at` `t.devices.at`; null `t.devices.noat`. Under the list one line per device with `unread`.
3. `D.devices` absent or empty reads as one device; `rows[i][11]` absent reads as own, so the present node tests stand.
4. Most expensive sessions: with an empty title and a device that is not own, `t.top.from` with its name and the last day; own with no title `t.untitled` as today.
6. In `range()` the period "all" ends at the later of `D.last` and the last of `D.days`; every other period ends at `D.last`. A row dated tomorrow, from a computer to the east, shows in "all" at once and in the others the next day.
5. The foot is `t.foot.all` when there are two or more devices. Every name goes through `esc()`.

| Key | en | ru |
|---|---|---|
| `t.devices` | Devices | Устройства |
| `t.devices.own` | this computer, counted now | этот компьютер, подсчёт сейчас |
| `t.devices.at` | counted {when} | подсчёт от {when} |
| `t.devices.noat` | the time of its count is unknown | время подсчёта неизвестно |
| `t.devices.unread` | {name}: files not counted: {n}. They are damaged or written by another version of the forge. | {name}: не учтено файлов: {n}. Они повреждены или записаны другой версией форджа. |
| `t.top.from` | {device}, {day} | {device}, {day} |
| `t.foot.all` | Collected {when} from the counts of several computers: {n}. {note} | Собрано {when} из подсчётов нескольких компьютеров: {n}. {note} |
| `t.cloud.by` (changed) | no transcript here and no count from a computer | нет ни записи разговора здесь, ни подсчёта с компьютера |

Nobody else writes these words.

### Edges

1. One device: no block, the page looks as today. 2. A name with markup: shown as text. 3. A device with only unread files: listed, with its line. 4. A period with no spend: bars of 0 and no division by zero.
5. A language set of the project's own without the new keys: English, as today. 6. A device whose table has no price: tokens and no money, never 0.

### Tests

- test (node, on `DOM` of test_spend.py): two devices and a cloud row: names, tokens and dates of the three bars; one device: the card is hidden
- test: a foreign session shows device and day, an own one its title; a name `<b>` stays text
- test (exists, `test_the_template_and_both_label_sets_hold_the_same_keys`): judges the keys

docs, `spend.md`: the first run reads everything, later ones what changed; it writes the page, and in `.forge/spend` of the home folder two things: the counts (numbers, model, agent and folder names, session ids), which are all that can ever be sent, and a state file with titles and paths, which never leaves the computer; it asks the network for nothing; the bullet on conversations your host has deleted says "that were never read before";
the fuller copy counts, with the limits of N1 edges 1 and 14; a deleted conversation stays counted once it was read; a row counted with no price table is priced at the base rate; a row "Devices" in the table of blocks.
DoD: `python -m pytest forge/tests/test_spend.py forge/tests/test_spend_page.py -q` green, node present; then a look at the page in a browser at 1100 and 400 pixels.

## 5. N3: the private repository

owns: forge/tools/spend_share.py (new), forge/tests/test_spend_share.py (new), forge/tools/journal.py (`git_rc` alone), forge/tools/child.py, forge/TESTING.md (line "Layer-3 functions": spend_share.answer), forge/docs/spend-devices.md (new), forge/docs/README.md, forge/docs/spend.md (one link), forge/mechanisms.json (one row)
waits: N1 and N2 landed. estimate: 195 code lines, tests 180, docs 90.

### The command (contract with N4 and N5)

```text
python -B forge/tools/spend_share.py [--root D]                       count this computer, send, fetch; no page
python -B forge/tools/spend_share.py [--root D] [--memory D] --page   the same, then the page, whatever the sending gave
```

stdout: `sent: <n> files; other devices: <names or none>`, and with `--page` the lines of `spend.py`. A refusal is one line on stderr that begins `spend: `.
Exit: 0 done, or no setting; 2 the page was refused (`spend.py`'s own line); 3 not shared (with `--page` the page is written).
With no setting and no `--page` nothing is read: `not shared: no setting at <path>`, exit 0. `spend_share.at_session_start(root)` gives the start line or "".

### Build

1. `git_rc(root, args, timeout=30, ok=(0,), env=None)`: `env` is laid over the cleaned environment. At the time-out it ends the child and waits for its output at most 5 s more, by the code of `child.feed`, which both then share: on Windows `subprocess.run` would wait until every grandchild ends. `child.run_child` gets a last parameter `err=subprocess.DEVNULL` (N4 passes `subprocess.STDOUT`). Other callers change in nothing else.
2. Every git call here goes through `git_rc` with `GIT_TERMINAL_PROMPT=0`, `GIT_ASKPASS=""`, `GCM_INTERACTIVE=never`, `LC_ALL=C`. A network call gets `-c http.lowSpeedLimit=1000 -c http.lowSpeedTime=30 -c push.gpgSign=false` and a time-out of 120 s. A local call gets `GIT_CONFIG_GLOBAL=<os.devnull>` and `GIT_CONFIG_NOSYSTEM=1`: no ignore list, object format or signing of the person reaches the clone.
3. Calls in the clone always name it: `--git-dir=<shared>/.git --work-tree=<shared>`, so a missing `.git` can never make git climb to a repository above.
   With them `-c core.autocrlf=false -c core.hooksPath=<home>/no-hooks -c user.name=forge -c user.email=forge@localhost`.
4. The setting: an object whose `repository` matches `https://<host>/<path>` with no `@`, no `?`, no `#`, no blank; `device` absent or `[\w-]{1,40}`. Other keys are ignored.
5. **Is it public**, as the first step of every round, under `share.lock`. (a) `git init` where `.git` is absent, then `config remote.<url>.url <url>`: the remote is named by the address itself, since `push <url>` obeys the settings of a remote of that name (r3, code review of 29.12.2026); `remote get-url --all <url>` and the same with `--push`, with the person's config, tell every address git would really go to. Each must be the setting's address, or an ssh address (`ssh://`, or `host:path` with no `://`) that ends in `/` or `:` and the setting's `<path>`; else refuse. (b) `git -c credential.helper= ls-remote <url> HEAD`, run in the home folder and never in a project, with `GIT_CONFIG_GLOBAL=<os.devnull>` and `HOME=<home>` added, so neither a stored header nor a `.netrc` login answers. Exit 0 (an empty answer too): public, refuse. An error that holds `could not read Username`: private or absent, go on. Anything else: cannot tell, refuse. (b) is the function `visible(url)`, the one the tests replace; what it makes of git's exit and words is the pure function `answer(code, words)`.
6. `spend.count(root)`, then `share.lock`. The wait for it and all rounds have 600 s together; a network call's time-out is the smaller of 120 s and what is left. The lock is let go before the page is made.
7. A round, after item 5: `ls-remote <url> refs/heads/forge-spend` with the person's login. A line: `fetch --depth 1 <url> refs/heads/forge-spend`; every top entry of `ls-tree FETCH_HEAD` must be a folder that holds `device.json`, else refuse before anything is changed; then `reset -q --hard FETCH_HEAD` and `clean -ffdxq`, so no stray file is ever staged. When `shared/<device>/device.json` names another `computer`, refuse. No line: the first send; a `shared/` that holds a commit or any file is removed whole and made anew, since a shallow clone cannot be pushed into an empty repository. Copy into `shared/<device>/` each sound file of `own/` whose bytes differ, write `device.json`, `add -A -f -- <device>`; when `diff --cached --quiet` exits 0 there is nothing to commit and that is no fault; else `commit -q -m counts`; `push <url> HEAD:refs/heads/forge-spend`. Never force, never merge, never delete a file of `shared/`.
8. A failed push starts the next round after 1 to 3 random seconds, at most 4 rounds; the last error is told.
9. The clone is disposable. A fault of a local git call, a stale `index.lock` included: remove `shared/.git` alone (`shutil.rmtree`, `onexc` clears the read-only bit), `git init`, start the round again once; then report.
10. A branch of its own, `forge-spend`: the repository can serve other private things (L-730SKE).
11. `last-run.json` is written at every end after the setting was read; `sent` moves only after a good push.

### What a person sees

| Case | The line after `spend: not shared: ` | Then |
|---|---|---|
| setting cannot be read, or a wrong key | `<path> must hold {"repository": "https://...", "device": "laptop"}: <what is wrong>` | exit 3 |
| the address is not https, or holds a login | `the repository in <path> must be an https address with no name or password in it` | exit 3; the address is not printed |
| public | `<url> is public: nothing was sent. Make it private, or name another in <path>` | exit 3 |
| cannot tell (offline too) | `cannot tell whether <url> is private: nothing was sent (<git's words>); the next run tries again` | exit 3 |
| private, but no login on this computer, or absent | `git cannot open <url>: it does not exist, or this computer has no login for it. Run once by hand: git ls-remote <url>` | exit 3 |
| 4 rounds failed | `the push failed 4 times (<git's words>)` | exit 3; the counts wait in the home folder |
| another run at work for 10 minutes | `another run holds <lock>` | exit 3 |
| home inside git | `<home> cannot be used (<why>)` | exit 3 |
| the name is another computer's | `the name <device> is taken by another computer, or by this one before <home> was removed: write another "device" in <path>` | exit 3 |
| git would go elsewhere | `your git settings send <url> to another address: nothing was sent. Look at url.*.insteadOf, url.*.pushInsteadOf, remote.*.url and remote.*.pushurl in git config --global --list` | exit 3; the other address is not printed |
| the branch is not ours | `the branch forge-spend of <url> holds other files: nothing was sent. Name another repository in <path>` | exit 3 |
| a fault of the clone that stays | `git failed in <home>/shared (<git's words>)` | exit 3 |

git's words are its lines joined by `; `.

The start line (`at_session_start`), at most 200 characters: `spend: the counts of this computer were never sent -- <command>`, or `spend: the counts of this computer were last sent <n> days ago (<why>) -- <command>`
when `sent` is over 24 hours old or in the future, or `spend: <path> cannot be read, counts are not sent`. No setting: "". It asks no git and no network, and does not import `spend`.

### Edges

1. No setting: exit 0, silent at the start, nothing sent. 2. A public repository: refused before anything is fetched or a device's folder is written. 3. A repository made public later: item 5 runs at each send; the line cannot undo what was sent, the docs say so.
4. Visibility cannot be told: nothing is sent or fetched; `--page` uses what was fetched before. 5. The same device twice: the second send changes `device.json` alone. 6. Two devices at once: the later push is refused and the next round takes the other's files first; each writes only its own folder.
7. A clone behind, dirty, with a merge half done or a stale index lock: items 7 and 9. 8. `.git` of the clone gone or broken: item 9. 9. An empty new repository: the first send makes the branch. 10. Two first sends at once: the second push is refused, next round.
11. A computer set up anew: its old name is refused, under a new one it sends; its former files stay and are counted. 12. A device renamed: both folders hold the same conversations, each counted once. 13. Two computers with one name: the second is refused by `computer`; both would write over each other's copy of one conversation.
14. Killed between commit and push: the next round resets and sends again. 15. Growth: section 2. 16. A login that can read and not push: 4 rounds, the line. 17. `url.*.insteadOf`, `pushInsteadOf`, a stored login, `.netrc`, a header in a project's config: item 5.
18. A git older than the forge asks for (2.43): git's own words in the line.

### Tests (a bare repository in tmp_path; the tests replace the address rule and, but for the row of a public repository, `visible`, which would call every path public; no network; one world for the file, 10 s in all)

- test: two homes and one bare repository: A sends, B sends and makes the page: B's page holds A's rows (S2)
- test: a bare repository that answers without a login: exit 3, no ref made, no device folder in `shared/`, `last-run.json` says why
- test: B pushes between A's fetch and A's push: both devices stand in the branch, no force
- test, table: the answer of the public test (exit 0 with and without text, `could not read Username`, `Could not resolve host`, a time-out) by verdict
- test, one clone in a row: dirty, with index.lock, with a cut HEAD, with no `.git`, then a second empty repository in the setting: each send lands, and a repository above the home stays untouched
- test: a branch `forge-spend` with a file of the person's is refused and keeps its commit; a `pushInsteadOf` in the global config is refused; one home that calls itself `Laptop`, then `laptop`, sends into one folder
- test: a second home with the first one's device name is refused, and the first one's files stand; a stray file in `shared/<device>/` is in no commit
- test, table: settings (absent, cut, `[1]`, ssh form, with a login, a bad device), with `--page` too: exit, line, the login never printed
- test, table: `at_session_start` by setting, `last-run.json` absent, cut, 23 h, 25 h, future
- test: a commit works with no user name in git, and a global hooks path is not run

docs, `spend-devices.md`: what is sent and when; the repository, who sees it; the setting, a different name on each computer; the login once by hand; the table above; how to stop (delete `setting.json`) and to drop a computer
(its setting, and its folder in the branch `forge-spend`). README.md: a row in "where things are kept" and a link; under "Where you decide", after the sentence on the pushed commit: "The token counts are apart from this: they go only to the private repository you name yourself ([token counts of several computers](spend-devices.md))."
A git host whose "internal" projects open to every signed-in user passes the test of item 5: one clause. What is sent names the folder, model and agent names.
mechanisms row for spend_share.py: protects "token counts go only to a repository that is not public"; origin L-739ZSB; cost "a few git calls"; pays "the closing session"; detector its test and the start line; skip "no setting: nothing runs".
DoD: `python -m pytest forge/tests/test_spend_share.py -q` green; `forge/tests/test_journal_dispatch.py` and `forge/tests/test_page_merge.py` still green (they replace `git_rc`).
Lead's acceptance: one live try with the owner's private repository and two home folders; the public test against any public address.

## 6. N4: the button on the board

owns: forge/board/serve.py, forge/board/board.js, forge/board/index.html, forge/board/board.css, forge/board/texts.json, forge/docs/board.md, forge/tests/test_serve.py
waits: built beside N3 from its contract, lands after it. estimate: 115 lines, tests 85, docs 15.

### Build

1. `POST /api/spend`: the same gate as the present POST (Host, Origin, Content-Type, size, a JSON object). It does not take the board's `LOCK` and needs no `revision`: it writes nothing of the work list. It starts one daemon thread that calls `child.run_child` (its cap ends the wait on Windows too) with `[sys.executable, "-B", <forge>/tools/spend_share.py, "--root", ROOT, "--page"]`, `PYTHONIOENCODING=utf-8`, an empty text, the cap 1800 s and `err=subprocess.STDOUT`, and answers at once with the state. A press while it runs starts nothing.
2. `GET /api/spend`: `{"running", "since", "code", "why", "page"}`; `why` is the last line of the output that begins `spend: not shared: ` or, with another exit, the last line; at the time-out `no end after 30 minutes`; `page` the time of the page file or null; times by `local_time`.
3. `GET /spend`: the bytes of `spend.page_file(ROOT)` as text/html, else 404. `spend` is imported inside the function: a broken spend tool costs the button, never the board.
4. The header gets `<span id="spend" hidden>` after the calibration: a link to `/spend` in a new tab, the button, a status text. The page asks for the state at load, on focus, and every 2 s while it runs. A 404 (a server older than the page) or a failed read keeps the box hidden.
5. The narrow-screen rule of `board.css` keeps `#spend` visible beside `#calibration`.

| Key | en | ru |
|---|---|---|
| `spend.run` | Refresh token spend | Обновить расход токенов |
| `spend.running` | Counting tokens since {t}. The first count takes minutes. | Идёт подсчёт с {t}. Первый подсчёт занимает минуты. |
| `spend.open` | Token spend, {t} | Расход токенов, {t} |
| `spend.partly` | The page is new, but not shared: {why} | Страница обновлена, но без обмена с другими компьютерами: {why} |
| `spend.failed` | Not refreshed: {why} | Не обновлено: {why} |

The tool's own line stands in `{why}` as written, in English. Nobody else writes these keys.

### Edges

1. Another site's page presses: a foreign Origin is 403 before anything starts. 2. Another site embeds or reads `/spend`: a foreign Host is 403, `X-Frame-Options: DENY` and no CORS header stand as today. 3. Two presses, two tabs: one run. 4. The board and a close at once: the locks of N1 and N3 make the second wait.
5. No memory folder: exit 2, its line says how to make one; no link. 6. No setting: the page of this computer, no complaint. 7. Not shared, exit 3: `spend.partly`. 8. The tool cannot start, or an uncaught fault: `spend.failed` with the last line. 9. Time-out: `spend.failed`.
10. The board is stopped midway: files are whole by `write_atomic`; the next start shows the time of the page. 11. The page file goes between state and click: 404. 12. A project board from a linked worktree: the page of its main checkout, by `page_file`. 13. A line with markup in `why`: `textContent`.

### Tests

- test (real server, a stub in place of the run): foreign Origin, Host, type: 403 and nothing started; a good press answers `running`, a second starts no second run; then the state of exit 0, 2, 3, a time-out, an OSError
- test: `/spend` gives the bytes as html; 404 with no page, with `memory.Refuse`, and with a `spend` that does not import, while `/api/board` still answers
- test (node): the box hidden on 404; text and link of running, done, partly, failed; `why` with `<b>` stays text
- test (exists): both columns hold every asked key

docs, `board.md`: a section "Token spend": the button is the board's only step to the network, and only with a setting. "The board does not fetch" gets "the project".
DoD: `python -m pytest forge/tests/test_serve.py -q` green with node; the button pressed once in a browser with a stub run.

## 7. N5: the close and the start

owns: .claude/skills/session-handoff/SKILL.md, forge/hooks/session_start.py, forge/docs/close.md, forge/docs/session.md, forge/tests/test_start_tools.py
waits: N3 landed. estimate: 15 code lines, tests 12, docs 4.

1. SKILL.md, section 5, after the archive's line: "Run `python -B forge/tools/spend_share.py` in the background too and wait for its last line: it sends the token counts when `~/.forge/spend/setting.json` names a repository, else does nothing.
   Exit not 0: its last line goes into the report in the chat, never into a tracked file (it can name that repository), and the close goes on." The rule stands here alone; close.md row 5 tells the person in one clause.
2. session_start.py: the body of `archive_note` becomes `tool_note(root, tool, label)`; `archive_note(root)` calls it. `run()` joins the archive's line and `tool_note(root, "spend_share", "spend")` that are not empty. The docstring names the line.
3. session.md: one sentence: the start says when the counts were last sent over a day ago.

Edges: 1. No setting: no line, no cost beyond one look for a file. 2. `spend_share` broken: `spend: not started: <why>` in the form of the archive's line, the start goes on. 3. A linked worktree or a made-up root: nothing, as the archive. 4. A session that never closes: the next press or close sends its counts; the start line tells.
5. What the session writes after the send (its last few replies): counted at the next send of this computer. 6. The start text near its cap: at most 200 bytes more; `arch` is never cut, the cut order holds.
Tests: `test_archive_note` takes the tool and its label as two more columns, with one row for `spend_share`; `test_archive_started_only_without_root` replaces both. At most 12 lines.
DoD: `python -m pytest forge/tests/test_start_tools.py forge/tests/test_start_cloud.py -q` green.

## 8. N6: a cloud session sends its counts

Written by the Lead on the facts of forge/specs/recon/20261229-spend-cloud-facts.md (three trial sessions). One node, one builder.
owns: forge/tools/spend_share.py; forge/tests/test_spend_share.py; forge/docs/spend-devices.md; forge/docs/spend.md; .claude/skills/session-handoff/SKILL.md. The row of forge/mechanisms.json stays true.
size (estimate): 25 code lines, 25 test lines. No new file, no new option.

How it works for a person: the setup script of the cloud environment writes `setting.json` once, all cloud sessions are one device (`cloud`), and the session attaches the private repository at its close and runs the same command. A session that ends without a close is not sent.

"On a cloud host" below: a row of `session_start.CLOUD_HOSTS` whose variable holds its value, read by one function `on_cloud()` of `spend_share.py` that imports `session_start` when called (never at the top: the start's hook imports this module). A hook that cannot be loaded: not on a cloud host.

1. **What is private there.** On a cloud host `visible(url)` does not ask git: the host signs every request, so an answer proves nothing. It asks `gh api --hostname github.com repos/<path> -q .visibility` (the host is named: with `GH_HOST` set another one would answer), `<path>` the path of the address without an ending `.git`, only when the address's host is `github.com`; run by `child.run_child` (cap `timeout`, stderr joined). Exit 0 and the one word `private` -> private. Exit 0 and `public` or `internal` -> public (refused; `internal` is open to every member). Everything else -- another host, no `gh`, another exit, another word, the cap -- -> unknown, refused, with the words. Off a cloud host nothing changes, whatever `gh` says.
2. **One device for all cloud sessions.** On a cloud host `computer(home)` gives the constant `cloud`, neither read from nor written to a file: each session's machine is new, and with a number of its own the second session would be refused as "taken". A computer that asks for the same device name is refused as before, and so is a cloud session when a computer holds the name.
3. **Never less.** On a cloud host `copy_own` leaves a counts file of the branch that holds more tokens than the one at hand (`spend_counts.tokens`): a machine made anew may hold a part of the transcript. On a computer nothing changes: its own count is the truth there.
4. **The start is silent.** `at_session_start` gives "" on a cloud host: every session there begins with no last send, and the close sends.
5. **The refusal says the way out.** On a cloud host the UNKNOWN line ends "; if this session has not attached it: add_repo tool, access push, then run again" in place of "the next run tries again".
6. **The skill** (session-handoff, the bullet of `spend_share.py`): one more sentence: "On a cloud host with that setting, first open the repository it names to the session with the `add_repo` tool, access push, no clone; refused: the command is run all the same and its line is reported."
7. **The page** `spend-devices.md`, a section "Cloud sessions": what is written into the setup script (item 8), that all cloud sessions are one device, that they are sent at the close and one that ends without it is not, that the Claude GitHub App must be allowed to open the private repository, that whoever may use or edit the environment can read the address, that a page made before the send does not show it. In the table "When it says no" the row `cannot tell whether ... is private` names the cloud case. `spend.md`: the bullet of cloud sessions in "What is not counted" says that they are counted when they send, link to the section.
8. The text for the setup script, after the lines of forge/CLOUD.md and before `exit 0`:
   ```bash
   mkdir -p "$HOME/.forge/spend"
   echo '{"repository": "https://github.com/you/your-private-repository", "device": "cloud"}' > "$HOME/.forge/spend/setting.json"
   ```

test: (a) table for item 1 with the runner of `gh` replaced: private, public, internal, two words, exit 1 with a 403 text, no gh, the cap, another host (no call made), an ending `.git`; and off a cloud host the same world makes no `gh` call. (b) one story on the bare repository, cloud host on: two homes with the device `cloud` send one after the other, both conversations stand in the branch; the second sends a smaller count of the first's conversation and the greater one stays; then a computer that asks for `cloud` is refused as taken. (c) a row of the start-line test: cloud host, a setting, no last run -> "". (d) the refusal's words for a repository that is not attached.
edges: `CLAUDE_CODE_REMOTE` set by hand on a computer: `gh` answers with the person's own login and says the truth, the device then takes the constant and a second such computer shares the folder: accepted, the variable is the host's. A setup script that was cut: the setting is unreadable, the line says so. Two cloud sessions closing together: the rounds, as for two computers. A conversation moved to a computer under its own id: counted once by `choose`; under a new id twice (N1 edge 14, not measured).
Lead's acceptance: one live close of a cloud session with the setting (the owner's word starts it); the record stays open until then. It also measures what nobody has: the host's `insteadOf`, `gh` for a repository that is not attached, the setting kept with the environment, whether a changed setup script reaches the next session.
otherwise: a word of `gh` not named here -> unknown, nothing is sent.
non-goals: no send at the start or by a hook; no address in any file of this repository; no reading of another host's API.

## 9. Forks

| Id | Question | Options | Recommended |
|---|---|---|---|
| F1 | What names the project in a sent file | (a) the folder name under `projects`; (b) the group's name set by the sending project | (a): the page's groups then sort every device alike; with (b) a computer without groups sends "other folders". Cost: the folder name holds the project's path, so the system's user name, in the private repository |
| F2 | Counts kept on a computer with no setting | (a) yes, in the home folder; (b) only with a setting | (a): a second page takes seconds, and a deleted conversation stays counted. (b) is stricter to "as today" and a second way through N1 |
| F3 | Read everything, or only what changed | (a) changed only; (b) a full pass at each close and press | (a), about 45 lines: 3 min 51 s and 6.3 GB against 3.8 s for a day's files (facts) |
| F4 | Money in the sent file (the plan lists it) | (a) the rate bucket, priced by the page's table; (b) the price | (a): one table for one page; (b) would mix two tables. Cost: a computer without a table is priced at the base rate |
| F5 | narrows: which addresses | (a) https only; (b) ssh too | (a): with (b) the code could not tell and refuse a public repository; git may still use ssh by the person's `url.insteadOf` |
| F6 | Should the session start also send | (a) no, a line only, as the plan says; (b) yes, detached, once a day | (a): the owner named the close; (b) is about 15 lines if sessions often end without one |

Contradictions met in the brief and the plan:
- The plan lets the button wait for phase 1 alone, but it must also send and fetch. N4 is built beside N3 and lands after it.
- "Exactly the sum" (S1) holds for tokens, replies and money by one table; not for N1 edge 14, which only sent reply ids would cure. Shares by kind are estimates, rounded per conversation.
- Owns are disjoint among concurrent nodes: mechanisms.json is in N1 and N3, docs/spend.md in N2 and N3.

## 10. Small choices closed here

The home folder, not the memory folder: two projects have two memory folders and would be two writers of one device. The setting by hand: two keys do not pay for a command.
No page at a close: it needs a memory folder and nobody looks.
forge/CHANGELOG.md, section 1.1.0, is the Lead's at the version raise.

## 11. Readers

The Lead's list (scratchpad readers-spend.txt, HEAD 5fb80adb), every line:
- spend.py: forge/CHANGELOG.md unchanged (1.0.0's section is history; section 10 above); forge/docs/README.md changes in N3; forge/mechanisms.json changes in N1 (the row of `spend.py` stays, its cost now true of the first run).
- spend.html: forge/docs/README.md unchanged for this name; forge/tests/test_spend.py: its key test judges N2, its data without `devices` is N2 item 3.
- spend-texts.json: forge/tests/test_spend.py unchanged in what it asks.
- serve.py, 37: docs/board.md and tests/test_serve.py change in N4; docs/README.md in N3; baselines/vulture.json, forge-docs.json, rule-origins.md, tests/test_home.py, tools/worklist.py unchanged: they name the file, not its routes; the 29 of forge/archive/ are history.
- board.js, 17: forge/board/index.html and forge/tests/test_serve.py change in N4; forge/rule-origins.md, forge/tests/test_worklist.py unchanged; forge/archive/ history.
- docs/spend.md: forge/docs/README.md changes in N3.
- session-handoff, 12: forge/docs/close.md changes in N5; forge/COORDINATOR.md, forge/project/PAGES.md, forge/rule-origins.md unchanged: they point at the skill or its section 1; forge/archive/ history.
- session_start.py, 123: docs/session.md and tests/test_start_tools.py change in N5; .claude/settings.json, COORDINATOR.md, baselines/suppress.json, hooks/budget.py, mechanisms.json, rule-origins.md, tests/test_hooks.py, test_serve.py, test_start_cloud.py, test_start_project.py,
  tools/dispatch.py, tools/snapshot.py unchanged: they start the hook or call functions left alone; forge/archive/ history.
- The 2 files not read are factory test data: n/a.

Not on the list: `journal.git_rc` (N3). Grep `git_rc` over forge/**/*.{py,json}: callers cardfacts.py, journal.py, page_merge.py, words.py; replaced in test_journal_dispatch.py, test_page_merge.py, test_words.py; an added last keyword changes none.

Blind spots: Grep `spend\.(py|html|md)|spend-texts|import spend\b` over forge, .claude, .github, .codex, .agents: 172 hits in 30 files; less specs and the work list, 7 files, all above.
- transitive: serve.py becomes a reader of `spend` (N4 item 3). Built names: `spend.html` is joined in `spend.build`; `page_file` becomes the one place.
- pinned values, Grep over the docs, CHANGELOG and skills: "nothing else." 1, "asks the network for nothing" 1, "only when you ask" 2 (one is history), "does not fetch" 1: changed in N2 and N4.
- short stem: `spend` is also a word of the budget hook, so file names were sought. Prose: above. Stale base: environment check is outside this role's tools -- a tier with Bash is needed.
- the two new tools: neither name is taken.

siblings, axis 1: transcripts are read by `band` and `spend.Reader` alone; writes go by `memory.write_atomic`, locks by `journal.take_lock`, git by `journal.git_rc`, the folder rule by `memory.memory_dir`.
archive.py at the close: another store and lock, the same section (N5). memory.py refresh: another folder and lock. The board's other writes: the same gate, another lock. Cloud rows of the journal: N1 item 11.

Producers: `own/`, `state.json`, the data `devices`: N1; `shared/`, `device.json`, `last-run.json`, the start line's text: N3 (printed in N5); `setting.json`: the person, told by N3's page.

## 12. Reading trail

Read whole: everything under given: but journal.py, and the facts, band.py, archive.py, siblings.md, project/ROLES.md, PAGES.md, project.json, test_spend.py, board/index.html, forge-docs.json.
In part: journal.py, session_start.py, board.js, test_serve.py, test_start_tools.py, docs/README.md, usage_line.py, CHANGELOG.md, `_io.py`.
Load-bearing claims checked at the carrier: `git_rc` drops GIT_* and has no `env` (journal.py); `Totals.ids` is one set over the run (spend.py); `cloud` skips by `total.local` (spend.py); `memory_dir` climbs for `.git` (memory.py); the POST gate and the headers (serve.py);
`arch` is never cut (session_start.py `render`); `rates_tag` holds the module's path and time (band.py); git 2.43 and Python 3.12 are asked for (docs/install.md).
Estimates: the size of a counts file (the Lead's command, section 2); `GCM_INTERACTIVE` and an empty `GIT_ASKPASS` (N3's live try); git's words offline (not needed: an unknown answer refuses); 1 GB (general knowledge); node sizes.
Memory: only the Lead's line in the facts (the card alone).

## 13. Rulings of the Lead on the forks (29.12.2026)

F1 (a), F2 (a), F3 (a), F4 (a), F5 (a), F6 (a): each as recommended. F1: the folder names go to the owner's private repository alone; docs/spend-devices.md names them among what is sent.
N4 lands after N3, as the draft says. The private repository exists (the owner's yes of 29.12.2026); its address stands in no tracked file.

## 14. The fix round of the two reviews (29.12.2026)

Our critic's R1 to R18 stand in the text, and its five cuts. From the outside review: the clean clone (2), the order of reading (4), the second named limit (5), no `shared/` without a setting (7), the lock for reading `shared/` (8),
one computer to a name (9), one limit for the whole sending (10). S1 is about tokens; money agrees within its rounding.
The architecture is unchanged: the same nodes, files and road. So the Lead checked the round, by forge/COORDINATOR.md, Critic gate.
