# Document Server

REST API сервер для хранения и раздачи электронных документов с кешированием.
### Проект реализует:
регистрацию и аутентификацию пользователей;
загрузку документов через multipart/form-data;
выборочное предоставление доступа (grant-list);
публичные и приватные документы;
получение списка документов с фильтрацией и пагинацией;
получение отдельного документа (файл или JSON);
удаление документов;
завершение сессии по токену;
in-memory кеширование на ristretto;
выборочную инвалидацию кеша при мутациях;
обработку HEAD-запросов без тела ответа;
идемпотентные миграции БД;
graceful shutdown сервера;
multi-stage Docker-сборку;
healthcheck для PostgreSQL;
unit- и integration-тесты.

### Стек
Go 1.26
PostgreSQL 16
net/http (ServeMux с методами, Go 1.22+)
pgx/v5
ristretto/v2
slog
bcrypt
Docker Compose

### Запуск через Docker Compose
Полностью пересоздать локальную БД и кеш:
docker compose down -v
docker compose up --build

### Локальный запуск
export HTTP_PORT=8080
export ADMIN_TOKEN=super-secret-admin-token
export POSTGRES_DSN=postgres://user:password@localhost:5432/docdb?sslmode=disable
export UPLOAD_DIR=./uploads
export CACHE_NUM_COUNTERS=1000000
export CACHE_MAX_COST=100000000
export CACHE_TTL_SEC=300
export LOG_LEVEL=info
go run ./cmd/server

### API
http://localhost:8080

### Регистрация
curl -X POST http://localhost:8080/api/register \
-H 'Content-Type: application/json' \
-d '{"token":"super-secret-admin-token","login":"testuser123","pswd":"Test1234!"}'

### Аутентификация
curl -X POST http://localhost:8080/api/auth \
-d 'login=testuser123&pswd=Test1234!'

### Загрузка документа
curl -X POST http://localhost:8080/api/docs \
-H 'Authorization: Bearer TOKEN' \
-F 'meta={"name":"test.txt","file":true,"public":false,"mime":"text/plain","grant":[]}' \
-F 'file=@test.txt'

### Список документов
curl http://localhost:8080/api/docs \
-H 'Authorization: Bearer TOKEN'

### Список с фильтром
curl 'http://localhost:8080/api/docs?key=name&value=test&limit=10' \
-H 'Authorization: Bearer TOKEN'

### Получение одного документа
curl http://localhost:8080/api/docs/DOC_ID \
-H 'Authorization: Bearer TOKEN'

### HEAD-запрос (только заголовки, без тела)
curl -I http://localhost:8080/api/docs/DOC_ID \
-H 'Authorization: Bearer TOKEN'

### Удаление документа
curl -X DELETE http://localhost:8080/api/docs/DOC_ID \
-H 'Authorization: Bearer TOKEN'

### Завершение сессии
curl -X DELETE http://localhost:8080/api/auth/TOKEN

### Формат ответа
Все методы возвращают единый envelope:
{"error":{"code":400,"text":"bad request"},"response":{},"data":{}}
Поля error, response, data присутствуют только если заполнены.

### HTTP-статусы
200 — всё ок
400 — некорректные параметры
401 — не авторизован
403 — нет прав доступа (включая "не найдено" — для скрытия существования ресурса)
405 — неверный метод
500 — внутренняя ошибка
501 — метод не реализован

### Кеширование
Используется ristretto — высокопроизводительный in-memory кеш.
Стратегия:
списки документов — TTL 5 минут, ключ docs_list:{login}:{key}:{value}:{limit};
отдельные документы — TTL 30 минут, ключ doc:{id};
файлы в памяти не кешируются (экономия RAM);
POST /api/docs инвалидирует кеш списков владельца;
DELETE /api/docs/{id} инвалидирует кеш конкретного документа и списков владельца;
HEAD-запросы отдаются из кеша, как и GET.

### Архитектура
Clean Architecture / Hexagonal:
domain — сущности и бизнес-правила (валидация, CanAccess);
repository — интерфейсы хранилищ (PostgreSQL, FileStorage);
service — бизнес-логика (AuthService, DocumentService);
delivery/http — хендлеры, middleware, роутинг;
config — загрузка переменных окружения;
cache — обёртка над ristretto с выборочной инвалидацией.

### Безопасность
пароли хешируются bcrypt (cost 10);
токены сессий хранятся в памяти (sync.Map);
проверка прав доступа на уровне доменной модели;
SQL-инъекции защищены whitelist колонок и параметризованными запросами;
имена файлов при сохранении заменяются на UUID (защита от path traversal).

### Тесты
Unit-тесты:
go test ./... -v

Тесты с покрытием race detector:
go test -race ./... -v

Проверка линтером:
go vet ./...

Форматирование:
gofmt -w .

### Финальная проверка проекта
Выполни:
gofmt -w .
go mod tidy
go test -race ./... -v
go vet ./...

Проверка сборки:
go build ./cmd/server

Проверка Docker:
docker compose down -v
docker compose up --build

Проверка endpoint-ов:
curl -f -X POST http://localhost:8080/api/register \
-H 'Content-Type: application/json' \
-d '{"token":"super-secret-admin-token","login":"testuser123","pswd":"Test1234!"}'
curl -f -X POST http://localhost:8080/api/auth \
-d 'login=testuser123&pswd=Test1234!'

### Особенности реализации
Идемпотентные миграции — CREATE TABLE IF NOT EXISTS и CREATE INDEX IF NOT EXISTS.
Graceful shutdown — сервер дожидается активных запросов до 10 секунд.
HEAD-запросы — автоматически обрабатываются для GET-роутов (Go 1.22+ ServeMux).
No 404 policy — "не найдено" возвращается как 403 Forbidden (не раскрываем существование ресурса).
Транзакционность — при ошибке сохранения в БД файл автоматически удаляется из хранилища.
Разделение DTO и domain — модели в domain без json-тегов, DTO формируются в delivery/http.