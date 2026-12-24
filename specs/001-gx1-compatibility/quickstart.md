# Проверка вручную

1. Подключи GX-1 по USB и открой компьютерный BOSS Tone Studio для GX-1. В LIBRARIAN нажми CREATE LIVESET и перетащи два пресета из списка USER в пустое место нового Liveset. Не бросай их на существующие пресеты: программа их заменит.
2. Нажми значок экспорта справа вверху, выбери этот Liveset и средний значок, файл. Левый значок пишет в GX-1, его не нажимай. Сохрани файл и скопируй его в .local/fixtures/A.tsl. Повтори экспорт без правок для .local/fixtures/A2.tsl.
3. На дубликате измени один уже активный параметр первого пресета на один допустимый шаг. Подойдёт простое число, например GAIN усилителя. Тип эффекта не меняй: это сбрасывает весь блок. Запиши название и значения. Экспортируй .local/fixtures/B.tsl. По руководству BOSS изменённый пресет сохраняется кнопкой WRITE только в ячейку GX-1 и необратимо заменяет её содержимое. Поэтому сначала сделай ALL DATA BACKUP в MENU и выбери ненужную ячейку. Этот шаг ещё не проверен.
4. После локальной T015 опиши правку в .local/requests/edit.json по contracts/edit-request.schema.json, создай C и проверь отличия. Ожидания для каждой пары указаны в plan.md, раздел «CLI». Все четыре команды должны завершиться без отказа. При необъяснимых расхождениях останови импорт и сохрани отчёт.

   ```bash
   tonepilot edit --source .local/fixtures/A.tsl --request .local/requests/edit.json --out .local/results/C.tsl --report .local/results/edit.json
   tonepilot diff --request .local/requests/edit.json --base .local/fixtures/A.tsl --candidate .local/results/C.tsl --report .local/results/a-c.json
   tonepilot diff --reexport --base .local/fixtures/A.tsl --candidate .local/fixtures/A2.tsl --report .local/results/a-a2.json
   tonepilot diff --request .local/requests/edit.json --reexport --base .local/fixtures/A.tsl --candidate .local/fixtures/B.tsl --report .local/results/a-b.json
   ```

5. В Tone Studio выбери Import → FILE и открой проверенный C.tsl в отдельной библиотечной копии. Сверь оба пресета, затем экспортируй .local/results/D.tsl и сравни его с C. Отличий вне списка служебных полей быть не должно.

   ```bash
   tonepilot diff --reexport --base .local/results/C.tsl --candidate .local/results/D.tsl --report .local/results/c-d.json
   ```

6. Сохрани результат в docs/progress.md по шаблону из docs/acceptance.md. Для roadmap T005 (локальная T018) перезапись физического GX-1 не нужна, его статус — NOT RUN.

Собрать программу: `go build -o .local/bin/tonepilot ./cmd/tonepilot`, затем вызывать её по этому пути. Команда diff готова, edit появится после T015. Для повторного запуска выбирай новые имена файлов: занятый путь ведёт к отказу.
