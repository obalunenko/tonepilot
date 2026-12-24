# Проверка вручную

1. Подключи GX-1 по USB и открой компьютерный BOSS Tone Studio для GX-1. В LIBRARIAN нажми CREATE LIVESET и перетащи два пресета из списка USER в пустое место нового Liveset. Не бросай их на существующие пресеты: программа их заменит.
2. Нажми значок экспорта справа вверху, выбери этот Liveset и средний значок, файл. Левый значок пишет в GX-1, его не нажимай. Сохрани файл и скопируй его в .local/fixtures/A.tsl. Повтори экспорт без правок для .local/fixtures/A2.tsl.
3. Получи образец B. Изменённый пресет сохраняется только кнопкой WRITE в ячейку GX-1 и необратимо заменяет её содержимое.

   1. Сделай полную копию: MENU → ALL DATA BACKUP → TO FILE. Рядом кнопка FROM FILE, она записывает данные в прибор.
   2. Выбери ненужную ячейку, которой нет в A, и сохрани её пресет в отдельный Liveset библиотеки.
   3. В EDITOR открой первый пресет и измени одно число на один шаг, например GAIN усилителя. Колесо мыши над ручкой меняет значение на 1. Тип эффекта не меняй: это сбрасывает весь блок. Запиши название и оба значения.
   4. Нажми WRITE → WRITE. Программа предлагает исходную ячейку, поэтому выбери в списке MEMORY ненужную. Имя пресета оставь прежним.
   5. Собери новый Liveset с тем же именем, что у A: сначала изменённый пресет, затем второй из A. Экспортируй его, как в шаге 2, в .local/fixtures/B.tsl.
   6. Верни прежний пресет: выдели его в библиотеке, открой EDITOR, проверь имя в заголовке и запиши через WRITE в ту же ячейку. Левый значок в окне экспорта для этого не подходит: по руководству он пишет в прибор весь Liveset и номер ячейки не спрашивает. Если в заголовке остался другой пресет, выбери в списке USER любую другую ячейку и повтори.

4. Опиши правку в .local/requests/edit.json по contracts/edit-request.schema.json, создай C и проверь отличия. Ожидания для каждой пары указаны в plan.md, раздел «CLI». Все четыре команды должны завершиться без отказа. При необъяснимых расхождениях останови импорт и сохрани отчёт.

   ```bash
   tonepilot edit --source .local/fixtures/A.tsl --request .local/requests/edit.json --out .local/results/C.tsl --report .local/results/edit.json
   tonepilot diff --request .local/requests/edit.json --base .local/fixtures/A.tsl --candidate .local/results/C.tsl --report .local/results/a-c.json
   tonepilot diff --reexport --base .local/fixtures/A.tsl --candidate .local/fixtures/A2.tsl --report .local/results/a-a2.json
   tonepilot diff --request .local/requests/edit.json --reexport --base .local/fixtures/A.tsl --candidate .local/fixtures/B.tsl --report .local/results/a-b.json
   ```

5. Скопируй проверенный C.tsl под именем, которое совпадает с названием Liveset: Tone Studio при импорте берёт название из имени файла. В LIBRARIAN нажми значок импорта и правый значок, файл. Появится отдельный Liveset. Сверь оба пресета в EDITOR, там выделенный в библиотеке пресет открывается через секунду-две. Затем экспортируй .local/results/D.tsl и сравни его с C. Отличий вне списка служебных полей быть не должно.

   ```bash
   tonepilot diff --reexport --base .local/results/C.tsl --candidate .local/results/D.tsl --report .local/results/c-d.json
   ```

6. Сохрани результат в docs/progress.md по шаблону из docs/acceptance.md. Для roadmap T005 (локальная T018) перезапись физического GX-1 не нужна, его статус — NOT RUN.

Собрать программу: `go build -o .local/bin/tonepilot ./cmd/tonepilot`, затем вызывать её по этому пути. Для повторного запуска выбирай новые имена файлов: занятый путь ведёт к отказу.
