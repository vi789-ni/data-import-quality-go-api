# Data Import & Quality — Go REST API

Учебный backend-сервис для приёма данных и контроля их качества.

## Участники группы и роли
- **Никифорович Виктория Викторовна** — запуск и настройка окружения (Docker Compose, PostgreSQL, pgAdmin), проверка проекта по чек-листу, тестирование API через Swagger UI, ведение Git-репозитория.
- **Карабасова Гулден** — разработка исходного кода проекта и структуры базы данных.
- **Нургазыкызы Лейла** — подготовка и оформление презентации для защиты.

## Цель и пользователи
Сервис предназначен для аналитиков, data engineers и операторов данных. Он принимает наборы клиентских записей, проверяет их и показывает качество до дальнейшей обработки.

## Функции
- Создание и CRUD заданий импорта (`import_jobs`).
- Массовый импорт до 1000 JSON-записей.
- CRUD записей (`data_records`).
- Проверка обязательных полей, email, положительности суммы и дубликатов `external_id` внутри пакета.
- Сохранение причин ошибок и статуса каждой записи.
- Сводка количества корректных/ошибочных записей и процента качества.

## Архитектура
`Handler → Service → Repository → PostgreSQL`
- Handler: HTTP, маршруты, DTO, коды ответа.
- Service: бизнес-правила и валидация.
- Repository: интерфейсы и SQL.
- DI: реализации репозиториев передаются сервису извне.
- БД-запросы принимают `context.Context`.
- DTO отделены от моделей домена.

## Технологии
Go 1.22+, PostgreSQL 16, pgx, REST, Swagger/OpenAPI, Postman, Go testing, Docker Compose.

## Обоснование выбора технологий
- **Go:** хорошо подходит для backend- и REST-сервисов — быстрый запуск, встроенный `net/http`, строгая типизация, удобная передача `context.Context` на уровень БД, высокая скорость обработки JSON-пакетов и простая сборка в один бинарник.
- **PostgreSQL:** обеспечивает надёжное реляционное хранение и ссылочную целостность между таблицами `import_jobs` и `data_records` через внешний ключ с каскадным удалением (`ON DELETE CASCADE`).

## Запуск (Windows PowerShell)
Требуются Go 1.22+ и Docker Desktop.
```powershell
Copy-Item .env.example .env
docker compose up -d
go mod tidy
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/data_quality?sslmode=disable"
$env:APP_PORT="8080"
go run ./cmd/api
```
Миграция `migrations/001_init.sql` автоматически выполняется при первом создании контейнера (если порт `5432` уже занят локальным PostgreSQL, в `docker-compose.yml` используется проброс `5433:5432`).
Проверка: `http://localhost:8080/health`
Swagger UI: `http://localhost:8080/docs`
OpenAPI YAML: `http://localhost:8080/openapi.yaml`

## API
| Метод | URL | Назначение |
|---|---|---|
| GET | `/health` | Проверка сервиса |
| POST | `/api/import` | Массовый импорт и валидация |
| GET, POST | `/api/import-jobs` | Список / создание заданий |
| GET, PUT, DELETE | `/api/import-jobs/{id}` | CRUD задания |
| GET, POST | `/api/import-jobs/{id}/records` | Записи задания |
| GET, PUT, DELETE | `/api/records/{id}` | CRUD записи |
| GET | `/api/import-jobs/{id}/quality` | Сводка качества |

## Пример
`POST http://localhost:8080/api/import`
```json
{
  "file_name": "customers.csv",
  "records": [
    {"external_id":"C001","customer_name":"Aruzhan","email":"aruzhan@example.com","amount":1500},
    {"external_id":"C002","customer_name":"","email":"wrong-email","amount":-20},
    {"external_id":"C003","customer_name":"Dias","email":"dias@example.com","amount":2500}
  ]
}
```
Ожидаемо: всего 3 записи, корректных 2, ошибочных 1. Ошибочные записи не теряются: они сохраняются со статусом `invalid` и `validation_errors`.

## Коды ответов
`200` — чтение; `201` + `Location` — создание; `204` — изменение/удаление; `400` — неверные данные; `404` — объект не найден; `500` — внутренняя ошибка. Ошибки возвращаются в едином формате `{"error":"..."}`.

## Тесты
```powershell
go test ./...
```
Тесты сервиса проверяют подсчёт валидных/невалидных строк, обязательность имени файла и процент качества. Коллекция Postman находится в `postman/`.

## Сценарий защиты
1. Показать архитектуру и связь таблиц.
2. Открыть Swagger.
3. Выполнить POST `/api/import` с корректной и ошибочной строками.
4. Показать `validation_errors` и `/quality`.
5. Показать GET, PUT, DELETE для двух сущностей.
6. Показать HTTP 400 и 404.

## Ограничения
В текущей версии входной формат — JSON, физическая загрузка CSV/XLSX не реализована. Дубликаты проверяются внутри одного импортируемого пакета. Для production можно добавить multipart CSV/XLSX, очереди, JWT, аудит и расширяемые правила качества.

## Git
Историю нужно создать в собственном репозитории несколькими реальными коммитами:
```powershell
git init
git add .
git commit -m "chore: initialize Go project"
git add .
git commit -m "feat: implement import jobs and records"
git add .
git commit -m "feat: add quality validation and summary"
git add .
git commit -m "test: add service tests and API docs"
```

