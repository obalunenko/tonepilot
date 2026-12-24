# Tasks · 001-gx1-compatibility

**Input**: spec.md, plan.md, quickstart.md. ID локальны для фичи, в скобках указаны roadmap ID и требования.

**Порядок**: тесты пишутся до реализации и сначала должны упасть. Проверка (US2) готова раньше записи (US1), поэтому ни одна копия не создаётся без неё. [P] — можно делать параллельно.

## Phase 1: Setup
- [x] T001 Сверить CLAUDE.md, .gitignore и spec.md с конституцией и рабочим деревом (roadmap T001).
- [x] T002 Записать версии, лицензии и проверенные команды в specs/001-gx1-compatibility/research.md. Проверить ToneSmith как инструмент записи и источник адресов параметров (roadmap T002).
- [x] T003 [P] Создать go.mod и cmd/tonepilot/main.go со справкой. Проверить task fmt:check, vet, test и test:race (roadmap T002, FR-006).

## Phase 2: Образцы и контракты
- [x] T004 Вручную: пользователь готовит A, A2 и B по шагам 1–3 quickstart.md в .local/fixtures/. Записать контрольные суммы и описание правки в docs/progress.md (roadmap T003, FR-002).
- [x] T005 Сравнить A/A2 и A/B. Описать в specs/001-gx1-compatibility/research.md наблюдаемую структуру и каждое изменчивое служебное поле с объяснением (roadmap T003, FR-004). Зависит от T004.
- [x] T006 Описать edit-request.schema.json и report.schema.json с примерами в specs/001-gx1-compatibility/contracts/ (roadmap T003, FR-002, FR-004). Зависит от описания структуры в T005.
- [x] T007 Создать синтетические two-patches.tsl и two-patches-edited.tsl в testdata/liveset/ с вымышленными названиями и значениями (roadmap T003, SC-002). Зависит от описания структуры в T005.

## Phase 3: US2 · Отказ при потере данных
- [x] T008 [US2] Написать негативные тесты в internal/patch/validate_test.go, internal/patch/volatile_test.go, internal/adapters/tslfile/reader_test.go и cmd/tonepilot/diff_test.go: потеря неизвестного поля, изменение соседа, перестановка пресетов и блоков, лишняя правка, поле вне списка служебных, повреждённый и пустой файл, неизвестная schema_version. Проверить ненулевой код завершения и отсутствие значений посторонних полей в причине отказа (roadmap T004, R1, FR-003, FR-004, FR-006, SC-002).
- [x] T009 [US2] Реализовать чтение в internal/adapters/tslfile/reader.go (roadmap T004, FR-001, FR-003).
- [x] T010 [US2] Реализовать проверку в internal/patch/validate.go и список служебных полей из research.md в internal/patch/volatile.go. По умолчанию исключений нет (roadmap T004, FR-003, FR-004).
- [x] T011 [US2] Добавить команду diff с флагами --request и --reexport в cmd/tonepilot/diff.go. Сверить её вывод на A/A2 и A/B с research.md (roadmap T004, FR-006).

## Phase 4: US1 · Правка копии
- [x] T012 [US1] Написать тесты в internal/adapters/tslfile/writer_test.go, internal/adapters/tslfile/publish_test.go и cmd/tonepilot/edit_test.go: одна правка на синтетике даёт байт в байт two-patches-edited.tsl, контрольная сумма исходника до и после, исходник изменён во время работы, несовпавшее старое значение, неизвестный параметр, индекс вне диапазона, незнакомые поля обоих пресетов сохранены, занятые пути копии и отчёта, прерванная запись, пометка экспериментальной копии, ненулевой код завершения при отказе (roadmap T004, R1, FR-001, FR-002, FR-004, FR-006, FR-007, FR-009, SC-001, SC-002).
- [x] T013 [US1] Реализовать замену одного значения в исходных байтах в internal/adapters/tslfile/writer.go. Место искать отдельным проходом, без дерева из reader.go. Остальные байты не перекодировать (roadmap T004, FR-002, FR-003).
- [x] T014 [US1] Реализовать публикацию через временный файл с проверкой до публикации и без замены существующего пути в internal/adapters/tslfile/publish.go (roadmap T004, FR-004, FR-007).
- [x] T015 [US1] Добавить команду edit с флагами --source, --request, --out и --report в cmd/tonepilot/edit.go: контрольная сумма, замена, повторное чтение, проверка из T010, отчёт по схеме, публикация, пометка экспериментальной копии (roadmap T004, FR-001, FR-002, FR-004, FR-006, FR-007, FR-009).
- [x] T016 [US1] Создать C из A и проверить A/C, A/A2 и A/B по шагу 4 quickstart.md. Записать результат уровня «реальная копия TSL» в docs/progress.md (roadmap T004, SC-001).
- [x] T017 [US1] Не потребовалась: T016 и T018 успешны, кода нет. Условная, пропускается при успешных T016 и T018. Если адрес параметра не подтвердился в A/B или Tone Studio не принимает копию, выдавать отчёт manual_only с ручной настройкой из internal/patch/manual.go, тест в internal/patch/manual_test.go. Отметить AC-001 как FAIL или BLOCKED и перейти к 002 (roadmap T004, FR-008).

## Phase 5: US3 · Обратный импорт
- [x] T018 [US3] Пользователь импортирует C и экспортирует D по шагу 5 quickstart.md. Проверить C/D командой diff --reexport. Записать AC-001 для уровня Tone Studio, для физического GX-1 указать NOT RUN с причиной (roadmap T005, FR-005, SC-003).

## Phase 6: Завершение
- [x] T019 Проверить изменения по go-code-quality-review, выполнить go fix ./... с просмотром diff, затем task fmt, vet, test и test:race. Обновить docs/progress.md.
- [x] T020 По решению Олега после T018 снять пометку экспериментальной копии для amp.params.gain (FR-009): признак в internal/patch/parameter.go, тесты в internal/patch/parameter_test.go и cmd/tonepilot/edit_test.go, для остальных параметров пометка остаётся.

## Зависимости

- T003 не требует экспорта и устройства.
- Структура .tsl описывается только по наблюдениям. Для T006–T010 и T012–T015 достаточно A и A2, они получены.
- Образец B получен, сравнение A/B подтвердило адрес amp.params.gain (FR-002). Для каждого нового параметра нужен свой такой образец.
- Phase 4 начинается после T010. T018 требует успешного T016, включая A/B.
- T017 выполняется после T016 или T018, если одна из них не пройдена.
- Проверки из T019 обязательны и перед каждым промежуточным коммитом Go-кода.

## Phase 7: Convergence

- [x] T021 Вернуть в cmd/tonepilot/edit_test.go проверку пометки экспериментальной копии для параметра без подтверждённого импорта: тест должен падать, если createCopy не ставит пометку или если она остаётся в отчёте после отказа в публикации per FR-009, T012 (partial)
- [x] T022 Записывать sha256_after в отчёт edit при отказе write_failed до проверки копии, например когда каталога назначения нет, а исходник читается. Добавить в cmd/tonepilot/edit_test.go проверку sha256_after для этого отказа и для отказа по запросу per FR-001, contracts/report.schema.json (partial)
- [x] T023 Согласовать вывод diff с планом: cmd/tonepilot/common.go печатает не больше 20 отличий, а plan.md требует показывать все. Либо снять предел, либо описать его в plan.md. Выбранное поведение закрепить тестом в cmd/tonepilot/diff_test.go per plan: CLI (contradicts)
