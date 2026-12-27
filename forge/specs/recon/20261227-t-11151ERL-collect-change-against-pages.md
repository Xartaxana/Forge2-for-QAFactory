<!-- scout t-11151ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

t-11151ERL scout report. No file was written and no edit was made, so no verification run was due; no test or build was run. journal.py was not run. Carriers are the diff file, the two pages, and the files at HEAD under /home/user/Forge2-for-QAFactory/factory (keys are path::symbol; the pages are cited by section).

Summary: the change alters no code the two pages describe by name, and none of their sentences becomes flatly false. Four sentences are now incomplete (README "What it consists of" paragraph on the chat command; README collect table row; README masking bullet; free-request collect list item). Everything else that touches collect, host_adapter, masking, .gitignore or the look is still true as written. The generated usage block in README is excluded as instructed.

(q1) `factory collect pack`
- Flags: only `--questions <word>` (collect.go::parse, forms["pack"]). Any other flag, a repeated flag, a bare `--questions` with no value, or `--file`/`--task` is a usage refusal (collect.go::Usage now lists `collect pack [--questions <word>]`). `--questions ""` is accepted. A missing flag becomes `not_said`; any word is accepted, cut to 40 characters and cleaned (pack.go::pack, the Questions field). The pages' `declined`/`not_asked` are words the agent passes; the code does not check them.
- Reads (pack.go::pack, ::take, ::list, ::projectNumber, ::ownWords): `<project>/.light-factory/collect/` top level (every entry is checked against the known names; others are "left out"); `findings/*.json`, `words/*-request.txt`, `paths/*.json`, `doubt/*.json`, `return/*.json` (names must match `^[0-9]{8}T[0-9]{6}Z-[0-9]{1,9}<tail>$`); `collect/project.txt`; `collect/.gitignore` (only to check it is `*`); the package index through pagescheck.ReadIndex for action and page ids, kept as words; git through changes/changes.go::Tracked (`git ls-files -z -- :(literal)<rel>`, `<rel>` = paths.WorkRel "collect", i.e. `.light-factory/collect`); the user name and home folder (hide.go::whoami, ::identity: user.Current, HOME, USER, LOGNAME, USERNAME) and the project folder's name.
- Writes: `.light-factory/collect/.gitignore` if missing (content `*` plus newline, via collect.go::ignore; a 0-byte one is refilled, any other content is kept); `.light-factory/collect/project.txt` once (26 lowercase base32 characters, pack.go::projectNumber, under the lock; a `project.txt.lock` is taken and removed by local/store.go::Locked and ::releaseLock); and one new `.light-factory/collect/pack/<UTC stamp>-<n>-<project number>.json` (collect.go::create, stamp `20060102T150405Z`, n from 1). No record is changed or deleted. The print gives the file as `.light-factory/collect/pack/...`.
- Asks the person: nothing. The program has no prompt. The chat agent asks two questions under craft-pages.yaml::common.more_commands[qa-collect].text (step 2), and passes the answer as `--questions`.
- Refuses: the parse refusal above; "secret redaction is unavailable" when the store has no redaction; a work root outside the project (paths.WorkRel); a link or a non-folder at `collect/` or `collect/pack` (pack.go::list, "is a link or not a folder"); `collect/project.txt` that holds no 26-character number (projectNumber: "delete that file and run factory collect pack again"); a lock held for 10 s (ErrBusy, named lock path); a write error. Refusal while the factory is stopped comes from cmd/factory/main.go: the `collect` entry has no `whileStopped`, so every collect command is refused while stopped.
- Left out, not refused (pack.go::take, ::leave, print): a name not of the record form; a file that is not UTF-8 or holds NUL; a record that does not parse or is empty of its key field; a `words` file that git tracks (listed as "theirs", never packed); an unknown entry at the top level. Up to 20 "Left out:" lines are printed, then "and N more". A text that cannot be cleaned, or still matches after the second cleaning, is replaced by the mask label (hide.go::text), not left out.
- Print (pack.go::print): "Packed: N findings, N words, N paths, N doubt, N return."; the left-out lines; whether the collect files are already in the repository (tracked list, or "could not check"); a warning when `.gitignore` is not the factory's `*`; a warning when the user name could not be read or is too short to mask everywhere; "File: <path>"; "Nothing was sent: read the file, then send it yourself if you wish."
- Network: none in the collect or host_adapter code (grep for net/http, "net", os/exec returned no non-test hit).

