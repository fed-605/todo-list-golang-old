# Todo-List API

Todo-list на Go + Postgres.

## Требования
- Go 1.20+
- Postgres
- `migrate`

## Быстрый старт
1. Создайте `.env` на основе `.env.example`.

2. ```bash
   make migrate-up
   ```
3. Запуск:
   ```bash
   make run
   ```
   
## Миграции
```bash
make migrate-up
make migrate-down
make migrate-version
```

## Эндпоинты
- `POST /auth/sign-up`
- `POST /auth/sign-in`
- `GET /api/lists`
- `POST /api/lists`
- `GET /api/lists/:id`
- `PUT /api/lists/:id`
- `DELETE /api/lists/:id`
- `GET /api/lists/:id/items`
- `POST /api/lists/:id/items`
- `GET /api/items/:id`
- `PUT /api/items/:id`
- `DELETE /api/items/:id`
