# Wallet Service

REST API сервис для управления балансом кошельков. Поддерживает пополнение (DEPOSIT) и списание (WITHDRAW) средств с обработкой конкурентных запросов.

## Стек

- **Go 1.25** — язык приложения
- **PostgreSQL 16** — хранилище данных
- **Fiber v2** — HTTP-фреймворк
- **pgx v5** — драйвер и пул соединений PostgreSQL
- **golang-migrate** — миграции БД
- **zerolog** — структурированное логирование
- **Docker / Docker Compose** — контейнеризация

## Архитектура

Проект построен по принципам чистой архитектуры с разделением на слои:

```
cmd/main.go                   — точка входа, graceful shutdown
internal/
  app/container.go            — DI-контейнер, инициализация зависимостей
  domain/wallet.go            — доменная модель
  handler/                    — HTTP-хендлеры
  service/                    — бизнес-логика
  repository/                 — слой работы с БД
  server/                     — настройка Fiber и роутинг
  infra/
    config/                   — загрузка конфигурации из env
    logger/                   — настройка zerolog
    middleware/                — middleware (request logging)
    migrations/                — запуск миграций
migrations/                   — SQL-файлы миграций
tests/                        — интеграционные тесты
```

## Быстрый запуск

### Через Docker Compose

```bash
cp config.env.example config.env
docker-compose up --build -d
docker-compose logs -f app
```

Сервис будет доступен на `http://localhost:8080`.

## API

### Создать кошелёк

```
POST /api/v1/wallets
```

**Ответ** `201 Created`:
```json
{
  "walletId": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Пополнение / Списание

```
POST /api/v1/wallet
Content-Type: application/json

{
  "walletId": "550e8400-e29b-41d4-a716-446655440000",
  "operationType": "DEPOSIT",
  "amount": 1000
}
```

| Поле            | Тип    | Описание                          |
|-----------------|--------|-----------------------------------|
| `walletId`      | UUID   | Идентификатор кошелька            |
| `operationType` | string | `DEPOSIT` или `WITHDRAW`          |
| `amount`        | int64  | Сумма операции (положительное число) |

**Ответ** `200 OK` при успехе.

**Ошибки:**

| Код | Причина                              |
|-----|--------------------------------------|
| 400 | Невалидный JSON / amount / operationType / insufficient funds |
| 404 | Кошелёк не найден                    |
| 500 | Внутренняя ошибка                    |

### Получить баланс

```
GET /api/v1/wallets/{walletId}
```

**Ответ** `200 OK`:
```json
{
  "walletId": "550e8400-e29b-41d4-a716-446655440000",
  "balance": 1000
}
```

## Конкурентность

Ключевое требование — корректная работа при 1000 RPS на один кошелёк без 50X ошибок.

**Решение:**

- **Атомарные SQL-операции.** DEPOSIT и WITHDRAW выполняются одним `UPDATE` без явных блокировок:
  ```sql
  -- deposit
  UPDATE wallets SET balance = balance + $1 WHERE id = $2;

  -- withdraw
  UPDATE wallets SET balance = balance - $1 WHERE id = $2 AND balance >= $1;
  ```

## Тестирование

### Unit-тесты (сервисный слой + хендлеры)

```bash
go test ./internal/... -v
```

Тесты хендлеров мокают сервисный слой и проверяют HTTP-коды и тела ответов для всех сценариев (успех, невалидный JSON, wallet not found, insufficient funds, internal error и т.д.).

### Интеграционные тесты (репозиторий)

Используют [testcontainers-go] — реальный PostgreSQL в Docker-контейнере. Включают тест конкурентных депозитов (100 горутин).

```bash
go test ./tests/... -v
```

> Требуется работающий Docker для запуска интеграционных тестов.

### Все тесты

```bash
go test ./... -v
```

### Нагрузочное тестирование (k6)

```bash
# Предварительно создать кошелёк и пополнить баланс
# Затем запустить k6
k6 run load.js
```

## Миграции

Миграции запускаются автоматически при старте приложения через `golang-migrate`. SQL-файлы находятся в директории `migrations/`.