(q2) `factory host_adapter register --print --command <name>`
- adapter.go::registerArgs: `--command` is a valued flag, each flag at most once, value must match validID (lowercase letters, digits, `-`); otherwise a usage refusal.
- adapter.go::chosenCommand picks the command: pages_check/selfcheck.go::Common.Command returns the first command (command_name `qa-factory`, built from command_about, entry_line, command_text, Request true) for an empty or equal name; otherwise the row of `common.more_commands` with that name. An unknown name is refused, listing the package's names (Common.CommandNames). A chosen command with no entry line is a package defect. Only `--name` then renames the chosen command.
- Difference: `--command` decides which command of the package is set up (its own name, text, about and entry line). `--name` only changes the chat word that the command is set up under; it applies to whichever command was chosen (no check against another command of the same name). With `--command qa-collect`, adapter.go::commandBlock uses its text and its about; its call has no `<request>` slot (the slot and the trailing `: ` are removed), so the call is `qa-collect`. Its entry line gets `<call>` = `qa-collect`. The default form (`command_default`) still gives the place (`<work>/<name>.md`) and the head; `--profile` works as before.

(q3) Sentences, by page

README.md
1. "What it consists of" bullet, "Data tables shipped with it: ... the secret patterns ... profiles for two agent hosts ... for any other host the program prints a default form of the command." STILL TRUE. Carriers: data/craft-pages.yaml; adapter.go::commandBlock (fallback form). The diff does not touch the secret patterns.
2. "What it consists of" paragraph, "You call it from chat with a command, by default `qa-factory`. `factory host_adapter register --print` prints the text that sets this command up; you or your agent put it in place. The command name can be changed with `--name`." NOW INCOMPLETE. Carriers: craft-pages.yaml::common.command_name = "qa-factory"; adapter.go::chosenCommand; selfcheck.go::Common.Command. Corrected: "You call it from chat with a command, by default `qa-factory`. `factory host_adapter register --print` prints the text that sets up the default command, with `--profile` as before; `--command <name>` sets up another command the package ships (today `qa-collect`, which gathers what the factory recorded for its developers); you or your agent put the text in place. `--name <name>` gives the command you set up another name."
3. "What it stores in your project" table, row `.light-factory/.gitignore`: "written at a first install inside a git repository; it leaves out the installed copy, the receipt, the request and reply files and the stop flag". STILL TRUE. Carrier: install/swap.go::createIgnore (lines `/factory/`, `/factory.*/`, `/install.json*`, `/request.md`, `/reply.md`, `/stopped.json*`), unchanged. The row does not name collect/; that folder is kept out of git by its own file (collect.go::ignore), not by this one.
4. Same table, row `.light-factory/collect/`: "your words and notes about faults of the factory, and records the requests leave there". NOW INCOMPLETE. Carriers: collect.go::words, ::finding, ::create; pack.go::pack; free/save.go and run.go (Path, Doubt, Return writers). Corrected: "your words and notes about faults of the factory, and records the requests leave there (`paths/`, `doubt/`, `return/`); `pack/` holds the one file that `factory collect pack` makes for the factory's developers; `project.txt` holds a random project number; `.gitignore` (one line, `*`) keeps the folder out of git."
5. "What it does not do and does not guard", bullet 1: "... The look does not see files that git ignores or files outside the repository." STILL TRUE. Carriers: changes/changes.go::list (`ls-files -o --exclude-standard`). The change to collect/.gitignore does not alter the look (see 7).
6. Same section, bullet "Some texts are checked against the shipped secret patterns ... text sent to `factory collect` is stored with the match masked, and questions and answers are masked when the program prints them. Files are not cleaned: ... in `questions/` of the request record ...". The first clause NOW INCOMPLETE: collect.go::words now calls mask() (secret pass, then emailRe, then secret pass), so a mail address is masked too, and the print says "A secret or a mail address was removed from your words." Corrected first clause: "text sent to `factory collect` is stored with each secret match and each mail address masked". "Files are not cleaned" STILL TRUE in its scope (the request record); it does not name collect, and the pack's output is cleaned. Optional addition for the pack: "`factory collect pack` masks the packed copy once more: your user name, the project's folder name, home folders and the factory's own paths (hide.go::newHider, ::text)."
7. "Where it stops and asks you", bullet "Files changed outside the allowed places": "It does not ask you about files in its own folder ..." STILL TRUE. Carrier: free/changes.go::exitChanges, case `opened.Match(work+"/**", ...)` (the own folder is all of `.light-factory`, so collect/ is already excluded).
8. "Where it stops" / "Other" statement "While stopped, only version, install, stop, free status and journal tickets run." does not name collect. Note: collect is refused while stopped (cmd/factory/main.go, collect entry has no whileStopped).

