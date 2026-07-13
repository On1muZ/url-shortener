# URL Shortener
 
Простой и быстрый сервис для сокращения ссылок на Go, с redirect-кэшированием через Redis и хранением данных в PostgreSQL.
 
## Стек
 
- **Go** - основной язык
- **PostgreSQL** - хранение ссылок
- **Redis** - кэш для горячих (часто запрашиваемых) ссылок
- **chi** - HTTP-роутер
- **sqlx** - работа с БД
- **golang-migrate** - миграции схемы БД
- **slog + tint** - структурированное логирование с цветным выводом в dev-режиме
- **Docker / Docker Compose** - запуск окружения
## Возможности
 
- Создание коротких ссылок со случайной генерацией кода (8 символов, `crypto/rand`)
- Редирект по короткому коду
- Кэширование популярных ссылок в Redis (прогрев кэша по количеству обращений)
- Батчинг счётчика кликов - запись в БД раз в 2 секунды, а не на каждый редирект
- Graceful shutdown (корректная остановка по `SIGTERM`/`SIGINT`)
- Валидация исходного URL (только `http`/`https`)
## Быстрый старт
 
Требуется установленный Docker и Docker Compose.
 
```bash
git clone https://github.com/<your-username>/url-shortener.git
cd url-shortener
docker compose up --build
```
 
Сервис поднимется на `http://localhost:8080`, миграции применяются автоматически при старте контейнера `app`.
 
## Переменные окружения
 
| Переменная      | Описание                          | Пример                                                          |
|-----------------|------------------------------------|------------------------------------------------------------------|
| `APP_ENV`       | Окружение (`dev` / `production`)   | `dev`                                                             |
| `HTTP_PORT`     | Порт HTTP-сервера                  | `8080`                                                            |
| `DATABASE_URL`  | Строка подключения к PostgreSQL    | `postgres://user:pass@postgres:5432/shortenerdb?sslmode=disable` |
| `REDIS_ADDR`    | Адрес Redis                        | `redis:6379`                                                     |
 
В `dev`-режиме логи выводятся в цветном текстовом формате, в остальных - в JSON.
 
## API
 
### Создать короткую ссылку
 
```
POST /api/url
Content-Type: application/json
 
{
  "original_url": "https://example.com/some/very/long/path"
}
```
 
Ответ `201 Created`:
 
```json
{
  "id": "b6f1c2e0-...-...",
  "short_code": "aZ3kLp9Q",
  "original_url": "https://example.com/some/very/long/path",
  "clicks": 0,
  "created_at": "2026-07-13T10:00:00Z",
  "expires_at": null
}
```
 
### Перейти по короткой ссылке
 
```
GET /{shortCode}
```
 
Возвращает `302 Found` с редиректом на `original_url`, либо `404 Not Found`, если код не существует.
 
## Структура проекта
 
```
.
├── cmd/shortener        # точка входа
├── internal
│   ├── config           # чтение и валидация конфига из окружения
│   ├── database          # подключение к postgres, раннер миграций
│   ├── domain            # доменные сущности и интерфейсы (URL, репозиторий, кэш)
│   ├── http               # роутер, HTTP-сервер, хендлеры
│   ├── logger             # инициализация slog
│   ├── shortcode          # генерация коротких кодов
│   └── storage
│       ├── postgres       # реализация репозитория поверх sqlx
│       └── redis          # реализация кэша поверх go-redis
└── migrations             # SQL-миграции (golang-migrate)
```
