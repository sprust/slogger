# Чек-лист миграции SLogger на Go

Живой трекер переноса бэкенда SLogger с PHP/Laravel/SConcur на Go в корне репозитория (`cmd/`, `internal/`, `pkg/`, `go.mod`, `go.mk`).
Архитектурный шаблон для новых модулей — [`docs/architecture.md`](../../docs/architecture.md).

Связанные гайды и планы:
- [Правила Go-репозиториев](../skills/go-repositories.md)
- [Гайд по Go-тестам](../skills/go-tests.md)
- [План событий, слушателей и очередей](go-events-and-queues.md)

---

## Этап 0. Фундамент и инфраструктура Go

- [x] Конфигурация `internal/config`: захардкоженные имена таблиц/коллекций, `MYSQL_MAX_CONNECTIONS` через env (default `70`), `HTTP_PORT` (default `28095`), `TRANSPORTER_BATCH_SIZE` (default `5000`).
- [x] SQL-слой на `github.com/go-jet/jet/v2` + генератор `cmd/jetgen` (`make jet-gen`), `table.UseSchema("")` без хардкода имени БД.
- [x] Единый паттерн MySQL-репозиториев (`BuilderMaker` + `Raw*Repository` + `*Repository`), закон иммутабельности и указателей (`New...`, приватные поля, pointer-receiver геттеры, `*[]T`, метод `Delete`).
- [x] Глобальный soft-delete через сгенерированный `table_soft_delete.go` (`mysql.SoftDeletableTable`) и `mysql.ApplyQuery(..., WithDeleted: false)`.
- [x] Интеграционные тесты в стиле Laravel: `.env.testing`, `internal/testkit` с guard против рабочих БД, `testfactory`, `make test-integration` поверх tmpfs (`make test-prepare`).
- [x] Архитектура модулей `internal/modules/<mod>/infra/<transport>` с изоляцией зависимостей между бинарниками (`cmd/receiver` без HTTP/CLI, `cmd/http` без CLI).
- [x] HTTP-фундамент: `cmd/http`, `chi/v5`, `validator/v10`, 3 пакета `pkg/foundation/httpserver` (сервер, MW, `Responder`, `HTTPError`/`ErrorMapper`), `pkg/foundation/httpserver/resource` (`Resource`, `Base`, `Collection`, `Map`, `MapIfNotNil`, `FormatDateTime*`) и `pkg/foundation/httpserver/router` (`Route`/`New`, `EmptyRequest`, `DecodeRequest` по `path`+`json`, `router.JSON`, `router.Response`), плюс `common/infra/http/urlHttpHelper`.
- [x] Docker + Nginx (Strangler Fig): сервис `go-http` в `docker-compose.yml`, сборка всех бинарников в `docker/receiver/Dockerfile` и `makefile`, проксирование перенесённых маршрутов из `docker/nginx/templates/default.conf.template`.
- [x] Временный контракт фронтенда `frontend/src/api-schema/go-admin-api.ts` (подмешивается в `ApiContainer.get()`), чтобы перенесённые роуты сразу удалялись из PHP и `admin-api-openapi-scheme.json`.
- [x] CLI-фундамент: `cmd/console` на `spf13/cobra`, `pkg/foundation/console` (`Prompt`, `PromptSecret` через `x/term`, `WriteTable`), `make console c="..."`.
- [x] Перенос Go-кодовой базы из `servers/receiver/` в корень репозитория (`cmd/`, `internal/`, `pkg/`, `docs/`, `go.mod`, `go.mk`, `LOG_DIR=storage/logs/receiver`, отдельная секция `# Go services` в `.env*`).
- [x] Документация: `.ai/skills/go-repositories.md`, `.ai/skills/go-tests.md`, `.ai/plans/go-events-and-queues.md`, `.ai/README.md`, `.ai/architecture-notes.md`, `docs/architecture.md`.

---

## Этап 1. Базовые модули (`Service`, `Auth`, `User`)

