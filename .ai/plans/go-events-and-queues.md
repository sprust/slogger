# План: события, слушатели и очереди в Go (`servers/receiver`)

## Цель

Заложить в Go-части SLogger (`servers/receiver`) единый механизм для:
- внутрипроцессных доменных событий и слушателей (in-process Domain Events / Listeners);
- асинхронных фоновых задач (Jobs) поверх RabbitMQ с предсказуемыми ретраями, DLQ и graceful shutdown.

Механизм переносит границы и гарантии PHP-диспетчера (`App\Modules\Common\Domain\Services\DispatcherInterface`: `event`, `dispatch`, `report`, `registerJobs`) без скрытой рефлексии, глобальных фасадов и PHP-сериализации объектов.

## Контекст в SLogger

В текущей системе:
- RabbitMQ уже развёрнут в `docker-compose.yml` и обслуживает очереди из `config/sconcur.php` (`default`, `trace-tree`, `traces-clearing`, `slogger`) и WebSocket fanout-шину `sconcur.ws`.
- Прикладные очереди обрабатывают пять основных сценариев: построение и удаление кэша дерева трейсов (`Trace`), отправка уведомлений (`Notification`), очистка трейсов (`Cleaner`) и обновление статистики (`Dashboard`).
- Жизненный цикл фоновых задач в Go уже управляется `servers/receiver/pkg/foundation/app/app.go` (`App.Run` запускает задачи с общим `context.Context` и перехватывает `SIGINT`/`SIGTERM`).
- Go-сущности и полные параметры подчиняются правилам `.ai/skills/go-repositories.md`: приватные поля, конструктор `New<Type>(...) *<Type>`, только публичные геттеры с pointer receiver, передача всех DTO и параметров по указателю.

## Архитектура

```mermaid
flowchart TB
    action["Domain Action (модуль)"]
    dispatcher["pkg/foundation/dispatcher — Dispatcher"]
    bus["pkg/foundation/events — EventBus (in-process)"]
    listener["Module Infrastructure Listener"]
    rmqPub["internal/platform/rabbitmq — Publisher"]
    broker["RabbitMQ (queues + retry + DLQ)"]
    consumer["internal/platform/rabbitmq — Consumer Pool"]
    router["JobRegistry (jobName -> Handler)"]
    job["Module Infrastructure Job Handler"]
    targetAction["Domain Action / UseCase"]

    action -->|"PublishEvent(ctx, event)"| dispatcher
    action -->|"DispatchJob(ctx, job)"| dispatcher
    dispatcher -->|"Publish(ctx, event)"| bus
    bus -->|"Handle(ctx, event)"| listener
    listener -->|"DispatchJob / Action"| dispatcher
    dispatcher -->|"Publish(ctx, envelope)"| rmqPub
    rmqPub -->|"AMQP Publish"| broker
    broker -->|"AMQP Deliver (QoS prefetch)"| consumer
    consumer -->|"Dispatch(ctx, envelope)"| router
    router -->|"Handle(ctx, payload)"| job
    job -->|"Handle(ctx, params)"| targetAction
```

Ключевые границы:
- `Domain` знает только об интерфейсе `Dispatcher` и своих доменных событиях — не импортирует RabbitMQ, AMQP и пакеты других модулей сверх разрешённого графа.
- `Infrastructure/Listeners` — тонкий клей: принимает доменное событие, вызывает локальный Action или отправляет Job через `Dispatcher`.
- `Infrastructure/Jobs` — тонкий адаптер: декодирует JSON payload в типизированные параметры модуля (`parameters.New...`) и вызывает один локальный Action/UseCase.
- Все подписки (listeners) и обработчики задач (jobs) регистрируются один раз на старте приложения (в `cmd/receiver/main.go` или отдельном `cmd/worker/main.go`).

---

## 1. Доменные события и слушатели (`pkg/foundation/events`)

### Контракт событий
- Каждое доменное событие живёт в `internal/modules/<module>/internal/domain/events/` (или в `<module>/events/`, если событие слушают другие модули).
- Событие — иммутабельный DTO: приватные поля, конструктор `New<Event>(...) *<Event>`, только геттеры с pointer receiver, без ссылок на БД, сервисы и `context.Context`.
- Пример: `WatcherTriggeredEvent` хранит скалярные идентификаторы (`watcherId`, `incidentId`, `occurredAt`), а не полную сущность с БД-моделями.

### Типизированная шина `Bus`
- Без `reflect` по именам методов и без рантайм-мутаций подписок:

