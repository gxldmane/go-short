# Link Shortener Service

Сервис для сокращения ссылок, написанный на Go с использованием PostgreSQL и Docker.

## Технологии

- **Go 1.21+** - основной язык разработки
- **PostgreSQL 16** - база данных
- **Docker & Docker Compose** - контейнеризация
- **Gin** - HTTP веб-фреймворк (предполагается)
- **golang-migrate** - миграции базы данных

## Структура проекта

```
link_shortener/
├── build/
│   └── Dockerfile              # Docker образ для приложения
├── cmd/
│   └── main.go                 # Точка входа в приложение
├── internal/
│   ├── app/
│   │   └── app.go              # Инициализация приложения
│   ├── config/
│   │   └── config.go           # Конфигурация
│   ├── db/
│   │   ├── postgres.go         # Подключение к PostgreSQL
│   │   └── migrations/         # SQL миграции
│   ├── logger/
│   │   └── logger.go           # Логирование
│   ├── models/
│   │   └── token/              # Модели токенов/ссылок
│   ├── repository/
│   │   └── token/              # Репозиторий для работы с БД
│   ├── services/
│   │   └── token_service.go    # Бизнес-логика
│   └── transport/
│       └── rest/               # HTTP обработчики
├── docker-compose.yml          # Docker Compose конфигурация
├── go.mod                      # Go модули
├── go.sum                      # Зависимости Go
├── .env                        # Переменные окружения (не в git)
└── .env.example                # Пример переменных окружения
```

## Быстрый старт

### 1. Клонирование репозитория

```bash
git clone <repository-url>
cd link_shortener
```

### 2. Настройка переменных окружения

```bash
cp .env.example .env
# Отредактируйте .env файл под свои нужды
```

### 3. Запуск с Docker Compose

```bash
# Запуск в фоне
docker-compose up -d

# Запуск с логами
docker-compose up

# Пересборка образов
docker-compose up --build
```

### 4. Проверка работы

```bash
# Проверка статуса сервисов
docker-compose ps

# Просмотр логов
docker-compose logs app
docker-compose logs db
```

Сервис будет доступен по адресу: `http://localhost:8080`

## Разработка

### Локальный запуск (без Docker)

1. Запустите PostgreSQL локально
2. Настройте переменные окружения в `.env`
3. Запустите приложение:

```bash
go run cmd/main.go
```

### Работа с миграциями

Миграции выполняются автоматически при запуске приложения.

Файлы миграций находятся в `internal/db/migrations/`:
- `000001_create_tokens_table.up.sql` - создание таблиц
- `000001_create_tokens_table.down.sql` - откат миграций

### Установка зависимостей

```bash
go mod download
go mod tidy
```

## API Endpoints

### Создание короткой ссылки

**POST** `/tokens`

Создает новую короткую ссылку для указанного URL.

**Request Body:**
```json
{
  "url": "https://example.com/very/long/url"
}
```

**Response (200 OK):**
```json
{
  "id": 1,
  "original_url": "https://example.com/very/long/url",
  "short_id": "abc123",
  "short_url": "http://localhost:8080/abc123",
  "created_at": "2024-01-01T12:00:00Z"
}
```

**Error Response (400 Bad Request):**
```json
{
  "text": "url dont valid",
  "time": "2024-01-01T12:00:00Z"
}
```

### Переход по короткой ссылке

**GET** `/{shortId}`

Перенаправляет на оригинальный URL по короткому идентификатору.

**Parameters:**
- `shortId` (path) - короткий идентификатор ссылки

**Response:**
- `302 Found` - перенаправление на оригинальный URL
- `404 Not Found` - ссылка не найдена

**Example:**
```bash
curl -X GET http://localhost:8080/abc123
# Перенаправит на https://example.com/very/long/url
```

### Примеры использования

**Создание короткой ссылки:**
```bash
curl -X POST http://localhost:8080/tokens \
  -H "Content-Type: application/json" \
  -d '{"url": "https://github.com/your-username/link_shortener"}'
```

**Переход по короткой ссылке:**
```bash
curl -L http://localhost:8080/abc123
```

## Конфигурация

Все настройки задаются через переменные окружения:

| Переменная | Описание | По умолчанию |
|------------|----------|--------------|
| `DB_URL` | Строка подключения к PostgreSQL | - |
| `DB_USER` | Пользователь БД | `postgres` |
| `DB_PASSWORD` | Пароль БД | - |
| `DB_NAME` | Имя базы данных | `link_shortener` |
| `DB_HOST` | Хост БД | `localhost` |
| `DB_PORT` | Порт БД | `5432` |
| `SERVER_PORT` | Порт HTTP сервера | `8080` |
| `ENVIRONMENT` | Окружение (dev/prod) | `development` |
| `DOMAIN` | Домен для коротких ссылок | `localhost` |

## Docker

### Сборка образа

```bash
docker build -f build/Dockerfile -t link-shortener .
```

### Запуск контейнера

```bash
docker run -p 8080:8080 --env-file .env link-shortener
```

## Troubleshooting

### Проблемы с подключением к БД

1. Проверьте, что PostgreSQL запущен:
   ```bash
   docker-compose ps db
   ```

2. Проверьте переменные окружения в `.env`

3. Посмотрите логи:
   ```bash
   docker-compose logs db
   docker-compose logs app
   ```

### Очистка данных

```bash
# Остановка и удаление контейнеров
docker-compose down

# Удаление volumes (ВНИМАНИЕ: удалит все данные БД)
docker-compose down -v
```