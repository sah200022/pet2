# PetProject

Backend-сервис на Go: регистрация и авторизация пользователей (JWT) + CRUD текстовых заметок. PostgreSQL для хранения данных, Redis — под кэш/сессии, всё поднимается в Docker.

## Стек технологий

- **Go** 1.24
- **chi** ([go-chi/chi/v5](https://github.com/go-chi/chi)) — HTTP-роутер
- **JWT** ([golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt)) — авторизация по токенам
- **golang-migrate** — миграции базы данных
- **pgx/v5** — драйвер PostgreSQL
- **go-redis/v9** — клиент Redis
- **golang.org/x/crypto** — хеширование паролей
- **godotenv** — переменные окружения из `.env`
- **Docker / Docker Compose**

## Возможности

- Регистрация и авторизация пользователей (пароли хешируются через bcrypt, выдаётся JWT)
- CRUD для статей: создание, получение списка (с пагинацией), получение по id, удаление (обновление пока не реализовано)
- Кэширование списка статей в Redis с инвалидацией при создании/удалении
- Хранение данных в PostgreSQL (pgx)
- Версионируемые SQL-миграции через golang-migrate, применяются автоматически при старте
- Заготовка под Kafka producer/consumer (пока не реализована — файлы-стабы)
- Полная контейнеризация (app + postgres + redis) через docker-compose

## Структура проекта

```
.
├── cmd/auth                        # точка входа приложения (main.go): сборка зависимостей, роутинг chi
├── internal
│   ├── config                      # загрузка конфигурации из .env
│   ├── database                    # пул соединений с PostgreSQL + запуск миграций
│   ├── cache                       # обёртка над Redis-клиентом
│   ├── middleware                  # JWT-мидлварь, ключи контекста
│   ├── response                    # хелперы для JSON-ответов (успех/ошибка)
│   ├── kafka                       # конфигурация + producer/consumer (заготовка)
│   ├── user
│   │   ├── repository               # работа с таблицей users
│   │   └── service                  # регистрация, логин, генерация JWT
│   └── articles
│       ├── repository               # CRUD по таблице articles
│       ├── cache                     # кэш списка статей в Redis
│       ├── service                   # бизнес-логика статей (использует repo + cache)
│       └── handler                   # HTTP-хендлеры статей
├── migrations                      # SQL-миграции для PostgreSQL
├── Dockerfile
├── docker-compose.yaml
├── Makefile
├── go.mod / go.sum
```

## Быстрый старт

### Вариант 1 — через Docker Compose (рекомендуется)

```bash
git clone https://github.com/sah200022/pet2.git
cd pet2
make services-deploy
```

Поднимутся три контейнера:
- `go_app` — приложение (порт `8081`)
- `postgres_db` — PostgreSQL 15
- `redis` — Redis 7

Остановить:
```bash
make services-undeploy
```

### Вариант 2 — локальный запуск

1. Установить Go 1.24+
2. Создать файл `.env` в корне проекта (пример ниже)
3. Поднять PostgreSQL и Redis (например, через `docker compose up postgres redis`)
4. Применить миграции:
   ```bash
   make migrate-up
   ```
5. Запустить приложение:
   ```bash
   make run
   ```

## Переменные окружения (`.env`)

```env
DB_URL=postgres://postgres:postgres@localhost:5432/petproject?sslmode=disable
REDIS_ADDR=localhost:6379
PORT=8081
JWT_SECRET=your_secret_key
```

## Команды Makefile

| Команда | Описание |
|---|---|
| `make run` | Запуск приложения локально |
| `make build` | Сборка бинарника в `bin/app` |
| `make services-deploy` | Поднять всё через docker compose |
| `make services-undeploy` | Остановить и удалить контейнеры |
| `make migrate-up` | Применить миграции к БД |
| `make migrate-down` | Откатить последнюю миграцию |
| `make migrate-create name=<имя>` | Создать новый файл миграции |

## API

Роуты объявлены в `cmd/auth/main.go` через `chi.Router`. Логирование запросов и recovery от паник включены глобально (`chi/middleware`).

### `/auth`

| Метод и путь | Защищён JWT | Описание |
|---|---|---|
| `POST /auth/register` | нет | Регистрация: email + password, пароль хешируется bcrypt |
| `POST /auth/login` | нет | Логин: email + password → JWT-токен (живёт 15 минут) |
| `GET /auth/me` | да | Возвращает `user_id` текущего пользователя из токена |

### `/articles`

| Метод и путь | Защищён JWT | Описание |
|---|---|---|
| `GET /articles/` | нет | Список статей с пагинацией через query-параметры `page` и `limit` (лимит 1–100, по умолчанию 10); сначала проверяется кэш в Redis |
| `GET /articles/{id}` | нет | Получение статьи по id |
| `POST /articles/create` | да | Создаёт статью (`title`, `text`), автор — текущий пользователь; инвалидирует кэш списка |
| `DELETE /articles/{id}` | да | Удаление статьи по id; инвалидирует кэш списка |

Авторизация передаётся заголовком:
```
Authorization: Bearer <jwt_token>
```

### Пример использования

```bash
# Регистрация
curl -X POST localhost:8081/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'

# Логин — получаем токен
curl -X POST localhost:8081/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'

# Создание статьи
curl -X POST localhost:8081/articles/create \
  -H "Authorization: Bearer <jwt_token>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Заголовок","text":"Текст статьи"}'

# Список статей с пагинацией
curl "localhost:8081/articles/?page=1&limit=10"
```

## Лицензия

MIT (или укажи свою)
