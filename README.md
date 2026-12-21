# Data Import & Quality — Go REST API
Check that .env.example lists all variables the code reads, with no real secrets

Учебный backend-сервис для приёма данных и контроля их качества.

## Участники группы и роли
- **Никифорович Виктория** — запуск и настройка окружения (Docker Compose, PostgreSQL, pgAdmin), проверка проекта по чек-листу, тестирование API через Swagger UI, ведение Git-репозитория.
- **Карабасова Гулден** — разработка исходного кода проекта и структуры базы данных.
- **Нургазыкызы Лейла** — проверка функциональности ,качества кода , подготовка и оформление презентации для защиты.

## Цель и пользователи
Сервис предназначен для аналитиков, data engineers и операторов данных. Он принимает наборы клиентских записей, проверяет их и показывает качество до дальнейшей обработки.

## Функции
- Регистрация и вход пользователей с выдачей JWT Bearer токена (HS256).
- Создание и CRUD заданий импорта (`import_jobs`).
- Массовый импорт до 1000 JSON-записей.
- CRUD записей (`data_records`).
- Проверка обязательных полей, email, положительности суммы и дубликатов `external_id` внутри пакета.
- Сохранение причин ошибок и статуса каждой записи.
- Сводка количества корректных/ошибочных записей и процента качества.

## Архитектура
`Handler → Service → Repository → PostgreSQL`
- Handler: HTTP, маршруты, DTO, коды ответа.
- Middleware: проверка JWT Bearer токена для защищённых маршрутов `/api/*`.
- Service: бизнес-правила, валидация, регистрация/логин (`internal/auth`).
- Repository: интерфейсы и SQL.
- DI: реализации репозиториев передаются сервису извне.
- БД-запросы принимают `context.Context`.
- DTO отделены от моделей домена.

## Технологии
Go 1.22+, PostgreSQL 16, pgx, JWT (HS256), REST, Swagger/OpenAPI, Postman, Go testing, Docker Compose.

## Обоснование выбора технологий
- **Go:** хорошо подходит для backend- и REST-сервисов — быстрый запуск, встроенный `net/http`, строгая типизация, удобная передача `context.Context` на уровень БД, высокая скорость обработки JSON-пакетов и простая сборка в один бинарник.
- **PostgreSQL:** обеспечивает надёжное реляционное хранение и ссылочную целостность между таблицами `import_jobs` и `data_records` через внешний ключ с каскадным удалением (`ON DELETE CASCADE`), а также хранение пользователей в таблице `users`.

## Запуск (Windows PowerShell)
Требуются Go 1.22+ и Docker Desktop.
```powershell
Copy-Item .env.example .env
docker compose up -d
go mod tidy
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/data_quality?sslmode=disable"
$env:APP_PORT="8080"
$env:JWT_SECRET="my-super-secret-key"
go run ./cmd/api
```
Миграция `migrations/001_init.sql` автоматически выполняется при первом создании контейнера (если порт `5432` уже занят локальным PostgreSQL, в `docker-compose.yml` используется проброс `5433:5432`).
Также примените миграцию `migrations/002_users.sql` к базе `data_quality` (в pgAdmin на порту `5433` или через `psql`).

Проверка: `http://localhost:8080/health`
Swagger UI: `http://localhost:8080/docs`
OpenAPI YAML: `http://localhost:8080/openapi.yaml`

## Аутентификация (JWT Bearer)
Все эндпоинты `/api/*` защищены JWT-токеном (HS256). Публичные маршруты: `/health`, `/docs`, `/openapi.yaml`, `/auth/register`, `/auth/login`.

### Переменные окружения
- `DATABASE_URL` — строка подключения к PostgreSQL (например, `postgres://postgres:postgres@localhost:5433/data_quality?sslmode=disable`)
- `APP_PORT` — порт сервиса (по умолчанию `8080`)
- `JWT_SECRET` — секретный ключ для подписи JWT-токенов

### Как получить токен и работать в Swagger UI
1. Откройте `http://localhost:8080/docs`.
2. Выполните **`POST /auth/register`** с телом:
   ```json
   {
     "email": "admin@example.com",
     "password": "secret123"
   }
   ```
   Первый зарегистрированный пользователь автоматически получает роль `admin`. Для повторного входа используйте **`POST /auth/login`**.
3. Скопируйте поле `token` из ответа.
4. Нажмите **Authorize** вверху Swagger UI, вставьте токен в **`BearerAuth`** (без слова `Bearer `) и подтвердите.

## Авторизация (JWT)
Все маршруты `/api/*` защищены: нужен токен в заголовке
`Authorization: Bearer <token>`.

- `POST /auth/register` — регистрация и получение токена.
  Первый зарегистрированный пользователь получает роль `admin`.
- `POST /auth/login` — вход по email и паролю, получение токена.

Токен — JWT с подписью HS256. Middleware проверяет его до передачи
запроса в Handler. Пароли хранятся только в виде хеша
PBKDF2-HMAC-SHA256. Пользователи находятся в таблице `users`
(миграция `migrations/002_users.sql`).

### Как проверить в Swagger UI
1. Открыть `http://localhost:8080/docs`.
2. Выполнить `/auth/register` или `/auth/login`.
3. Скопировать токен из ответа.
4. Нажать **Authorize** и вставить токен.
5. Выполнять запросы `/api/*`.



## API
| Метод | URL | Назначение | Авторизация |
|---|---|---|---|
| GET | `/health` | Проверка сервиса | Нет |
| POST | `/auth/register` | Регистрация пользователя и выдача JWT | Нет |
| POST | `/auth/login` | Вход и получение JWT | Нет |
| POST | `/api/import` | Массовый импорт и валидация | Bearer JWT |
| GET, POST | `/api/import-jobs` | Список / создание заданий | Bearer JWT |
| GET, PUT, DELETE | `/api/import-jobs/{id}` | CRUD задания | Bearer JWT |
| GET, POST | `/api/import-jobs/{id}/records` | Записи задания | Bearer JWT |
| GET, PUT, DELETE | `/api/records/{id}` | CRUD записи | Bearer JWT |
| GET | `/api/import-jobs/{id}/quality` | Сводка качества | Bearer JWT |

## Пример
`POST http://localhost:8080/api/import` (с заголовком `Authorization: Bearer <token>`)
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
`200` — чтение / успешный вход; `201` + `Location` — создание / регистрация; `204` — изменение/удаление; `400` — неверные данные; `401` — отсутствует/неверный токен или учётные данные; `404` — объект не найден; `409` — пользователь с таким email уже существует; `500` — внутренняя ошибка. Ошибки возвращаются в едином формате `{"error":"..."}`.

## Тесты
```powershell
go test ./...
```
Тесты проверяют подсчёт валидных/невалидных строк, обязательность имени файла, процент качества (`internal/service`), а также хэширование паролей и выпуск/проверку JWT (`internal/auth`). Коллекция Postman находится в `postman/`.

## Ограничения
В текущей версии входной формат — JSON, физическая загрузка CSV/XLSX не реализована. Дубликаты проверяются внутри одного импортируемого пакета. Для production можно добавить multipart CSV/XLSX, очереди, аудит и расширяемые правила качества.

