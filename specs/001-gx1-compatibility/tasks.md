# Tasks · 001-gx1-compatibility

## Setup
- [ ] T001 Сверить CLAUDE.md, .gitignore и spec.md с конституцией и рабочим деревом (roadmap T001).
- [ ] T002 Записать версии и проверенные команды в specs/001-gx1-compatibility/research.md (roadmap T002).

## US1 · Контрольный образец
- [ ] T003 [US1] Подготовить A/A2/B по quickstart.md, описать контракт в specs/001-gx1-compatibility/contracts/ и сравнение в internal/patch/codec_test.go (roadmap T003).
- [ ] T004 [US1] Реализовать чтение копии и одну эталонную правку в internal/adapters/tonesmith/ на временном пути (roadmap T004).

## US2 · Отказ
- [ ] T005 [US2] Проверить потерю поля, замену соседа и занятый путь в internal/patch/validate_test.go (roadmap T004, R1).
- [ ] T006 [US2] Реализовать независимую проверку в internal/patch/validate.go до выдачи копии и повторить негативные тесты (roadmap T004).

## US3 · Обратный импорт
- [ ] T007 [US3] Проверить C и D в Tone Studio по quickstart.md и записать AC-001 в docs/progress.md (roadmap T005).