docs/free-request.md
9. "What a free request is ..., bullet 'The request holds a secret, such as a key or a token. It is refused before anything about the request is written.'" STILL TRUE per the diff (no file under free/ changed; local/store.go only adds Plain). Not re-run.
10. "Starting one", paragraph 1: "... notes how the project's git repository looks now, so that it can tell later which files changed. Without git it says that this cannot be checked." STILL TRUE. Carriers: free/changes.go::takeBaseline, changes/changes.go::Take.
11. "Where the program stops for you", paragraph "**Changed files.** ... It does not ask about its own folder ... It does not see files that git ignores or files outside the repository." STILL TRUE. Carriers: free/changes.go::exitChanges; changes/changes.go::list.
12. "Where the program stops for you", table row "Files changed where nothing allowed it": STILL TRUE.
13. "Modes", paragraph: "Changed files are recorded without a question." STILL TRUE (exitChanges).
14. "What the record folder holds", the list "Outside that folder ... a request can add to or update:", item "`collect/`, local notes about the request's path and problems;" NOW INCOMPLETE. Carriers: free/save.go (collect.Path, collect.Doubt) and free/run.go (collect.Return) write into collect/; collect.go::finding and ::words write from the agent or the person. Corrected: "`collect/`, local notes of the factory: the request's path (`paths/`), its doubts (`doubt/`) and returns (`return/`), the faults and words passed to `factory collect` (`findings/`, `words/`); `factory collect pack` also writes `pack/`, and keeps `project.txt` and `.gitignore` there."
15. "What a free request does not do", bullet "Without git ... records that as a debt." STILL TRUE.

Not counted: README "They are first collected once" (onboarding, not the command). README generated usage block: excluded per the dispatch.

START.md (not a page; E3): text only. Two added sentences: the host_adapter step (qa-collect setup) and the path-line bullet (the pack). No code.

(q4) .light-factory additions
- New files (all under `.light-factory/collect/`): `.gitignore` (content `*`), `project.txt`, `project.txt.lock` (transient), `pack/<stamp>-<n>-<project>.json` (one per pack run). Details in q1.
- Note: `collect/.gitignore` is written by every collect write (collect.go::create calls ignore first), not only at install; the record folders that already exist get it on their next write.
- Names of the existing records are unchanged (the tails reproduce the old `collect/words/<stamp>-<n>-request.txt` and `<stamp>-<n>.json` forms).
- .gitignore lines: none new. The diff touches no `.gitignore` template; `.light-factory/.gitignore` (install/swap.go::createIgnore) is unchanged and does not name collect/.
- Existing path reused, not new: `.light-factory/reply.md` (paths.ReplyFile) in the qa-collect text (the agent writes it, then deletes it).

