> README пакета передачи TonePilot (редакция 0.3), сохранён при переносе в этот репозиторий 24 декабря 2026.
> Корневой README.md репозитория не изменён. Блок «Новый проект» здесь не выполнять: Git-репозиторий уже существует.
> Относительные ссылки исправлены под каталог docs/, остальной текст без изменений. Расхождения описаны в [журнале](progress.md).

# TonePilot · Spec Kit 1.5.0

Репозиторий и Go-модуль — `github.com/obalunenko/tonepilot`. CLI — `tonepilot`. Первый поддерживаемый процессор по плану — BOSS GX-1.

Редакция 0.3. Это стартовый проект для Claude Code, перенесённый с учётом [fallout-terminal на develop](https://github.com/obalunenko/fallout-terminal/tree/8e8cf315159c2eeba4c2fef5ee3b23e8b3257a91). В архиве нет .git, приложения, аудио и пользовательских пресетов.

## Новый проект

Открой распакованную папку tonepilot. Понадобятся Git, Bash, Go Task (команда task), uv, jq, Perl, Python 3 и Claude Code. Для первой установки нужен доступ к GitHub и Python-пакетам. Выполняй блок только в новом самостоятельном каталоге вне другого Git-репозитория.

```bash
git init -b develop
task speckit:install
task speckit:update:test
export PATH="$PWD/.local/spec-kit/bin:$PATH"
specify version
specify extension list
git status --short
```

Проверь перечень перед фиксацией. Установщик использует локальное окружение .local/spec-kit, загружает три расширения по закреплённым URL и автоматически подтверждает их источники, регистрирует локальное расширение нумерации и нормализует имена команд. Он может обновить файлы интеграции и hooks Claude Code. После установки перезапусти Claude Code. Для нового терминала повтори export PATH из блока выше.

В чистом проекте зафиксируй базовую конфигурацию и вынеси первую спецификацию в её ветку. Следующий блок рассчитан на исходное содержимое архива, без сторонних файлов.

```bash
git add .gitignore README.md CLAUDE.md PROMPTS.md Taskfile.yml .claude .speckit .specify scripts licenses docs
git rm --cached -- .specify/feature.json
git commit -m "chore: bootstrap Spec Kit and GX-1 architecture"
git switch -c 001-gx1-compatibility
git add .specify/feature.json specs/001-gx1-compatibility
git commit -m "docs: specify GX-1 Liveset compatibility"
claude
```

В Claude Code начни с блока 1 из PROMPTS.md. Первая фича уже описана. Не запускай для неё создание нового номера. Если нужно уточнить поведение, обнови существующий путь. Перед следующей фичей включи принятую 001 в develop, чтобы последовательный счётчик видел её каталог.

## Существующий репозиторий

Распакуй рядом с рабочим деревом. Используй промпт 0 из PROMPTS.md и не запускай блок для нового проекта. При занятости 001 сначала согласуй существующие ID через карту переноса. Не заменяй чужие .specify/feature.json или .claude/settings.json.

## Что перенесено

- Из [Taskfile](https://github.com/obalunenko/fallout-terminal/blob/develop/Taskfile.yml) взяты версии Spec Kit 1.5.0, Companion 0.30.0, Brownfield 1.0.0, Bugfix 1.1.0, feature-numbering 1.0.0 и задачи установки, нормализации и проверки обновлений. Сетевой запрос обновлений запускается отдельно через task speckit:update:check.
- Из [CLAUDE.md](https://github.com/obalunenko/fallout-terminal/blob/develop/CLAUDE.md) и [.specify](https://github.com/obalunenko/fallout-terminal/tree/develop/.specify) перенесены Claude skills, Bash-скрипты, конфигурация, Go review и правила работы с develop. Локальный хук перед specify получает приоритет 5. Внешние расширения ставятся отдельно. Их реестр и события должны соответствовать фактической установке.
- [Конституция](../.specify/memory/constitution.md) и шаблоны адаптированы к GX-1. В основе шаблонов spec, plan и tasks — GitHub Spec Kit v1.5.0. Права на перенесённые материалы указаны в licenses/. Специфичные правила Fallout, версии Node и флаги сборки Wails не перенесены.
- [Архитектура](architecture.md), [проверки](acceptance.md), [план и источники](sdd.md), [карта задач](roadmap.md), [журнал](progress.md). Для 001 есть spec, plan, tasks и quickstart. Research и contracts будут заполнены после исследования реальных файлов.
