# Rulings on the draft forge/specs/20261222-digest-and-selfcheck-out-draft.md (the Architect, 22.12.2026)

The draft of designer t-10771IMT (node G, node S, the rule) returned three forks. All three are technical and are decided by the Architect, until the owner's word (W-691IMT items 1 and 2, decision D-88IMT). The builders follow this file where it differs from the draft.

- GQ1, the old copy after a good install: (a) not kept. Nothing in the factory reads it; to go back the operator installs the older release from her own trusted copy.
- SQ1, a walk of the real factory tree: (a), measured by the Architect on main at 53c67983: `go -C factory run ./cmd/factory rows walk` prints eleven lines "W1 not built: knowledge-keys.yaml: <reader> (<card>)", no other line, and exits 3. Every one of them is a pending reader of the key table, which the knowledge draft (task t-10775IMT, finding 5 of its review) removes. Node S adds the test row "the walk of the real tree has no finding"; while the pending readers stand, the row allows the not-built lines and nothing else.
- RQ1, the sources of the rule's detector: (a) START.md, the craft pages, the data rows and the string literals of other packages, with one allow row for the verb the owner keeps idle.

The draft's contradictions are accepted as it states them: the install receipt stays as the one carrier of the package identity, read and never hashed per command; the built CI row of the page check stays with a Go test command and the unbuilt row of the walk is deleted; the install-time check of the knowledge file is the knowledge draft's.

The order of the nodes on shared files: R1, R2, N3 (the exit check draft), then G, then S; the knowledge nodes follow S (they remove the pending readers the walk still prints).
