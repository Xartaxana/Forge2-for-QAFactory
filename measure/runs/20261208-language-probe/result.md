# Language probe for the factory code: Go binary against Python, 08.12.2026

Question (owner, 08.12.2026): which language for the factory code -- fast, no install trouble, minimal third-party libraries.
Workload: read and JSON-parse `forge/worklist.yaml` (144,237 bytes); median of 20 process starts.

| machine | Go binary, read and parse | Python empty start | Python read and parse | carrier |
|---|---|---|---|---|
| cloud container, Linux amd64, Python 3.13, Go 1.24 | 2.2 ms | 11.2 ms | 17.5 ms | session 8bd14f5e, a timing loop over `subprocess.run` |
| GitHub `windows-latest`, Python 3.12.10 | 14.1 ms | 34.0 ms | 47.4 ms | Actions run 48076839168, job windows |
| GitHub `macos-latest` (arm64) | 5.5 ms | 25.1 ms | 36.9 ms | Actions run 48076839168, job macos |

Also measured in the container: `node -e 0` 22.5 ms, node read and parse 23.3 ms, `bash -c true` 1.4 ms; forge tools `worklist.py list --for architect` 52.5 ms, `words.py resolve D-38` 42.1 ms; `go build` of the probe 4.9 s.

Cross-build: one `go build` per target on `ubuntu-latest` (GOOS/GOARCH) gave binaries of 3.1-3.2 MB for windows/amd64, darwin/arm64, linux/amd64; the Windows and macOS binaries ran on machines with no Go installed (exit 0, `bytes 144237`).

Not shown by this probe: the Windows runner reports `RealTimeProtectionEnabled: False`, so the reaction of Windows Defender (and of macOS Gatekeeper on a downloaded file) to an unsigned binary on an ordinary work computer is not measured. Rust, C#, Java, Dart were not measured.

The workflow that ran it is kept beside this file as `probe-go-binary.yml.txt`; it lived on branch `ccr-e8e14aeb-a38jjd` for one push and was removed.