- [x] `Service` HTTP (`/admin-api/services`, `/positions`, `/{id}`) → `service/infra/http`, nginx, `go-admin-api.ts`, удаление PHP HTTP и OpenAPI-схемы.
- [x] `Service` CLI (`service:create`) → `service/infra/console`, удаление `CreateServiceCommand` из PHP.
- [x] `Auth` HTTP (`POST /admin-api/auth/login`, `GET /admin-api/auth/me`, `POST /admin-api/auth/logout`, `AuthMiddleware` с `UserFromContext`/`TokenFromContext` и продлением токена) → `auth/infra/http`, nginx, `go-admin-api.ts`, удаление PHP HTTP.
- [x] `User` HTTP (`GET /admin-api/users`, `POST /admin-api/users`, `PATCH /admin-api/users/{id}`, `bcrypt`, `maskEmail`) → `user/infra/http`, nginx, `go-admin-api.ts`, удаление PHP HTTP.
- [x] `User` CLI (`user:create`, `user:tokens:clear`) → `user/infra/console`, удаление `CreateUserCommand` из PHP.
- [ ] Убрать оставшийся PHP-код `User`/`Auth`/`Service` (`DeleteExpiredUserTokensCommand` — на Этапе 3 после переноса крона; `AuthMiddleware` и read-экшены `Service`/`User` — после переноса всех остальных PHP-модулей).

---

## Этап 2. Простые MySQL и stateless HTTP-модули (без очередей и ClickHouse)

- [x] **`Tools`**:
  - [x] `internal/modules/tools` (`infra/http` → `GET /admin-api/tools/links`, env-конфиг ссылок).
  - [x] Подключение в `cmd/http`, nginx, `go-admin-api.ts`, `make oa-generate`, интеграционный тест, удаление PHP-модуля `Tools`.
- [x] **`Setting`**:
  - [x] `internal/modules/setting`: MySQL-репозитории по таблице `settings` (`RawSettingRepository` + `SettingRepository`), реестр ключей/описаний/env-дефолтов, публичный фасад для чтения настроек другими Go-модулями.
  - [x] `setting/infra/http`: `GET /admin-api/settings`, `PATCH /admin-api/settings/{key}`, `DELETE /admin-api/settings/{key}`.
  - [x] Подключение в `cmd/http`, nginx, `go-admin-api.ts`, `make oa-generate`, интеграционные тесты, удаление PHP HTTP `Setting`.
- [x] **`Mcp` (админка `/admin-api/mcps`)**:
  - [x] `internal/modules/mcp`: MySQL-репозитории по таблице `mcps`, `Create`/`Update`/`Delete`/`RegenerateToken`/чтение настроек.
  - [x] `mcp/infra/http`: `GET/POST /admin-api/mcps`, `GET /admin-api/mcps/settings`, `GET/PATCH/DELETE /admin-api/mcps/{id}`, `PATCH /admin-api/mcps/{id}/token`.
  - [x] Подключение в `cmd/http`, nginx, `go-admin-api.ts`, `make oa-generate`, интеграционные тесты, удаление PHP `McpController` и `McpSettingsController` (сам протокол `/mcp` переносится на Этапе 7).

---

## Этап 3. Планировщик (`cmd/cron`)

- [x] Добавить `github.com/robfig/cron/v3` и обёртку `pkg/foundation/cron` (`WithoutOverlapping`, `recover`, graceful stop внутри `pkg/foundation/app.App.Run`).
- [x] Создать бинарник `cmd/cron/main.go`, добавить `go-cron-build` в `go.mk`, `docker/receiver/Dockerfile`, `makefile` и сервис `go-cron` в `docker-compose.yml`.
- [x] Перенести ежедневную очистку просроченных токенов (`user:tokens:clear`, `0 0 * * *`) в `cmd/cron` (`internal/modules/user/infra/cron`) и удалить `DeleteExpiredUserTokensCommand`, `DeleteExpiredUserTokensAction` + `UserServiceProvider::setSchedule` из PHP.
- [ ] По мере переноса модулей перевести оставшиеся cron-задачи:
  - [ ] `logs:index` (`* * * * *`, withoutOverlapping) — Этап 5.
  - [ ] `logs:clean` (`0 0 * * *`, withoutOverlapping) — Этап 5.
  - [ ] `ClearTracesJob` (`0 * * * *`) — Этап 5.
  - [ ] `RefreshDatabaseStatCacheJob` (`*/5 * * * *`) — Этап 5.

---

## Этап 4. События, слушатели и очереди RabbitMQ

Детальная спецификация — в [`.ai/plans/go-events-and-queues.md`](go-events-and-queues.md).

