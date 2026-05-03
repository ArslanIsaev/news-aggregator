# News Aggregator API

REST API на Go для агрегации новостей из RSS-лент с JWT-аутентификацией и Swagger-документацией.

![Go](https://img.shields.io/badge/Go-1.23-blue?logo=go)
![Gin](https://img.shields.io/badge/Gin-Framework-green)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-blue?logo=postgresql)
![Docker](https://img.shields.io/badge/Docker-Compose-blue?logo=docker)

## О проекте

Сервис периодически парсит RSS-ленты новостных источников (Lenta.ru, Habr, Vedomosti), сохраняет статьи в PostgreSQL и отдаёт их через REST API с пагинацией и фильтрацией по категориям. Пользователи могут регистрироваться, получать JWT-токен и подписываться на интересующие категории.

## Стек технологий

| Технология | Назначение |
|---|---|
| Go 1.23 | Язык разработки |
| Gin | HTTP-фреймворк |
| GORM | ORM для работы с PostgreSQL |
| PostgreSQL 16 | База данных |
| robfig/cron | Периодический парсинг RSS (каждый час) |
| golang-jwt/jwt | JWT-аутентификация |
| bcrypt | Хэширование паролей |
| swaggo/swag | Генерация Swagger-документации |
| Docker + Compose | Контейнеризация |

## Структура проекта

```
news-aggregator/
├── cmd/
│   └── main.go                      # Точка входа
├── config/
│   └── config.go                    # Конфиг из переменных окружения
├── db/
│   └── migrations/
│       └── 001_init.sql             # SQL-миграции
├── internal/
│   ├── models/
│   │   └── models.go                # Структуры данных
│   ├── repository/                  # Слой работы с БД
│   │   ├── article_repo.go
│   │   ├── subscription_repo.go
│   │   └── user_repo.go
│   ├── service/                     # Бизнес-логика
│   │   ├── article_service.go
│   │   ├── subscription_service.go
│   │   └── auth_service.go
│   ├── handlers/                    # HTTP-хендлеры
│   │   ├── article_handler.go
│   │   ├── subscription_handler.go
│   │   └── auth_handler.go
│   ├── middleware/
│   │   └── jwt_middleware.go        # JWT middleware
│   └── scheduler/
│       └── scheduler.go             # Cron-планировщик
├── docs/                            # Автогенерируемая Swagger-документация
├── Dockerfile
├── docker-compose.yml
├── .env.example
└── go.mod
```

## API Эндпоинты

### Публичные (без токена)

| Метод | URL | Описание |
|---|---|---|
| POST | `/api/v1/auth/register` | Регистрация пользователя |
| POST | `/api/v1/auth/login` | Логин, возвращает JWT-токен |

### Защищённые (требуется `Authorization: Bearer <token>`)

| Метод | URL | Описание |
|---|---|---|
| GET | `/api/v1/articles` | Список статей (пагинация + фильтр по категории) |
| GET | `/api/v1/articles/:id` | Одна статья по ID |
| POST | `/api/v1/subscriptions` | Подписаться на категорию |
| GET | `/api/v1/subscriptions` | Мои подписки |
| DELETE | `/api/v1/subscriptions/:id` | Отписаться |

### Query-параметры для `/articles`

| Параметр | Тип | По умолчанию | Описание |
|---|---|---|---|
| `category` | string | — | Фильтр: `tech`, `news`, `business` |
| `page` | int | 1 | Номер страницы |
| `page_size` | int | 10 | Статей на странице (макс. 100) |

## Запуск через Docker

```bash
# 1. Клонировать репозиторий
git clone https://github.com/ЛОГИН/news-aggregator.git
cd news-aggregator

go install github.com/swaggo/swag/cmd/swag@latest
~/go/bin/swag init -g cmd/main.go

docker compose up --build
```

Сервер: `http://localhost:8080`
Swagger UI: `http://localhost:8080/swagger/index.html`

## Запуск локально

```bash
docker run --name postgres \
  -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=newsdb \
  -p 5432:5432 -d postgres

cp .env.example .env

~/go/bin/swag init -g cmd/main.go

go mod tidy
go run cmd/main.go
```

## Переменные окружения

| Переменная | По умолчанию | Описание |
|---|---|---|
| `DB_HOST` | localhost | Хост PostgreSQL |
| `DB_PORT` | 5432 | Порт PostgreSQL |
| `DB_USER` | postgres | Пользователь БД |
| `DB_PASSWORD` | secret | Пароль БД |
| `DB_NAME` | newsdb | Имя базы данных |
| `SERVER_PORT` | 8080 | Порт приложения |
| `JWT_SECRET` | — | Секретный ключ для JWT |

## Примеры запросов

```bash
# Регистрация
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"123456"}'

# Логин — получить токен
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"123456"}'

# Получить статьи
curl "http://localhost:8080/api/v1/articles?category=tech&page=1&page_size=5" \
  -H "Authorization: Bearer ВАШ_ТОКЕН"

# Подписаться на категорию
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Authorization: Bearer ВАШ_ТОКЕН" \
  -H "Content-Type: application/json" \
  -d '{"category":"tech"}'
```

## Архитектура

Проект построен по трёхслойной архитектуре:

```
Handler (HTTP) → Service (бизнес-логика) → Repository (БД)
```

Каждый слой знает только о слое ниже — это упрощает тестирование и поддержку.

## RSS-источники

| Источник | Категория |
|---|---|
| lenta.ru | news |
| habr.com | tech |
| vedomosti.ru | business |

Парсинг запускается при старте и далее каждый час через cron-планировщик.