```go
type Handler[E any] func(ctx context.Context, event E) error

type Bus struct {
    frozen   bool
    handlers map[reflect.Type][]func(ctx context.Context, event any) error
}

func Subscribe[E any](bus *Bus, handler Handler[E])
func Publish[E any](ctx context.Context, bus *Bus, event E) error
```

- `Subscribe` вызывается только на этапе инициализации до `bus.Freeze()`. Попытка подписки после `Freeze()` завершается `panic` (ловит ошибки сборки на старте, а в рантайме `handlers` читается без мьютексов).
- Выполнение синхронное, в порядке регистрации (поведение совпадает с обычными Laravel listeners).
- Запрещено запускать `go listener(event)` внутри шины: бесконтрольные горутины теряют `ctx`, обрываются на `SIGTERM` и роняют процесс при панике. Если реакция должна быть асинхронной — listener вызывает `dispatcher.DispatchJob(ctx, ...)`.
- Каждый вызов listener оборачивается в `recover`, чтобы паника превращалась в `error` и не обрушивала весь процесс.
- Политика ошибок: по умолчанию шина собирает ошибки через `errors.Join` и отдаёт вызывающему коду (или `Dispatcher` логирует их в зависимости от сценария — без скрытого проглатывания).

---

## 2. Единый `Dispatcher` (`pkg/foundation/dispatcher`)

Аналог PHP `Common\Domain\Services\DispatcherInterface`:

```go
type Job interface {
    JobName() string
    QueueName() string
}

type Dispatcher interface {
    PublishEvent(ctx context.Context, event any) error
    DispatchJob(ctx context.Context, job Job, opts ...DispatchOption) error
    Report(ctx context.Context, err error, attrs ...any)
}
```

Правила работы `Dispatcher`:
- Хранит только boot-time реестр допустимых `jobName` и `queueName` (как `registerJobs` и allow-list очередей в `config/sconcur.php`), никогда не хранит состояние запроса или payload.
- Опции `DispatchOption`:
  - `WithDelay(d time.Duration)` — отложенный запуск (через wait-очередь RabbitMQ с TTL);
  - `WithMaxAttempts(n int)` — переопределение лимита попыток для конкретной задачи.
- Неизвестный `jobName` или очередь вне allow-list не отправляются в брокер: `Dispatcher` логирует ошибку напрямую (`job`, `queue`, без payload и без рекурсивного `Report`) и возвращает ошибку.
- Ошибки транспорта RabbitMQ при публикации пробрасываются наверх; `Dispatcher` не делает скрытых ретраев публикации.
- `Report` логирует ошибку со структурированными атрибутами `slog` (без паники на `nil`).

---

## 3. Очереди и воркеры поверх RabbitMQ (`internal/platform/rabbitmq`)

### Выбор библиотеки

| Вариант | Плюсы | Минусы |
|---|---|---|
| `github.com/rabbitmq/amqp091-go` + тонкий пакет `internal/platform/rabbitmq` | Полный контроль над AMQP-топологией, QoS, `x-dead-letter-exchange`, TTL, reconnect; минимум внешних зависимостей; 100% соответствие существующему RabbitMQ SLogger | Reconnect-цикл, retry-маршрутизацию и middleware (~200–300 строк) нужно написать и протестировать один раз самостоятельно |
| `github.com/ThreeDotsLabs/watermill` + `watermill-amqp` | Готовый `Router`, middleware (retry, poison queue, throttle, recoverer), встроенный `gochannel` для тестов | Дополнительный слой абстракций поверх AMQP, жёстче диктует схему exchange/routing и формат сообщений |

Рекомендация для SLogger: начинать с **`github.com/rabbitmq/amqp091-go`** и тонкого `internal/platform/rabbitmq` — аналогично тому, как `internal/platform/clickhouse` и `internal/platform/mongodb` уже изолируют драйверы без тяжёлых фреймворков. При переходе на сложные распределённые саги можно пересмотреть в пользу Watermill, не меняя интерфейс `Dispatcher` и контракты модулей.

### Контракт сообщения (Envelope)

Никакой привязки к структуре классов/пакетов в сериализации — явный версионируемый JSON-конверт:

```json
{
  "id": "0195c1e8-4a8e-7b2f-9d11-2a3c4b5d6e7f",
  "name": "notification.send",
  "version": 1,
  "queue": "default",
  "attempt": 1,
  "max_attempts": 3,
  "created_at": "2026-12-25T12:00:00Z",
  "payload": {}
}
```

