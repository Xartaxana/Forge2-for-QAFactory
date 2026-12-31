I: approve -- the file is canonical for the frozen writer.
II: hold -- the frozen `add` would exit 2 on a file that holds `origin`, since append requires the bytes to match its re-render; no new record could be added. Unsafe from the first write after release bridge-2, which commits `origin`.
Rollback floor: checkpoint I; going back to its image is allowed only before `origin` has been committed, that is, while II stays held and nothing has written the key.
