# Link Storage Service (Go)

Сервис для хранения ссылок, получения оригинального URL по короткому коду и сбора статистики переходов.

## Реализовано

- `POST /links` - создание короткой ссылки
- `GET /links/{short_code}` - получение оригинального URL и инкремент `visits`
- `GET /links` - список ссылок с пагинацией (`limit`, `offset`)
- `DELETE /links/{short_code}` - удаление ссылки
- `GET /links/{short_code}/stats` - статистика по ссылке
- SQLite как постоянное хранилище
- In-memory кеш для ускорения чтения
- Конфигурация через переменные окружения
- Архитектурное разделение на слои (`httpapi`, `service`, `repository`, `domain`)

## Быстрый старт

Требования:

- Go 1.22+

1) Установить зависимости:

```bash
go mod tidy
```

2) Запустить сервис:

```bash
go run ./cmd/server
```

По умолчанию сервис стартует на `:8080`, база - `./links.db`.

## Конфигурация (env)

- `SERVER_ADDR` - адрес HTTP сервера (по умолчанию `:8080`)
- `DB_PATH` - путь до SQLite файла (по умолчанию `./links.db`)

Пример:

```bash
export SERVER_ADDR=":8090"
export DB_PATH="./data/links.db"
go run ./cmd/server
```

## Примеры запросов

Создать ссылку:

```bash
curl -X POST http://localhost:8080/links \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/some/very/long/url"}'
```

Получить оригинальный URL (и увеличить visits):

```bash
curl http://localhost:8080/links/abc123
```

Список ссылок:

```bash
curl "http://localhost:8080/links?limit=10&offset=0"
```

Удалить ссылку:

```bash
curl -X DELETE http://localhost:8080/links/abc123
```

Статистика:

```bash
curl http://localhost:8080/links/abc123/stats
```

## Потокобезопасность и производительность

- Кеш реализован через `map + sync.RWMutex`
- Инкремент `visits` выполняется в транзакции БД, что дает корректное поведение при конкурентных запросах
- На чтение ссылки используется кеш, при отсутствии записи кеш прогревается из БД
# goTest
# goTest