- `payload` хранится как `json.RawMessage` и декодируется уже внутри конкретного зарегистрированного хендлера.
- `name` — стабильное строковое имя задачи (`<module>.<action>`, например `trace.build_tree_cache`, `trace.delete_tree_cache`, `notification.send`, `cleaner.clear_traces`, `dashboard.refresh_stats`).
- `version` позволяет безопасно эволюционировать формат payload без простоя при деплое.

### Топология RabbitMQ и ретраи (без poison-pill loop)

На каждую рабочую очередь `<q>` (из конфига, например `default`, `trace-tree`, `traces-clearing`):
1. Основная durable-очередь `<q>` (direct exchange или default exchange).
2. Wait/Retry-очередь `<q>.retry` (или набор ступеней backoff: `10s`, `60s`, `300s`) с аргументами:
   - `x-dead-letter-exchange: ""`
   - `x-dead-letter-routing-key: "<q>"`
   - per-message `Expiration` (TTL в мс) либо queue-level `x-message-ttl`.
   *(Если используется один `<q>.retry` с разным per-message TTL, помнить про head-of-line blocking в RabbitMQ: короткое сообщение за длинным будет ждать, пока длинное не истечёт. Поэтому либо фиксированные ступени `<q>.retry.10s` / `<q>.retry.60s` / `<q>.retry.300s`, либо плагин `rabbitmq_delayed_message_exchange`.)*
3. Dead Letter Queue `<q>.dlq` (durable) — сюда попадают:
   - сообщения, исчерпавшие `max_attempts`;
   - сообщения с `ErrPermanent` (битый JSON, невалидный payload, неизвестный `name`).

Жёсткое правило: **никогда не делать `Nack(requeue=true)` на ошибках бизнес-логики или парсинга.** `requeue=true` допустим только при прерывании воркера во время shutdown, когда обработка не успела завершиться.

### Классификация ошибок в хендлерах
- `dispatcher.Permanent(err)` — невосстановимая ошибка (ошибка валидации, удалённая навсегда сущность, битый JSON) → сообщение сразу публикуется в `<q>.dlq` с причиной в заголовке `x-error` и подтверждается (`Ack`) в основной очереди.
- Любая обычная `error` → считается временной (сеть, БД, внешний API):
  - если `attempt < max_attempts` — публикуется в retry-очередь с `attempt + 1` и backoff-задержкой, затем `Ack` в основной очереди;
  - если `attempt >= max_attempts` — публикуется в `<q>.dlq`, затем `Ack`.
- Важно соблюдать порядок: **сначала успешный publish (с Publisher Confirms) в retry/DLQ, и только потом `Ack` исходного сообщения** — иначе при обрыве связи сообщение потеряется.

### Конкурентность, QoS и Middleware

Для каждого consumer-а на очередь:
- Отдельный AMQP-канал на consumer (AMQP-каналы не потокобезопасны для параллельного чтения/подтверждения).
- Обязательный `channel.Qos(prefetchCount, 0, false)`, где `prefetchCount` задаётся конфигом очереди (например, `prefetchCount = concurrency` для тяжёлых задач вроде `trace-tree` и `2 * concurrency` для лёгких вроде `notification.send`).
- Ограниченный пул горутин (`concurrency` воркеров на очередь), читающих из одного `<-chan amqp.Delivery` (или семафор / `errgroup.SetLimit`).
- Единая цепочка middleware вокруг каждого `JobHandler`:
  1. **Recover** — ловит `panic` в хендлере, логирует стек, переводит в ошибку (чтобы один баг не ронял процесс).
  2. **Timeout** — `context.WithTimeout(ctx, jobTimeout)` для защиты от зависших задач.
  3. **Logging & Metrics** — пишет в `slog` (и в runtime stats) `job_name`, `queue`, `job_id`, `attempt`, `duration_ms`, статус (`ok` / `retry` / `dlq`).
- Reconnect-цикл: при закрытии AMQP-соединения (`NotifyClose`) consumer и publisher переподключаются с экспоненциальным backoff (1s → 30s) до отмены `ctx`.

### Graceful Shutdown и `pkg/foundation/app`

