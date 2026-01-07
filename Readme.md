# 🌍 Ядро системы геооповещений

## Backend-сервис на Go, который обеспечивает:

- Проверку местоположения пользователей на попадание в опасные зоны 
- Управление инцидентами (зоны риска) для операторов 
- Асинхронную отправку вебхуков на новостной портал (Django)

## 📦 Технологии

- Язык: Go 1.24+
- Фреймворк: Gin
- База данных: PostgreSQL 15 + PostGIS (геопространственные запросы)
- Кэш / Очередь: Redis
- Миграции: golang-migrate
- Контейнеризация: Docker, Docker Compose 
- Логирование: log/slog (структурированные JSON-логи)


## 🚀 Быстрый старт
1. Клонируйте репозиторий
```bash
git clone https://github.com/Vozhlak/geoalert
cd geoalert
```
2. Запустите систему
```bash
docker-compose up --build
```
> ⚠️ При первом запуске убедитесь, что миграции применены (см. ниже).

Сервис будет доступен на: http://localhost:8080

## 🗃️ Миграции базы данных

Перед первым запуском примените миграции:

**Вариант A: Используя Docker (рекомендуется)**
```bash
# Запустите только БД и Redis
docker-compose up -d postgres redis
```
```bash
# Примените миграции
docker run --rm \
  -v "$(pwd)/migrations:/migrations" \
  --network geoalert_default \
  migrate/migrate \
  -path=/migrations \
  -database "postgresql://geoalert:geoalert@postgres:5432/geoalert?sslmode=disable" up
```

**Вариант B: Локально (если установлен migrate)**
```bash
migrate -path ./migrations -database "postgresql://geoalert:geoalert@localhost:5432/geoalert?sslmode=disable" up
```

> 📌 После этого можно запускать docker-compose up --build

## 🔧 Переменные окружения
Сервис поддерживает .env файл (для локальной разработки) и env-переменные.

Пример .env:
```dotenv
HTTP_ADDR=:8080
DB_HOST=postgres
DB_PORT=5432
DB_USER=geoalert
DB_PASS=geoalert
DB_NAME=geoalert
DB_SSL_MODE=disable
REDIS_ADDR=redis:6379
OPERATOR_API_KEY=dev-secret-key
WEBHOOK_URL=http://webhook-mock/webhook
STATS_TIME_WINDOW_MINUTES=15
```

> В продакшене .env не монтируется — используйте секреты Kubernetes / Docker secrets и др.

## 🧪 Примеры запросов
> можно через `curl` или через `postman` (см. ниже)

**1. Health-check**<br>
Проверка доступности сервиса:
```bash
curl http://localhost:8080/api/v1/system/health
```
**Ответ:**<br>
```json
{"status": "ok","db":true,"redis":true}
```
**2. Создание инцидента (оператор)**
```bash
curl -X POST http://localhost:8080/api/v1/incidents \
  -H "X-API-Key: dev-secret-key" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Зона задымления",
    "description": "Лесной пожар вблизи посёлка",
    "polygon": [
      [37.61, 55.75],
      [37.62, 55.75],
      [37.62, 55.76],
      [37.61, 55.76],
      [37.61, 55.75]
    ]
  }'
```
> ⚠️ Координаты: [долгота, широта]<br>⚠️ Полигон должен быть замкнут (первая = последняя точка)

**3. Проверка координат (мобильное приложение)**
```bash
curl -X POST http://localhost:8080/api/v1/location/check \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "123e4567-e89b-12d3-a456-426614174000",
    "lat": 55.755,
    "lon": 37.615
  }'
```
Ответ (если точка в зоне):
```json
{
  "incidents": [
    {
      "id": "...",
      "title": "Зона задымления",
      "description": "Лесной пожар вблизи посёлка",
      "polygon": [[37.61,55.75],...]
    }
  ]
}
```
> ✅ Если найдены инциденты — в фоне отправляется вебхук на WEBHOOK_URL

**4. Получение статистики**<br>
Уникальные пользователи за последние 15 минут:
```bash
curl http://localhost:8080/api/v1/incidents/stats?window=15
```

```json
{"user_count": 3}
```

**5. Управление инцидентами**
- **Список (с пагинацией):**
   ```bash
   curl http://localhost:8080/api/v1/incidents?page=1&limit=10 -H "X-API-Key: dev-secret-key"
   ```
- **Получить по ID:**
    ```bash
    curl http://localhost:8080/api/v1/incidents/{id} -H "X-API-Key: dev-secret-key"
    ```
- **Обновить:**
    ```bash
    curl -X PUT http://localhost:8080/api/v1/incidents/{id} \
    -H "X-API-Key: dev-secret-key" \
    -d '{"title": "Новое название"}'
    ```
- **Деактивировать (не удаление!):**
    ```bash
    curl -X DELETE http://localhost:8080/api/v1/incidents/{id} -H "X-API-Key: dev-secret-key"
    ```
    → Возвращает `204 No Content`

## 📦 Postman Collection
Для удобной ручной проверки API предоставлена коллекция `GeoAlert API.postman_collection.json`.
### 📥 Импорт коллекции
1. Откройте Postman
2. Нажмите Import → Upload Files
3. Выберите файл: `GeoAlert API.postman_collection.json`

