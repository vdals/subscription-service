# subscription-service

REST-сервис для учёта онлайн-подписок пользователей и расчёта суммарной стоимости за период.

## Стек

- Go 1.25, `chi`
- PostgreSQL + `pgx/v5`
- `cleanenv` + `godotenv`, конфиг через env
- `log/slog`
- миграции — SQL-файлы (`golang-migrate`)
- Swagger/OpenAPI — `docs/swagger.yaml`

## Запуск

```bash
docker compose -f deploy/docker-compose.yml up --build
```

Поднимается postgres, прогоняются миграции, стартует приложение на `http://localhost:8080`.

Переменные окружения (положить в `.env` или прокинуть в compose):

```
APP_PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable
LOG_LEVEL=info
```

Swagger UI отдаётся на `http://localhost:8080/docs/`.

## Модель

- `id` — UUID, генерируется БД
- `service_name` — название сервиса
- `price` — стоимость в рублях за месяц, целое число > 0
- `user_id` — UUID пользователя
- `start_date` — месяц начала, формат `MM-YYYY`
- `end_date` — опционально, не раньше `start_date`

В БД даты хранятся как `DATE` с первым числом месяца.

## Эндпоинты

- `POST   /subscriptions`
- `GET    /subscriptions`
- `GET    /subscriptions/{id}`
- `PATCH  /subscriptions/{id}`
- `DELETE /subscriptions/{id}`
- `GET    /subscriptions/total?from=MM-YYYY&to=MM-YYYY&user_id=...&service_name=...`
- `GET    /healthz`

Пример создания:

```bash
curl -X POST http://localhost:8080/subscriptions \
  -H 'Content-Type: application/json' \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

## Расчёт total

Суммируется `price` за каждый месяц, в котором подписка была активна и который попадает в `[from; to]`.
Пример: подписка 400₽ активна с 07-2025 по 09-2025, запрос `from=07-2025&to=08-2025` → total = 800.

## Структура

```
cmd/app                вход в приложение
internal/config        загрузка конфига
internal/logger        настройка slog
internal/middleware    HTTP middleware
internal/handler       HTTP-слой
internal/service       бизнес-логика, валидация
internal/repository    PostgreSQL
internal/dto           DTO запросов/ответов
internal/model         доменные модели
migrations             SQL-миграции
docs                   Swagger
deploy                 Dockerfile + docker-compose
```