В `servers/receiver/pkg/foundation/app/app.go` сейчас захардкожен `10 * time.Second` в `App.Run`. Для воркеров очередей:
1. Вынести `shutdownTimeout` в параметр `App.RunWithTimeout` (или опцию `App`), чтобы приёмник мог держать 10s, а воркер-процесс — например 30s (согласованно с `stopwaitsecs` в Supervisor/Docker).
2. Порядок остановки `Consumer.Run(ctx)`:
   - при `<-ctx.Done()` вызывается `channel.Cancel(consumerTag, false)` — брокер перестаёт присылать новые сообщения;
   - пул дожидается завершения уже взятых in-flight задач в пределах `shutdownTimeout` (используя `context.WithoutCancel(ctx)` с оставшимся дедлайном для короткого `Ack`);
   - после `wg.Wait()` закрываются AMQP-каналы и соединение.

### Идемпотентность и Transactional Outbox

- RabbitMQ гарантирует доставку **at-least-once**: при падении воркера до `Ack` сообщение придёт повторно. Каждый `JobHandler` обязан быть идемпотентным (проверка текущего состояния в БД, уникальный индекс или upsert).
- Правило для публикаций рядом с MySQL-транзакцией (`conn.WithTx`):
  - **Не публиковать в RabbitMQ внутри открытой MySQL-транзакции** (воркер может получить сообщение до `COMMIT` и не увидеть запись, а откат транзакции оставит в очереди фантомную задачу).
  - Базовый вариант (достаточен для большинства задач SLogger: кэш дерева, статистика, очистка): публикация сразу **после** успешного `conn.WithTx(...)`.
  - Критичный вариант (если потеря события между `COMMIT` и `Publish` недопустима): Transactional Outbox — запись события в таблицу `outbox_messages` в той же `WithTx`, плюс фоновая задача-релейщик, вычитывающая пачки и публикуя в RabbitMQ с пометкой `published_at`. Внедрять Outbox точечно, только когда появится реальное требование exactly-once/zero-loss.

---

## 4. Конфигурация

Добавить в `internal/config/internal/rabbitmqConfig/` (по единой схеме с `mysqlConfig`/`mongodbConfig`):
- `RABBITMQ_HOST` (default `rabbitmq`)
- `RABBITMQ_PORT` (default `5672`)
- `RABBITMQ_USER`
- `RABBITMQ_PASSWORD`
- `RABBITMQ_VHOST` (default `/`)
- `RABBITMQ_PREFETCH` (default `10`, fallback при пустом/невалидном значении)
- `RABBITMQ_DECLARE_TOPOLOGY` (bool, default `false` в рантайме; явная CLI-команда `cmd/queues` или флаг для объявления очередей при деплое, как `make queues-declare` в корневом `makefile`).

Обновить синхронно:
- `servers/receiver/.env.example`
- `servers/receiver/.env.testing` (с guard-проверкой тестового vhost/хоста в `internal/testkit`, когда появятся интеграционные тесты RabbitMQ).

---

## 5. Размещение файлов в `servers/receiver`

```text
servers/receiver/
  cmd/
    receiver/main.go               # существующий приёмник
    worker/main.go                 # (опционально) отдельный entrypoint воркера очередей
    queues/main.go                 # CLI объявления топологии RabbitMQ (очереди + retry + DLQ)
  pkg/foundation/
    events/
      bus.go                       # типизированная in-process шина Subscribe/Publish/Freeze
      bus_test.go
    dispatcher/
      dispatcher.go                # интерфейс Dispatcher, Job, Options, Permanent error
      app_dispatcher.go            # реализация поверх events.Bus + JobPublisher + allow-list
      dispatcher_test.go
  internal/
    config/internal/rabbitmqConfig/
      config.go
      config_test.go
    platform/rabbitmq/
      connection.go                # AMQP connection + reconnect + Publisher Confirms
      topology.go                  # DeclareQueues (основные + retry + DLQ)
      publisher.go                 # Publish(ctx, envelope, delay)
      consumer.go                  # Consumer Pool (QoS, workers, middleware, retry/DLQ, shutdown)
      envelope.go                  # JSON Envelope
      rabbitmq_integration_test.go # //go:build integration на реальном RabbitMQ
    testkit/
      fake_dispatcher.go           # FakeDispatcher (аналог Event::fake + Queue::fake)
    modules/<module>/internal/
      domain/events/               # иммутабельные события (*Event, New... + геттеры)
      infrastructure/listeners/    # синхронные слушатели доменных событий
      infrastructure/jobs/         # хендлеры очередей (decode payload -> Action)
```

---

## 6. Стратегия тестирования

