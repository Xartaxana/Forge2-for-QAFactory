# retro aff20e1d-f2ad-5d97-bb9d-80120d2a1cfa
session: aff20e1d-f2ad-5d97-bb9d-80120d2a1cfa
window: 2026-12-19T11:33:34Z .. 2026-12-19T12:31:19Z
<!-- retro:counts:begin -->
counts: ok
dispatch: builder=2 critic=2 designer=3
accept: 5
reject: 2
return: 2
retried tasks: 0
cut: 0
cap_warning: main=1
hook_failed: 0
refuse: 0
refuse (git hooks): none journaled
ask_owner: 0
ask_owner repeats: 0
refuse (worklist.py): 1
evidence page read: 2
<!-- retro:counts:end -->
## REASONS
dispatch: 7 запусков (designer 3, critic 2, builder 2) на одну цепочку: раздача приоритетов 172 карточкам (t-10352MQX) и правило «приоритет обязателен» (t-10353..t-10356MQX, карточка L-465MQX). Нормальная цена механизма по COORDINATOR; fix: nothing.
accept: 5 -- t-10352MQX, t-10354MQX, t-10353MQX, t-10356MQX, t-10355MQX (с witness pytest 263 passed); fix: nothing.
reject: 2, оба converging. t-10353MQX (spec, F1-F10 критика t-10354MQX: лимит байт COORDINATOR, тестовые фикстуры) и t-10355MQX (capability: билдер написал 6 из ~20 строк тестовой таблицы «по бюджету строк», два мутанта M1 и F3 выжили на 259 тестах). Причина второго: спека задала таблицу T1-T21 и «бюджет строк», билдер урезал её сверху вниз, а важные строки (T10b, T3, T11) оказались ниже. fix: spec -- спека с тест-таблицей помечает строки, без которых край не охраняется, как обязательные, а не «по бюджету».
return: 2 -- возвраты дизайнера и билдера записаны Лидом до приёмки; fix: nothing.
cap_warning: main=1 -- контекст Лида дошёл до [private] до /compact, владелица сжала по сигналу; fix: nothing.
refuse (worklist.py): 1 -- add карточки L-465MQX отказан: --source без вида (`W-574MQX` вместо `owner:W-574MQX`) и --doc от корня репо вместо forge/. Отказ правильный и назвал обе проблемы сразу; fix: nothing.
evidence page read: 2 -- прочитан скилл evidence (L2 правка и бриф); fix: nothing.
## QUESTIONS
Q1 What did the session have to find out itself although it belonged in the dispatch or on the boot page? -> (1) журнал accept отказывает в заметке длиннее 300 знаков: коммит ушёл без строки accept, пришлось доложить вторым коммитом (t-10352MQX); число 1; fix: tool -- journal.py мог бы печатать лимит в --help. (2) refs.py краснеет на ссылке `файл:строка` в спеке; спека дизайнера содержала `README.md:38`, CI PR 114 красный один раз (run 50487727596); fix: rule text -- в designer.md назвать refs-проверку для черновика, или дизайнер запускает refs.py (у него нет оболочки: Lead запускает refs.py до коммита спеки).
Q2 What was read at the start and never needed? -> nothing: старт после /compact был коротким, BOOT нужен.
Q3 Per refusing hook or gate of the counts: refused rightly | refused wrongly | noise? -> worklist.py add: refused rightly. PostToolUse-хук записал dispatch-строку сам (W-210), один раз до компакта он сообщал, что строка не записана, из-за отсутствия task id в description -- noise после ручной записи. CI refs: refused rightly.
Q4 Which decisions did the session take itself and is not sure about? -> (1) 169 приоритетов записаны как агентские (set --priority), не owner-set, хотя владелица одобрила список: агенты смогут их менять; при частых правках её рукой это видно через PR1. (2) L-127, L-128 перехвачены у мёртвой сессии 01a23d20 только ради приоритета, статус in_work оставлен -- карточки висят в работе за этой сессией. (3) `add` без --kind получает шестую ошибку про приоритет (критик: верно по спеке).
Q5 Which questions to the owner are still open (only what she alone can know or decide)? -> нет открытых: W-576MQX..W-579MQX закрыли все вопросы по приоритетам.
missing: 01a21dac-01ca-7c21-9c11-60d846214861, 0e4776ae-4a66-4981-9aad-e6105568537c, 4a36c8e4-7014-410b-9d48-a3b36ca0cd1a, 90d4afc4-2c4f-4694-a38b-df8f4ac34380, 9866fdd0-fd1d-560b-b356-00d7b2304ebf, 9cc6dd3e-6258-523c-88b4-c141ac442e55, codex-pdca-63801b61e005
