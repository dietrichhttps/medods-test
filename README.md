# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файлы из `migrations/` монтируются в `docker-entrypoint-initdb.d` и применяется только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks` - создание задачи или шаблона
- `GET /api/v1/tasks` - список задач
- `GET /api/v1/tasks/{id}` - получить задачу по ID
- `PUT /api/v1/tasks/{id}` - обновить задачу
- `DELETE /api/v1/tasks/{id}` - удалить задачу
- `GET /api/v1/tasks/templates` - список шаблонов задач
- `GET /api/v1/tasks/generate?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD` - генерация задач из шаблонов

## Периодические задачи (Recurrence)

Система поддерживает создание периодических задач через механизм шаблонов. Шаблон — это задача с настроенными правилами повторения. При генерации из шаблона создаются конкретные задачи на указанный период.

### Типы периодичности

1. **Ежедневные (daily)** — задачи на каждый N-ый день
   ```json
   {
     "type": "daily",
     "interval_days": 2
   }
   ```

2. **Ежемесячные (monthly)** — задачи на определённое число месяца (1-30)
   ```json
   {
     "type": "monthly",
     "day_of_month": 15
   }
   ```

3. **На конкретные даты (specific_dates)** — задачи только на указанные даты
   ```json
   {
     "type": "specific_dates",
     "specific_dates": ["2026-04-01", "2026-05-01", "2026-06-01"]
   }
   ```

4. **Чётные/нечётные дни (even_odd_days)** — задачи только на чётные или нечётные дни месяца
   ```json
   {
     "type": "even_odd_days",
     "odd_even": "even"
   }
   ```

### Пример создания шаблона

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Ежедневный обзвон пациентов",
    "description": "Связаться с пациентами для проверки статуса",
    "is_template": true,
    "recurrence": {
      "type": "daily",
      "interval_days": 1
    }
  }'
```

### Генерация задач

```bash
curl "http://localhost:8080/api/v1/tasks/generate?start_date=2026-04-01&end_date=2026-04-30"
```

## Принятые решения и допущения

1. **Хранение recurrence как JSONB** — выбрано гибкое хранение в JSONB для поддержки разных типов периодичности без изменения схемы БД.

2. **Шаблоны как отдельные сущности** — шаблоны хранятся в той же таблице, но с флагом `is_template=true`. Это упрощает API и позволяет управлять шаблонами как обычными задачами.

3. **Отложенная генерация** — задачи генерируются по запросу, а не автоматически. Это позволяет:
   - Контролировать период генерации
   - Не засорять БД неактуальными задачами
   - Поддерживать гибкость в изменении шаблонов

4. **Ограничения валидации**:
   - Интервал для daily: 1-365 дней
   - День месяца для monthly: 1-30 (для февраля используется 30, как максимальный)
   - specific_dates должны быть в формате YYYY-MM-DD
   - odd_even принимает значения "even" или "odd"

5. **Чётность дня** — определяется по дню месяца (2, 4, 6... для even; 1, 3, 5... для odd).

6. **Архитектура** — используется Clean Architecture с разделением на domain, usecase, repository и transport слои.