- [x] `pkg/foundation/events`: типизированная шина `Bus` (`Subscribe`, `Publish`, `PublishAny`, `Register(modules...)`, `Freeze`, `recover`).
- [x] `pkg/foundation/dispatcher`: единый `Dispatcher` (`PublishEvent`, `DispatchJob`, `Report`), `JobSpec[P]` как единая точка правды (`WithVersion`/`WithDelay`/`WithMaxAttempts`/`WithBackoff`/`WithTimeout` + `FixedBackoff`/`ExponentialBackoff`), `JobRegistry` + `JobModule` + `TypedJobHandler`, `ErrorClassifier` (`FailPermanently`/`FailWithRetryAfter`), allow-list очередей и джоб + `internal/testkit/fake_dispatcher.go`.
- [x] `internal/platform/rabbitmq` + `internal/config/internal/rabbitmqConfig`: клиент на `github.com/rabbitmq/amqp091-go`, publisher (Publisher Confirms), topology (main + retry + DLQ), consumer pool (QoS prefetch, reconnect, retry/backoff/`RetryAfter`/DLQ, graceful shutdown через `app.RunWithTimeout`), `test-rabbitmq` и сквозной интеграционный тест.
- [x] Команда `queues:declare` в `cmd/console` (`internal/modules/common/infra/console`).
- [x] Бинарник `cmd/worker/main.go` + сервис `go-worker` в `docker-compose.yml`, сборка `go-worker-build`, конвенция `infra/jobs/<jobName>` + `infra/listeners` (`Event -> Listener -> DispatchJob`) в `docs/architecture.md`.

---

## Этап 5. Операционные модули (`Notification`, `Watcher`, `Logs`, `Cleaner`, `Dashboard`)

- [ ] **`Notification`**:
  - [ ] MySQL-репозитории `notification_channels` (с глобальным soft-delete) и MongoDB-репозиторий deliveries.
  - [ ] Отправщики `Telegram`, `Slack`, `Webhook` + `SendNotificationJob` (`infra/jobs`) + слушатели `EnqueueNotificationsListener` и `DispatchNotificationListener` (`infra/listeners`).
  - [ ] HTTP `/admin-api/notification-channels/*` (index, types, `telegram`/`slack`/`webhook` CRUD, `/{id}/deliveries`, `/{id}/test`, delete), nginx, `go-admin-api.ts`, удаление PHP `Notification`.
- [ ] **`Watcher` (админка, инциденты и события)**:
  - [ ] Расширить существующий Go-модуль `watcher`: CRUD для 7 типов (`buffer-overflow`, `invalid-buffer-grown`, `no-new-traces`, `many-traces`, `slow-traces`, `log-errors`, `receiver-errors`) и мягкое удаление (`Delete`).
  - [ ] MongoDB-репозитории инцидентов и событий инцидентов, публикация `WatcherIncidentChangedEvent` в `Notification`.
  - [ ] HTTP `/admin-api/watchers/*` (index, types, 7 типов CRUD, delete, `/incidents`, `/incidents/stat`, `/incidents/{id}/close`, `/incidents/{id}/events/<type>`), nginx, `go-admin-api.ts`, удаление PHP `Watcher`.
- [ ] **`Logs`**:
  - [ ] Чтение, индексирование и очистка лог-файлов (nginx, receiver, app) + хранилище индекса.
  - [ ] CLI/cron команды `logs:index` и `logs:clean`.
  - [ ] HTTP `POST /admin-api/logs/entries`, `GET /admin-api/logs/files`, `GET /admin-api/logs/files/{id}/download`, `DELETE /admin-api/logs/files/{id}`, nginx, `go-admin-api.ts`, удаление PHP `Logs`.
- [ ] **`Cleaner`**:
  - [ ] Очистка старых трейсов (ClickHouse + MongoDB) с учётом настройки `cleaner.lifetime_hours`, `ClearTracesJob`, CLI `traces-clearing:clear`, hourly в `cmd/cron`.
  - [ ] HTTP `GET /admin-api/trace-cleaner/processes`, nginx, `go-admin-api.ts`, удаление PHP `Cleaner`.