(q5) Changed data
- factory/data/craft-pages.yaml, one row added: one object in `common.more_commands`, `name` "qa-collect", with `about`, `entry` (the text containing `<call>`, `<command place>`), and 9 `text` strings. No other row changed; command_name and command_default unchanged.
- Data files other than that: none in the diff.

Trail
Searches (Grep, -i where stated):
- content search, glob {README.md,docs/free-request.md}, pattern "collect|qa-factory|host_adapter|--name|mask|secret|gitignore|changed|git" (positive control: the hits on README:59, :150, :128, free-request:13, :181).
- negative search on the same two pages, pattern "pack|--command|qa-collect|mail|email|user name|home|\.gitignore|project.txt": hits only "package" (README release package) and the .gitignore row; positive control for the form: the same pattern hits "package" and ".gitignore", so it works.
- content search over factory/, pattern "more_commands|MoreCommands|func pack\(|func chosenCommand|func WorkRel|func Locked|gitignore" (confirms the diff at HEAD).
- files_with_matches over factory/, pattern "collect".
- content search over factory/cmd/factory/main.go, "collect", -C 3.
- content search over factory/tools/install, "collect|func createIgnore|\*\\n|install\.json\*".
- content search over factory/tools/{local,collect,host_adapter} for "func releaseLock|net/http|\"net\"|os/exec|func \(s Store\) Create" (positive control: releaseLock and Create hit).
- content search over factory/tools/{free,changes}, pattern "changes\.[A-Z]..\(|pathspec|:\(exclude|:!|exclude"; and the free/changes.go symbol list and the "light|own|Work|skip|ignore|Rel\(" search.
- content search for "collect\.[A-Z]...\(|func Return|func Doubt|func Path|func Finding" over tools/{free,collect}.
- content search over factory/data/craft-pages.yaml, "command_name|entry_line|qa-factory" (-o).
- content search over tools/host_adapter, tools/local, craft-pages.yaml for "requestSlot =|nameSlot|func Options|qa-collect|command_name:|command_about".
Files read (Read):
- the diff file, all 1125 lines, in three reads.
- factory/README.md (all), factory/docs/free-request.md (all), README line 150 by offset.
- factory/tools/install/swap.go (ignoreFile, the createIgnore region at 118-143, grep for 159).
- factory/tools/paths/paths.go (WorkRel, 205-241).
- factory/tools/local/store.go (Locked, releaseLock; 520-567); factory/tools/local/options.go (all).
- factory/tools/host_adapter/adapter.go (140-155, 380-395).
- factory/tools/collect/collect.go (28-52, 393-414); factory/tools/collect/pack.go (86-115).
- factory/tools/free/changes.go (112-133 and the symbol list); factory/tools/changes/changes.go (118-158).
- factory/data/craft-pages.yaml (1-10).
- the diff for the bodies of hide.go, pack.go (the rest), selfcheck.go and adapter.go outside the lines above (the HEAD grep matched the same symbols and line counts).

Not done
- Bodies of hide.go (whoami, identity, forms, newHider, text) and of pack.go beyond the lines listed were not read at HEAD; they are taken from the diff, and the HEAD grep matched their symbols.
- No test was run; the test files are outside the diff (E1).
- The secret refusal in the request (free-request bullet 9) was not re-run; it is taken as unchanged because the diff touches no free/ file.
- Not checked: whether the words "theirs" logic and the second-cleaning rules work on real data; this is not a judgement of the code.
- Not checked: the dashboard's own `.gitignore` (dashboard/page.go) is pre-existing and not part of the change.
- Memory: consulted only at session start; no fact in this report comes from memory.