### ⚙️ Настройка
1. После импорта откройте коллекцию GeoAlert API
2. Нажмите на три точки → Edit → вкладка Variables
3. Убедитесь, что переменные настроены:
    - `base_url`: адрес вашего сервера (по умолчанию `http://localhost:8080`)
    - `incident_id`: оставьте пустым (заполняется вручную после создания инцидента)

### ▶️ Порядок выполнения
1. Выполните **Health Check** — убедитесь, что сервис работает
2. Выполните **Create Incident** — скопируйте `id` из ответа
3. Обновите переменную `incident_id` в настройках коллекции
4. Выполняйте остальные запросы в порядке списка

## 🌐 Тестирование вебхуков через ngrok (ограничения и настройка)
> ⚠️ **Важно для пользователей из России и других санкционных регионов:**<br>
Согласно <a href="https://ngrok.com/docs/errors/err_ngrok_9040">официальной политике ngrok</a>,<br>
**ngrok не доступен** для IP-адресов, зарегистрированных в странах, находящихся под санкциями США (включая РФ).<br>
При запуске вы получите ошибку:<br>
```text ERR_NGROK_9040: We do not allow agents to connect from your IP address```<br>
**Обход невозможен** — ngrok не предоставляет исключения.

### 🔧 Если ngrok доступен (вне санкционных регионов)
Вы можете использовать ngrok для интеграции с внешним порталом (например, локальным Django).

1. Запустите ngrok на порту 9090
    ```bash
    ngrok http 9090
    ```
   Скопируйте HTTPS-адрес, например:
   `https://abcd-123-45-67-89.ngrok.io`

2. Запустите локальный HTTP-сервер для приёма вебхуков
3. Настройте `WEBHOOK_URL`
   - Удалите или закомментируйте `webhook-mock` в `docker-compose.yml`
   - Укажите ваш ngrok-URL через `.env`:
    ```dotenv
     WEBHOOK_URL=https://abcd-123-45-67-89.ngrok.io/webhook
     ```
    Или при запуске:
     ```bash
    WEBHOOK_URL=https://abcd-123-45-67-89.ngrok.io/webhook docker-compose up --build
     ```
4. Протестируйте

### 🔁 Альтернативные туннельные сервисы
Если `ngrok` недоступен, вы можете использовать аналогичные инструменты, которые предоставляют публичный URL для локального сервер (поищите на просторах интернета)
> 💡 Настройка идентична ngrok:<br>
— Запустите туннель → получите публичный URL<br>
— Укажите его в WEBHOOK_URL (через .env или переменную окружения)<br>
— Убедитесь, что локальный HTTP-сервер слушает указанный порт (например, 9090)<br>
— Отключите webhook-mock в docker-compose.yml, если используете внешний URL<br>


## 🐳 Альтернатива без ngrok (работает везде, включая РФ)
Используйте встроенный `webhook-mock`:
1. Убедитесь, что в docker-compose.yml есть:
    ```yaml
    services:
      webhook-mock:
        image: kennethreitz/httpbin
        expose:
          - "80"
      geoalert:
        environment:
          - WEBHOOK_URL=http://webhook-mock/webhook
    ```
2. Запустите:
    ```bash
    docker-compose up --build
    ```
3. Проверьте вебхуки:
    ```bash
    docker-compose logs webhook-mock
   ```
> ✅ Этот способ работает везде, не требует интернета и публичных URL.

## 📬 Интеграция с порталом

Портал (Django) должен обрабатывать POST-запросы на эндпоинт вида:
```http request
POST /api/webhooks/geoalert/
Content-Type: application/json
```
**Тело запроса:**
```json
{
  "event": "location_check_with_alert",
  "user_id": "uuid",
  "lat": 55.75,
  "lon": 37.61,
  "matched_incident_ids": ["id1", "id2"],
  "timestamp": "2026-01-03T10:00:00Z"
}
```
> Сервис не ждёт ответа от портала — отправка полностью асинхронна.

## 🧪 Тестирование
Проект включает `полное покрытие тестами` на всех уровнях: unit-тесты, интеграционные тесты и тесты обработчиков.

### 📋 Требования
- Запущенная тестовая база данных PostgreSQL
- Запущенный тестовый Redis
- Применённые миграции

### ▶️ Запуск тестов
> Все команды для запуска тестирования находятся в Makefile

| команда                | Описание                          |
|------------------------|-----------------------------------|
| `make test-db-up`      | Запуск тестовой БД                |
| `make test-redis-up`   | Запуск тестового Redis            |
| `make test-migrate`    | Применение миграций к тестовой БД |
| `make test-repository` | Тесты репозиториев (БД)           |
| `make test-worker`     | Тесты worker'а (Redis + HTTP)     |
| `make test-all`        | Полный прогон всех тестов         |

### 🔧 Тестовая инфраструктура
- База данных: запускается на localhost:5433
- Redis: запускается на localhost:6380
- Утилиты: общий пакет testutil для подключения к тестовым зависимостям
- Моки: автоматически генерируемые моки для изолированного тестирования

## 🙋‍♂️ Вопросы?
Если что-то не работает:
1. Проверьте логи: `docker-compose logs geoalert`
2. Убедитесь, что **миграции применены**
3. Проверьте, что **инцидент активен и точка внутри полигона**