# t-10498LOQ readers -- re-review 3 (fix round 4, diff 38a2fa43..73e1862d, T1 and T2 only)

t-10498LOQ fix round 4: fit -- T1 and T2 are closed. 0 blocking findings.
T1: fit -- TestMissingPageTail is gone. The TestRun "missing page" row (pages_check_test.go:100) now expects `file factory/craft/missing.md: statat craft/missing.md: `. Read in the Go source of the pinned toolchain (go.mod `toolchain go1.26.12`; CI setup-go reads `go-version-file: factory/go.mod`), this prefix is the same on Linux and Windows. The trace is under Spot-checks.
T2: fit -- the duplicate world is gone. Its behaviour (an absent page file keeps the stat error text) is now checked at pages_check_test.go::TestRun/missing_page, the row it duplicated. The tighter want replaces the old `"file factory/craft/missing.md"`, and no row is left behind.
TESTS: fit -- killing power: probe P1 below, killed. Expected-value source: Go source (os.rootStat, fs.PathError.Error), not a single-OS measurement. One row per behaviour: the old row and the extra test were merged into one row. File budget: one world fewer. The added comment line is accurate ("Op and path only: the OS tail differs on go-windows").
ONE ROAD: fit -- a test-only diff with no OS branch. The row is the same on every OS.
FACTORY NODE: fit -- the earlier verdict's answers stand (`project differs: none`, `free agent: n/a`). This diff touches only a test.
DUPLICATION AND CONSISTENCY: fit -- none found: grepped `statat\|no such file or directory\|cannot find the file` over factory `*_test.go`. It matches only line 100. The positive control is the same grep, which also hits that line.
CODE QUALITY: fit -- 2 lines in and 12 out, gofmt -l is empty, 0 CR in the file, `GOOS=windows go vet ./tools/pages_check/` is clean.
VARIETY: fit -- an absent page still refuses on every OS. The test no longer depends on the OS's message text.
ARCHITECTURE: fit -- no producer or reader changed. The commit names T1 and T2. AR-9 (refusal texts kept) is unaffected because the product text is unchanged.
RATCHETS: none raised -- no ratchet row was touched. CI was not run on this branch, so it is the batch's to run.
probe: P1 killed (1 of 1; runner forge/tools/mutate_once.py --root /home/user/wt/t-10498LOQ, control green, tree clean before and after)
class completeness: the surface is the OS-dependent tail of a confined-stat error in a test's expected value. Axes walked:
- OS: unix and wasip1 use root_unix.go, windows uses root_windows.go, and both build the same PathError. plan9 and js use root_noopenat.go, which has the same Op "statat" and Path name, but they are not CI rows.
- The Windows error kind: ERROR_FILE_NOT_FOUND or ERROR_PATH_NOT_FOUND changes only the tail.
- The path separator: the outer Path is the caller's `name`, not the rejoined parts.
- doInRoot's `*PathError` rewrite: it only touches an inner error, and Windows Openat returns a bare Errno.
Neighbours: the factory test files that pin OS error text (the grep above, 1 site).

## Findings
None.

## Seam and class notes
- Only the test file changed. RegularFile, checkFile and PagePath are untouched since 38a2fa43, so the product code is as fit as in re-review 2.
- I did not see the builder's red-before on 392ab4b0, because it is not in my manifest. P1 reproduces 392ab4b0's absent branch exactly: the mutant drops the second Lstat and falls back to fs.ErrNotExist, the same text that `git show 392ab4b0:factory/tools/pages_check/pages_check.go` checkFile prints. The row fails on that text, which confirms the red-before independently.

## Spot-checks
- How the Windows message is built, in GOROOT=/root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.12.linux-amd64/src:
  - The shared file os/root.go defines `func (r *Root) Lstat(name string)` as `r.logStat(name); return rootStat(r, name, true)`, so `name` is passed unchanged.
  - On Windows, os/root_windows.go rootStat returns `&PathError{Op: "statat", Path: name, Err: err}` when doInRoot fails. On unix, os/root_unix.go rootStat has the same literal.
  - io/fs/fs.go:267 `func (e *PathError) Error() string { return e.Op + " " + e.Path + ": " + e.Err.Error() }` gives `statat craft/missing.md: <tail>` on both OSes. PagePath (pages_check.go) returns `craft/missing.md` with a forward slash.
  - In os/root_openat.go doInRoot, the last element calls f. The Windows f is `openat` -> `windows.Openat`, and internal/syscall/windows/at_windows.go returns an Errno (ntCreateFileError) or `syscall.ERROR_FILE_NOT_FOUND`, never a PathError. So doInRoot takes `default: return ret, err`, and the `case *PathError` branch, which rejoins parts with PathSeparator, is not reached. Even if it were reached, it would only rewrite the inner Path, not the outer prefix.
  - RegularFile's first Lstat sees `errors.Is(err, fs.ErrNotExist)` true on Windows (Errno.Is maps ERROR_FILE_NOT_FOUND and ERROR_PATH_NOT_FOUND), so control reaches checkFile's absent branch, and its second Lstat produces the message.
  - The fixture creates `craft/`, so the Windows code is ERROR_FILE_NOT_FOUND.
  - Expected stderr on windows-latest: `page one file factory/craft/missing.md: statat craft/missing.md: The system cannot find the file specified.`, which contains the want.
- The go-windows row exists: forge/ci-jobs.json `{"id": "go-windows", ... "runner": "windows-latest"}`.
- Cyrillic: 0 in the commit message and 0 in the diff (python regex `[\u0400-\u04ff]`).

## Trail
- Read: the brief c25; re-review 2 (T1, T2); `git diff 38a2fa43..73e1862d` (1 file, +2 -12); pages_check.go checkFile and PagePath; pages_check_test.go TestRun (lines 96-134); local/package_data.go RegularFile; the Go sources named above; 392ab4b0 checkFile.
- `git status --porcelain` (review tree): empty, before and after the probe.
- `go test -count=1 ./tools/pages_check/`: `ok  	factory/tools/pages_check	0.196s`
- `GOOS=windows go vet ./tools/pages_check/ && echo vet-ok`: `vet-ok`. `gofmt -l tools/pages_check/`: empty. `grep -c $'\r' pages_check_test.go`: 0.
- P1: `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10498LOQ --target factory/tools/pages_check/pages_check.go --old '_, e = r.Lstat(name)' --new '_ = name' --package tools/pages_check --test 'TestRun/missing_page'`. The control printed `--- PASS: TestRun/missing_page` and `ok`. The mutant printed `error: page one file factory/craft/missing.md: file does not exist` and `--- FAIL: TestRun/missing_page`, then `outcome: killed`.
