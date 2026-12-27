other-vendor review | model: gpt-6-luna | reviewed: 34aaf55e7a27b93515f6966b98f54075cb67eb20 | sessions: 1 | parts not read: none
spec: forge/specs/20261226-collect-skill-spec.md

## Part whole

report: final answer (путь handoff-файла не предоставлен)
blocker — 2 замечания: 1) `factory/tools/collect/pack.go:1109–1112` — при записи валидных `doubt` или `return` `clean` проходит через неэкспортируемое embedded-поле `doubtRow`/`returnRow`, после чего `SetString` паникует из-за недоступного для записи reflection-поля; pack не доходит до файла и печати. Это нарушает CS1 §3.4, шаги 3–4, и тестовый контракт CS1 T3 на одну запись каждого вида. 2) `factory/data/craft-pages.yaml:92` — ручной fallback объявляет `collect-pack/1`, но опускает обязательные поля формы из CS1 §2 (например `about`, `factory_version`, `made_at`, `from`, `to`, `left_out`, `paths`, `doubt`, `return`); сценарий: программа недоступна, агент создаёт fallback по инструкции, и файл уже не соответствует заявленной форме pack.
class completeness: оси упаковки и соседние виды записей просмотрены; прочие подтверждённые находки не установлены. Q1: blocker по двум контрактам выше. Q2–Q12: не выношу дополнительных находок; запускать проверки не мог, доступно только чтение. Replacement texts: none. Probe: none — нет Bash и доступа к запуску runner; выводы получены трассировкой кода.
trail: прочитаны `CLAUDE.md`, `.claude/agents/critic.md`, `factory/RULES.md`, обе спецификации и весь `input/diff.txt`; сопоставлены pack-cleaning/reflection и ручной fallback со спецификацией. Команды и тесты не запускались.
questions: none
needed beyond the manifest: none

## Marks (Lead, 27.12.2026)

- 1 (pack.go `clean`, SetString through the embedded `doubtRow`/`returnRow`): false. Checked: Go's `reflect.Value.Field` sets `flagEmbedRO` on an unexported embedded struct and clears it again on that struct's exported fields, so `Between`, `Why`, `Stage` and the others stay settable; `pack_test.go` plants one `doubt` and one `return` record (rows `doubt/20261201T080003Z-1.json`, `return/20261202T080000Z-1.json`) and expects them packed with `Packed: 2 findings, 1 word, 1 path, 1 doubt, 1 return.`, and `go test -count=1 ./tools/collect/...` passes on 34aaf55e (accept witness of t-11149JHC).
- 2 (craft-pages.yaml, the hand-made file omits fields of the pack form): real, spec text only. The page's last step is spec part B step 9 word for word, and `measure/tools/collect_rank.py::read_pack` takes absent kinds as `[]` and an absent `left_out` as `0`, so no reader breaks; but the form table of spec part A said `never missing` for the five kinds with no exception for that file. Fixed in the spec: a sentence under the table names the fields a file made by hand holds and how the reader takes the rest.
