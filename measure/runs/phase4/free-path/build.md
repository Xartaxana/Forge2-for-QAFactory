<!-- card: C1-8 -->
# Factory build witness, 14 December 2026

Revision [7121bdcd](https://github.com/Xartaxana/Forge2-for-QAFactory/commit/7121bdcde31d3d4feae4549909f9bcf392e46e26) passed [PR CI](https://github.com/Xartaxana/Forge2-for-QAFactory/actions/runs/49276130700) and [push CI](https://github.com/Xartaxana/Forge2-for-QAFactory/actions/runs/49276119397). Go 1.26.12. Factory source `0e49427e846c937aa42180a9b083dc03b24152436f07eae49d3658dfc53facf3`.

## K7

Two builders ran `python -B forge/tools/factory_build.py build` on Ubuntu and native Windows. The [comparison job](https://github.com/Xartaxana/Forge2-for-QAFactory/actions/runs/49276130715/job/151608280068) found identical directory trees and reported OK for all six files. The local Linux amd64 executable also matched its row. No release, tag or published package was created.

| Executable | SHA-256 on both builders |
|---|---|
| `darwin-amd64/factory` | `61bb5c843822b7745acd8e56a0b119fdcf37bc8df098c7390ff5106c8193faa4` |
| `darwin-arm64/factory` | `8b3b92b2267bf79df9f086e8430b7d6dd3ba62128b26f24ebdce16f588739ce3` |
| `linux-amd64/factory` | `81d9d67e1b2f210dfd36ca4607fc2661871c34a62be2f0ed5aaedc9e24643f02` |
| `linux-arm64/factory` | `1e11a7a3e52aff1349410bef466e07bd0e71eddeab5d4fb7fae0851bc06716b4` |
| `windows-amd64/factory.exe` | `81dc093e7fc745b345a9d192f4c02b572a0f30c409fc75b7485f3411235fe92a` |
| `windows-arm64/factory.exe` | `9070001d46311a0ba01d1e6918f68ac07accb9bf888fbe7b18d8b2938c633438` |

## K1–K6 and K8–K10

The release tests exercise a disposable Git index, including stale, missing, extra and non-executable files, and release identification by tag, local branch and remote branch. A tracked development binary fails. The universality control omits both tracked and ignored binaries while detecting a harness literal under `factory/cmd` and invalid UTF-8 outside the binary tree.

On the previous revision, Go with `GOFLAGS=-n` returned success without an executable. The host command printed `built`. The updated driver isolates the flags, checks the exact module toolchain and replaces a previous executable only after a new output exists. Stubbed success without output now returns 2 from host and 1 from build and release check. The previous bytes survive. With `GOFLAGS=-n GOOS=windows GOARCH=arm64` on Linux amd64 the real host build produced the Linux hash above. A second call returned `fresh`.

`python -B -m pytest -q -p no:cacheprovider forge/tests/test_factory_build.py forge/tests/test_budgets.py` passed 138 tests and six subtests. The Go command tests check both the injected source hash and the unknown version. The independent re-review found the reported build defects resolved. AR-28, the single build command, target list, source hash, C1-5 release carrier and standard-library runtime are retained. The artifact download still requires restoring executable bits when staging a release, as recorded on C1-8.
