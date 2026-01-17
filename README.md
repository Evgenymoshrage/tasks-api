# Tasks API

```text
Полноценный API на Go с испольованнием маршрутов, обработчиков и сериализации данных (JSON). 
Все операции с задачами выполняются через синхронизированное in-memory хранилище (sync.Mutex), что делает доступ безопасным при одновременных запросах.
API использует контекст запроса (context.Context) для обработки отмены или таймаута запроса. 
Если клиент закрыл соединение или превышен таймаут, сервер корректно возвращает JSON-ошибку с кодом `request_cancelled`.
Все HTTP-запросы логируются через middleware. Логи включают метод и URL запроса.
Все ответы сервера, включая ошибки, возвращаются в формате JSON с единым форматом ошибок:
{
  "error": {
    "code": "<код ошибки>",
    "message": "<описание>"
  }
}

```

## Запуск

1. Склонируйте репозиторий и перейдите в папку проекта:

```powershell
git clone <repo-url>
cd Tasks-api
```
2. Инициализируйте модули Go (если ещё не сделали):
```powershell
go mod tidy
```
3. Запустите сервер:
```powershell
go run ./cmd/server
```

## Эндпоинты

```text
| Метод  | URL           | Описание                   | Тело запроса (JSON)                            | Ответ (JSON)                                                                  |
| ------ | ------------- | -------------------------- | ---------------------------------------------- | ----------------------------------------------------------------------------- |
| GET    | `/tasks`      | Получить список всех задач | —                                              | `[ { "id": 1, "title": "Task 1", "done": false, "created_at": "..." }, ... ]` |
| POST   | `/tasks`      | Создать новую задачу       | `{ "title": "Название задачи" }`               | `{ "id": 1, "title": "...", "done": false, "created_at": "..." }`             |
| GET    | `/tasks/{id}` | Получить задачу по ID      | —                                              | `{ "id": 1, "title": "...", "done": false, "created_at": "..." }`             |
| PUT    | `/tasks/{id}` | Обновить задачу по ID      | `{ "title": "Новый заголовок", "done": true }` | `{ "id": 1, "title": "...", "done": true, "created_at": "..." }`              |
| DELETE | `/tasks/{id}` | Удалить задачу по ID       | —                                              | HTTP 204 No Content                                                           |
| GET    | /health       | Проверка статуса сервера  | — | { "status": "ok" } |
```

## Примеры запросов (PowerShell)

1. Получить все задачи.

```powershell
Invoke-RestMethod -Method GET -Uri http://localhost:8080/tasks
```

Ответ:

```json
[]
```

2. Создать задачу.

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8080/tasks -ContentType "application/json" -Body '{"title":"Learn Go"}'
```

Ответ:

```json
{
  "id": 1,
  "title": "Learn Go",
  "done": false,
  "created_at": "2026-01-17T15:40:00+03:00"
}
```

3. Получить задачу по ID.

```powershell
Invoke-RestMethod -Method GET -Uri http://localhost:8080/tasks/1
```

Ответ:

```json
{
  "id": 1,
  "title": "Learn Go",
  "done": false,
  "created_at": "2026-01-17T15:40:00+03:00"
}
```

4. Обновить задачу.

```powershell
Invoke-RestMethod -Method PUT -Uri http://localhost:8080/tasks/1 -ContentType "application/json" -Body '{"title":"Learn Go deeply","done":true}'
```

Ответ:

```json
{
  "id": 1,
  "title": "Learn Go deeply",
  "done": true,
  "created_at": "2026-01-17T15:40:00+03:00"
}
```

5. Удалить задачу.

```powershell
Invoke-RestMethod -Method DELETE -Uri http://localhost:8080/tasks/1
```

Ответ:

```json
HTTP 204 No Content
```

6. Проверка состояния.

```powershell
Invoke-RestMethod -Method GET -Uri http://localhost:8080/health
```

Ответ:

```json
{
  "status": "ok"
}
```

### Примечание

```text
В PowerShell стандартный curl является псевдонимом для Invoke-WebRequest. Чтобы использовать настоящий curl, пишите curl.exe.
```

## Тестирование

Проект содержит юнит-тесты для хендлеров и хранилища.  

### Запуск всех тестов

Чтобы запустить все тесты проекта, используйте команду:

```powershell
go test ./... -v
```
Вывод покажет, какие тесты прошли, а какие нет, с подробной информацией:

```powershell
=== RUN   TestTasksCollectionHandlers
--- PASS: TestTasksCollectionHandlers (0.01s)
=== RUN   TestTaskItemHandlers
--- PASS: TestTaskItemHandlers (0.00s)
=== RUN   TestStorageCRUD
--- PASS: TestStorageCRUD (0.01s)
PASS
ok      example.com/tasks-api/internal/handlers
ok      example.com/tasks-api/internal/storage/memory
?       example.com/tasks-api/cmd/server        [no test files]
```

### п. 7 задания. Проведите ручное тестирование: выполните для каждого эндпоинта по одному корректному и по одному ошибочному сценарию, зафиксируйте команды curl и ответы.

`Запустил сервер и открыл в браузере http://localhost:8080/tasks. Chrome попытался загрузить favicon.ico, но не нашел ее на сервере.`

![Run](1.png)

`Запросил список задач.`

![Tasks](2.png)

`Добавил задачу.`

![Task1](3.png)

`Проверил задачу в браузере.`

![Task2](3.1.png)

`Проверил задачу 1 по ID.`

![Task3](4.png)

`Обновил задачу.`

![Task4](5.png)

`Удалил задачу по номеру.`

![Task5](6.png)

`Проверил, что задача удалена.`

![Task6](7.png)
![Task7](8.png)