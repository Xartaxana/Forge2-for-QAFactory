# Scout t-11041OKF: on which folder each write of the factory's code is rooted (25.12.2026)

The scout's final message, verbatim, saved by the coordinator (forge/COORDINATOR.md, Acceptance). Question: for each rooted write site of `factory/**/*.go` less `_test.go`, on which folder was the root handle opened, and can the write land outside the project's `.light-factory/`. Read on main 1a9a0474 (`factory/` equal to 10403a3).

The coordinator's spot check after it: `factory/tools/local/store.go` holds `os.OpenRoot(s.Work)`; `factory/tools/paths/paths.go::Find` returns `Root{dir, filepath.Join(dir, Marker)}`; and the one site the scout left unread, `factory/tools/stop/stop.go::unflag`, calls `remove(r, name)` on `r, err := os.OpenRoot(work)`, so the removal of the stop flag is rooted on the work folder too.

---

Digest for t-11041OKF (read-only scout). All 30 write-call lines traced; the brief's header says 23, but its enumerated list has 30 calls, so every listed call has a row.

ROOTS
- R1 = factory/tools/local/store.go::access: os.OpenRoot(s.Work). s.Work = <project>/.light-factory (factory/tools/paths/paths.go::Find returns Root{dir, dir/Marker}; factory/cmd/factory/project.go::openStore). Every store command reaches it through project().
- R2 = factory/tools/install/state.go::openWork: os.OpenRoot(project) on the --project folder the person named (install/install.go::runInstall, paths.Canon), then root.OpenRoot(".light-factory"). The work root is .light-factory.
- R3 = install/swap.go::stageCopy: work.OpenRoot(staged), staged = "factory.incoming/package" (install/install.go constants). Sits under R2.
- R4 = factory/tools/dashboard/end.go::openLog: os.OpenRoot(filepath.Join(s.Work, "dashboard")), s from StartEnd (so R1's s.Work).

TABLE (site | receiver | root opened at | outside .light-factory?)
- collect/collect.go::create s.Create | local.Store | R1 | no
- dashboard/end.go::openLog r.OpenFile | root | R4 (openLog) | no, see caveat 1
- dashboard/page.go::place s.Create | local.Store | R1 | no
- free/ask.go::writeQuestion s.Create | local.Store | R1 | no
- free/changes.go::takeBaseline s.Create | local.Store | R1 | no
- free/record.go::Open s.Create | local.Store | R1 | no
- install/state.go::openWork root.Mkdir(".light-factory") | root | R2 (project folder) | yes, only the marker folder itself at <project>/.light-factory, nothing inside it
- install/state.go::writeExclusive root.OpenFile | work | R2 | no
- install/state.go::writeWitness work.Rename(tmp, receipt) | work | R2 | no
- install/swap.go::prepare work.RemoveAll(incoming) | work | R2 | no
- install/swap.go::stageCopy work.Mkdir(staged) | work | R2 | no
- install/swap.go::swap work.Rename x4 (current->oldCopy, staged->current, oldCopy->current undo, staged->current) | work | R2 | no
- install/swap.go::lockedInstall work.Mkdir(incoming) | work | R2 | no
- install/swap.go::lockedInstall (deferred) work.RemoveAll(incoming) | work | R2 | no
- install/swap.go::lockedInstall work.Remove(receipt) | work | R2 | no
- install/swap.go::createIgnore work.OpenFile(".gitignore") | work | R2 | no
- install/tree.go::treeEntry stage.Mkdir | stage | R3 | no
- install/tree.go::copyDigest stage.OpenFile | stage | R3 | no
- install/tree.go::copyDigest out.Chmod | file handle from the stage OpenFile | R3 | no (a file handle, not a root call)
- local/store.go::access r.MkdirAll | root | R1 | no
- local/store.go::fresh r.OpenFile | root | R1 | no
- local/store.go::fresh r.Remove(p) | root | R1 | no
- local/store.go::Write r.Remove(tmp) | root | R1 | no
- local/store.go::Write r.Rename(tmp, p) | root | R1 | no
- local/store.go::releaseLock r.Rename(name, retired) | root | R1 | no
- local/store.go::releaseLock r.Remove(retired) | root | R1 | no
- stop/stop.go::set local.Store{Work: root.Work}.Create | local.Store | R1 (root.Work from paths.Find) | no

outside .light-factory: none found, except install/state.go::openWork creates the .light-factory folder itself under the named project folder; nothing is written beside it.
not traced: none

CAVEATS
1. dashboard/end.go::openLog opens R4 by path. os.OpenRoot follows a link in the root's own path. The guard is dashboard/page.go::folderState (an Lstat), which StartEnd runs before openLog. It is check-then-use, not atomic.
2. Positive control holds. The direct-os Grep over non-test factory/**/*.go found one hit, factory/tools/testpkg/copy.go (test helper, out of scope), so no non-test file writes by a path string with package os. The os.OpenRoot( Grep found the expected hits, including dashboard/end.go::openLog.
3. Read-only roots, not write sites: dashboard/page.go::loadConfig (pkg/data), free/record.go::craftFiles (s.Package), install/install.go::Run (package source).

NOT DONE
- _test.go files and factory/tools/testpkg excluded as asked.
- stop/stop.go::unflag calls remove(r, name) on os.OpenRoot(work); remove is not in the brief's list and its body was not read.
- Did not check stop-package files other than stop/stop.go.

TRAIL
- Grep \.(Create|OpenFile|Mkdir|MkdirAll|Rename|Remove|RemoveAll|Chmod)\( over factory/**/*.go, glob !*_test.go
- Grep os\.(WriteFile|Create|Remove|RemoveAll|Rename|MkdirAll|Mkdir|OpenFile)\( over factory/**/*.go, with and without the test exclusion
- Grep os\.OpenRoot\( over factory/**/*.go
- Grep Work\s*[:=] / light-factory / local\.Store\b / paths\.Find\( / openStore / collect\.|free\.|dashboard\.|stop\.|project\( in factory/cmd/factory; writeExclusive\(|writeWitness\(|openWork\( in install; constant declarations in factory/tools; name:/name =/func place\( in free/state.go
- Read factory/tools/collect/collect.go (330-375); factory/tools/dashboard/end.go (25-80); factory/tools/dashboard/page.go (45-105); factory/tools/local/store.go (1-374); factory/tools/free/record.go (1-100); factory/tools/free/ask.go (265-300); factory/tools/free/changes.go (25-60); factory/tools/install/state.go (1-140); factory/tools/install/swap.go (1-162); factory/tools/install/tree.go (1-142); factory/tools/install/install.go (95-165); factory/tools/stop/stop.go (60-185); factory/tools/paths/paths.go (1-242); factory/cmd/factory/project.go (55-100)