В соответствии с `.ai/skills/go-tests.md`:
1. **Unit-тесты `pkg/foundation/events` и `pkg/foundation/dispatcher`**:
   - порядок вызова нескольких listeners;
   - паника после `Freeze()` при попытке поздней подписки;
   - `recover` при панике в listener;
   - пропуск и логирование неизвестной джобы или очереди вне allow-list;
   - сохранение `WithDelay` и `WithMaxAttempts` при передаче в `Publisher`.
2. **Бизнес-тесты модулей (`internal/testkit/fake_dispatcher.go`)**:
   - `FakeDispatcher` сохраняет опубликованные события и отправленные джобы в памяти (с потокобезопасным мьютексом) и даёт хелперы `Events()`, `Jobs()`, `Reset()`.
   - Domain Actions тестируются на реальных `test-mysql` / `test-mongo` через `testfactory` и `FakeDispatcher`, проверяя, что нужное событие/джоба были отправлены с ожидаемыми полями.
   - Сами `listeners` и `jobs` тестируются прямым вызовом `Handle(ctx, ...)` на тестовой БД без RabbitMQ.
3. **Интеграционный тест транспорта (`internal/platform/rabbitmq/rabbitmq_integration_test.go`, `//go:build integration`)**:
   - объявление временной тестовой очереди/retry/DLQ с уникальным префиксом (`testkit.Unique`);
   - счастливый путь: `Publish` → `Consume` → `Ack`;
   - временная ошибка → попадание в retry → повторная доставка с `attempt=2` → `Ack`;
   - `dispatcher.Permanent(err)` и исчерпание попыток → попадание в `.dlq` с заголовком `x-error`;
   - graceful shutdown: отмена `ctx` дожидается завершения текущей задачи и не теряет сообщения.

---

## 7. Поэтапный план реализации

### Этап 1. In-process события и `Dispatcher` (без RabbitMQ)
- Реализовать `pkg/foundation/events` (`Bus`, `Subscribe`, `Publish`, `Freeze`, `recover`) и unit-тесты.
- Реализовать `pkg/foundation/dispatcher` (`Dispatcher`, `Job`, `Permanent`, allow-list очередей и джоб, `AppDispatcher` с pluggable `JobPublisher`) и unit-тесты.
- Добавить `FakeDispatcher` в `internal/testkit`.
- Критерий готовности: `make check` зелёный, модули могут публиковать и слушать доменные события и тестировать их через `FakeDispatcher`.

### Этап 2. Конфигурация и платформа RabbitMQ
- Добавить `github.com/rabbitmq/amqp091-go` в `servers/receiver/go.mod`.
- Реализовать `internal/config/internal/rabbitmqConfig` и обновить `.env.example` / `.env.testing`.
- Реализовать `internal/platform/rabbitmq` (`Connection` с reconnect, `Envelope`, `DeclareTopology`, `Publisher` с Publisher Confirms).
- Добавить CLI `cmd/queues/main.go` и цель `queues-declare` в `servers/receiver/makefile`.
- Критерий готовности: топология объявляется идемпотентно, публикация подтверждается брокером.

### Этап 3. Consumer Pool, Retry/DLQ и Graceful Shutdown
- Параметризовать `shutdownTimeout` в `pkg/foundation/app`.
- Реализовать `Consumer` в `internal/platform/rabbitmq` (QoS, worker pool, middleware `Recover`/`Timeout`/`Logging`, маршрутизация временных и постоянных ошибок в retry/DLQ, graceful shutdown).
- Написать интеграционные тесты `rabbitmq_integration_test.go` (publish/ack, retry, DLQ, shutdown).
- Критерий готовности: `make check` и `make test-integration` зелёные, нет утечек горутин и зависаний при `SIGTERM`.

### Этап 4. Пилотный перенос одного реального события и одной джобы
- Выбрать первый переносимый сценарий (например, `Notification` send или `Dashboard` refresh statistics), реализовать:
  - доменное событие в `domain/events/`;
  - listener в `infrastructure/listeners/`;
  - job handler в `infrastructure/jobs/`;
  - интеграционные тесты на `test-mysql` + `FakeDispatcher` и сквозной тест с RabbitMQ.
- При необходимости выделить отдельный entrypoint `cmd/worker/main.go` (или подключить consumer как задачу в `App.Run`).

### Этап 5. Документация и правила
- Зафиксировать правила Go-событий, слушателей и очередей в `.ai/skills/` (или расширить `.ai/README.md`).
- При добавлении нового процесса/контейнера или env-переменных — синхронно обновить `README.md`, `README.ru.md` и landing (`frontend/src/components/pages/landing/content/{en,ru}.ts`).