- [ ] **`Dashboard` + `internal/platform/redis`**:
  - [ ] `internal/platform/redis` (кэш и распределённые блокировки).
  - [ ] `RefreshDatabaseStatCacheJob` (`everyFiveMinutes` в `cmd/cron`) + сбор статистики MySQL/MongoDB/ClickHouse.
  - [ ] HTTP `/admin-api/dashboard/database`, `/admin-api/dashboard/trace-metrics/{serviceId}` (и решение по `/admin-api/dashboard/sconcur` при выводе SConcur), nginx, `go-admin-api.ts`, удаление PHP `Dashboard`.

---

## Этап 6. Модуль `Trace` и WebSocket

- [ ] WebSocket-шина в Go (замена `sconcur.ws` + авторизация канала `sl-trace-tree.{rootTraceId}`, маршрут `/app/` и `/broadcasting/auth` в nginx).
- [ ] `Trace` read-слой поверх ClickHouse + MongoDB:
  - [ ] `POST /admin-api/trace-aggregator/traces` и `GET /admin-api/trace-aggregator/traces/{traceId}`.
  - [ ] `POST /admin-api/trace-aggregator/traces-content/{types,tags,statuses}`.
  - [ ] `POST /admin-api/trace-aggregator/trace-metrics`, `GET /admin-api/trace-aggregator/trace-metrics/fields`, `GET /admin-api/trace-aggregator/trace-timestamp-periods`.
  - [ ] `GET/POST/DELETE /admin-api/trace-aggregator/states`.
- [ ] Дерево трейсов (`trace-tree`):
  - [ ] `POST /admin-api/trace-aggregator/traces/tree` (стриминг / chunked response), `/tree/content`, `/tree/children`, `/tree/filter`.
  - [ ] `GET /admin-api/trace-aggregator/traces/tree/processes`, `PATCH /tree/processes/{cancel,delete}`.
  - [ ] Очереди `BuildTraceTreeCacheJob` и `DeleteTraceTreeCacheJob` + события `TraceTreeCache*` + WS-уведомления прогресса.
- [ ] Подключение в nginx, `go-admin-api.ts`, интеграционные тесты, удаление PHP `Trace`.

---

## Этап 7. MCP-сервер (`POST /mcp`)

- [ ] Протокол MCP Streamable HTTP (`2026-07-28`, JSON-RPC: `server/discover`, `tools/list`, `tools/call`, `prompts/list`, `prompts/get`, `resources/mcp/instructions.md`).
- [ ] Middlewares: `McpOriginMiddleware` (`403` на чужой `Origin`) и `McpTokenMiddleware` (проверка активного подключения в `mcps`, обновление `requests_count` и `last_used_at`).
- [ ] Перенос 14 MCP tools: `get_services`, `get_trace_time_range`, `get_trace_facets`, `search_traces`, `get_trace`, `get_trace_data`, `get_trace_data_fields`, `get_trace_tree`, `search_trace_tree`, `aggregate_traces`, `compare_trace_groups`, `get_incidents`, `get_incident_events`, `search_slogger_logs`.
- [ ] Перенос 4 MCP prompts: `explain_trace`, `explain_incident`, `investigate_errors`, `investigate_latency`.
- [ ] Переключение `location = /mcp` в nginx на `go-http`, интеграционные тесты, удаление PHP `Mcp`.

---

## Этап 8. Генерация OpenAPI на Go и полный вывод PHP/Laravel

- [ ] Подключить генерацию OpenAPI-схемы из Go-кода (`storage/api/json-schemes/admin-api-openapi-scheme.json`) и `make oa-generate` поверх Go.
- [ ] Удалить временный `frontend/src/api-schema/go-admin-api.ts`, вернуть импорты в Pinia-сторах на сгенерированный `AdminApi`, проверить `make frontend-npm-build`.
- [ ] Перенести миграции MySQL/MongoDB/ClickHouse в Go (например `goose` / `golang-migrate`) вместо `php artisan migrate`.
- [ ] Удалить оставшийся PHP-код (`AuthMiddleware`, модели, `app/`, `routes/`, `tests/`, `code-analyse/`, `composer.*`), контейнеры `php-fpm` и `workers`, переключить `location /` в nginx полностью на Go.
- [ ] Актуализировать корневые `README.md`, `README.ru.md`, `.ai/README.md`, `makefile` и деплой-таргеты (`deploy-dev`, `deploy-prod`).
