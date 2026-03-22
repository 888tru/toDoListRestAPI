# toDoList

Небольшой HTTP TODO-сервис на Go (gorilla/mux) с хранением задач в памяти.

## Запуск

```bash
go run ./...
```

Сервер слушает `http://localhost:9091`.

## REST API

- `POST /tasks` — создать задачу. JSON: `{"title":"...", "description":"..."}`.
- `GET /tasks` — получить все задачи.
- `GET /tasks?completed=false` — только незавершённые.
- `GET /tasks?completed=true` — только завершённые.
- `GET /tasks/{title}` — получить задачу по заголовку.
- `PATCH /tasks/{title}` — завершить/отменить завершение. JSON: `{"complete":true|false}`.
- `DELETE /tasks/{title}` — удалить задачу.

Успешные ответы для чтения — `application/json`. PATCH/DELETE возвращают `204 No Content`.

## Структура

- `todo/` — доменная логика задач.
- `http/` — DTO, хендлеры и сервер.
- `main.go` — сборка зависимостей и запуск сервера.

## Требования

- Go >= 1.22
- Модуль: `github.com/gorilla/mux`

