# Архитектура Go-сервиса SLogger

Схематическое описание архитектуры и руководство по добавлению новых модулей, транспортов и бинарников.

Связанные гайды:
- [Правила Go-репозиториев](../.ai/skills/go-repositories.md)
- [Гайд по Go-тестам](../.ai/skills/go-tests.md)
- [План событий, слушателей и очередей](../.ai/plans/go-events-and-queues.md)

---

## 1. Многобинарная модель (`cmd/*`)

Один Go-модуль собирается в несколько независимых бинарников. Каждый бинарник — отдельная точка композиции, которая импортирует только нужные ему адаптеры `infra/<transport>` и не тянет зависимости других транспортов.

```mermaid
flowchart TD
    daemon["cmd/receiver (TCP / фоновые задачи)"] -->|"только init.go"| facade["modules/{mod}"]
    http["cmd/http (HTTP API)"] -->|"infra/http"| infraHttp["modules/{mod}/infra/http"]
    cli["cmd/console (CLI)"] -->|"infra/console"| infraCli["modules/{mod}/infra/console"]
    cron["cmd/cron (планировщик)"] -->|"infra/cron"| infraCron["modules/{mod}/infra/cron"]
    worker["cmd/worker (очереди RabbitMQ)"] -->|"infra/jobs, infra/listeners"| infraAsync["modules/{mod}/infra/{jobs,listeners}"]

    facade --> domain["modules/{mod}/internal/domain"]
    infraHttp --> domain
    infraCli --> domain
    infraCron --> domain
    infraAsync --> domain
    domain --> platform["internal/platform/{mysql,mongodb,clickhouse,rabbitmq}"]
```

Правило изоляции бинарников:
- корень модуля `<mod>/init.go` **никогда** не импортирует транспортные пакеты (`chi`, `validator`, `httpserver`, `cobra`, `term`, `cron` и т.д.);
- бинарник `cmd/<binary>` подключает только свой транспорт (`cmd/http` → `infra/http`, `cmd/console` → `infra/console`, `cmd/cron` → `infra/cron`, `cmd/worker` → `infra/jobs` + `infra/listeners`, `cmd/receiver` → только `init.go`).

---

## 2. Слои и разрешённые зависимости

```mermaid
flowchart TD
    cmd["cmd/* — точки входа, сигналы, закрытие пулов"]
    infra["internal/modules/{mod}/infra/{transport} — адаптеры доставки"]
    facade["internal/modules/{mod}/init.go + entities/ — публичный фасад модуля"]
    usecase["internal/domain/usecases — оркестрация сценария"]
    action["internal/domain/actions + services — бизнес-логика"]
    repo["internal/repository — адаптеры хранилищ"]
    platform["internal/platform/* — пулы соединений и Jet-таблицы"]
    foundation["pkg/foundation/* — app, httpserver, console, errs, logging"]
    config["internal/config — env-конфиг и имена хранилищ"]

    cmd --> infra
    cmd --> facade
    cmd --> foundation
    cmd --> platform
    infra --> usecase
    infra --> action
    infra --> foundation
    facade --> action
    usecase --> action
    action --> repo
    action --> facade
    repo --> platform
    platform --> config
```

| Слой | Разрешено | Запрещено |
|---|---|---|
| `cmd/*` | Загрузка `.env`, `SIGINT`/`SIGTERM`, сборка модулей, запуск сервера/CLI, `Close()` пулов | Бизнес-логика, прямые SQL/BSON-запросы |
| `infra/<transport>` | Парсинг/валидация входа, вызов одного локального `UseCase`/`Action`, сериализация ответа, маппинг ошибок | Прямые вызовы репозиториев, бизнес-ветвления, вызовы `os.Exit` |
| `init.go` + `entities/` | Публичный контракт модуля для других модулей | Импорт HTTP/CLI/queue-фреймворков |
| `domain/usecases` | Оркестрация локальных `Actions`/`Services` и разрешённых чужих фасадов (`<other>/init.go`) | Прямое обращение к репозиториям, вызов других `UseCase` |
| `domain/actions`, `services` | Бизнес-операции над локальными репозиториями и коллекторами; `New(...)` + `Get()` | Транспортные типы (`http.Request`, `*cobra.Command`), БД-драйверы |
| `repository` | SQL/BSON/HTTP-запросы, транзакции (`conn.WithTx`), маппинг моделей БД в `objects.*` | Внедрение другого репозитория, утечка типов `gen/model` или драйвера наружу |
| `pkg/foundation/*` | Переиспользуемые технические примитивы без знания о домене | Импорт `internal/*` |

---

## 3. Шаблон бизнес-модуля

Неиспользуемые директории создавать не нужно.

```text
internal/modules/<module>/
├── init.go                      # Публичный фасад для других модулей (Init, NewWithConnection)
├── entities/                    # Публичные иммутабельные DTO (только если нужны снаружи модуля)
├── testfactory/                 # Выносится в корень модуля только если нужен тестам cmd/* или других модулей
├── infra/                       # Транспортные адаптеры (видят <module>/internal/* по правилам Go internal)
│   ├── http/
│   │   ├── init.go              # Init() / NewWithConnection(conn) -> *Handler
│   │   ├── handler.go           # Mount(r chi.Router) + HTTP-методы
│   │   ├── requests.go          # Структуры запросов с тегами validator/v10
│   │   ├── resources.go         # JSON-ресурсы ответа
│   │   └── error_mapper.go      # Перевод доменных ошибок в HTTP-статусы
│   ├── console/
│   │   ├── init.go              # Init() / NewWithConnection(conn) -> *Commands, Register(root)
│   │   └── <command>.go         # Одна команда = один файл (флаги + интерактивный fallback)
│   ├── cron/
│   │   ├── init.go              # Init() / NewWithConnection(conn) -> *Schedules, Tasks() []*cron.Task
│   │   └── <task>.go            # Одна периодическая задача = один файл
│   ├── listeners/
│   │   ├── init.go              # Init() -> *Listeners, Register(bus *events.Bus)
│   │   └── <listener>.go        # Синхронный слушатель события (единственное место для DispatchJob)
│   └── jobs/
│       ├── init.go              # Init() -> *Jobs, Jobs() []*dispatcher.JobDefinition
│       ├── <jobName>/
│       │   └── job.go           # JobSpec[Payload] + конструктор New<Job>(...)
│       ├── <job>.go             # Приватный обработчик джобы (1 джоба = 1 файл)
│       └── error_classifier.go  # (опционально) перевод доменных ошибок в FailPermanently / FailWithRetryAfter
└── internal/                    # Приватная часть модуля (изолирована компилятором Go)
    ├── deps/
    │   └── deps.go              # Get() / New(conn) — сборка репозиториев и коллекторов модуля
    ├── errors/
    │   └── errors.go            # Типизированный интерфейс Error с GetInternalError() без Unwrap()
    ├── objects/
    │   └── raw_<entity>.go      # Внутренние иммутабельные DTO (Raw*, Detail*, ...)
    ├── parameters/
    │   ├── find_<entity>_params.go
    │   ├── create_<entity>_params.go
    │   └── update_<entity>_params.go
    ├── repository/              # Либо repository/<entity>_repository/ при нескольких сущностях
    │   ├── builder_maker.go     # Приватный <entity>BuilderMaker с одним методом make(...)
    │   ├── raw_repository.go    # Read-side: FindOne, FindMany, Count
    │   └── repository.go        # Write-side: Exists, Create -> int, Update*, Delete
    ├── domain/
    │   ├── actions/
    │   │   ├── queries/         # <actionName>/action.go
    │   │   └── mutations/       # <actionName>/action.go
    │   ├── events/              # Иммутабельные доменные события (или <mod>/events/ для межмодульных)
    │   ├── services/            # Доменные сервисы и stateful-коллекторы
    │   └── usecases/            # <useCaseName>/usecase.go
    └── testfactory/             # Модульные фабрики для интеграционных тестов
```

---

## 4. Типовые потоки

### HTTP-запрос (`infra/http`)

```mermaid
flowchart TD
    req["HTTP Request"] <--> mw["Global MW: Recoverer -> AccessLog -> CORS"]
    mw <--> auth["Auth MW (для защищённых групп)"]
    auth <--> rt["router.Route / router.New (chi + DecodeRequest)"]
    rt <-->|"ctx, *Req / Res, error"| handler["{mod}/infra/http Handler"]
    handler <--> uc["{mod}/internal/domain/usecases"]
    uc <--> act["{mod}/internal/domain/actions"]
    act <--> repo["{mod}/internal/repository"]
    repo <--> db["internal/platform/*"]
```

#### Структура HTTP-фундамента (`pkg/foundation/httpserver/*`)

HTTP-фундамент разделён на 3 сфокусированных пакета со строгими зависимостями:

```mermaid
flowchart TD
    router["pkg/foundation/httpserver/router (chi + validator/v10)"] --> httpserver["pkg/foundation/httpserver (net/http)"]
    router --> resource["pkg/foundation/httpserver/resource (stdlib only)"]
    httpserver --> resource
```

| Пакет | Назначение | Зависимости |
|---|---|---|
| `pkg/foundation/httpserver` | Сервер (`Server`, `New`, `Run`), глобальные MW (`Recoverer`, `AccessLog`, `CORS`), `Responder` (`OK`, `Created`, `Data`, `Empty`, `NoContent`, `Write`), `HandlerFunc`/`Handle`, ошибки (`HTTPError`, `ErrorResponse`, `ErrorMapper`, `SetGlobalErrorMappers`, `WriteMappedError`) | Только stdlib + `resource` (без `chi`/`validator`) |
| `pkg/foundation/httpserver/resource` | Контракт JSON-ресурсов: `Resource`, `Base`, `Collection[R]`, `NewCollection`, `Map`, `MapIfNotNil`, форматтеры дат (`FormatDateTime`, `FormatNullableDateTime`, `FormatDateTimeMicro`) | Только stdlib |
| `pkg/foundation/httpserver/router` | Роутер поверх `chi` (`Router`, `New`, `Route` с `Get`/`Post`/`Put`/`Patch`/`Delete`), `EmptyRequest`, `DecodeRequest` (`path` + `json` + `validator/v10`) и 2 адаптера: `router.JSON` и `router.Response` | `chi/v5`, `validator/v10`, `httpserver`, `resource` |

#### Контракт запросов (`infra/http/requests.go`)

- Вход ручки описывается структурой, которая объединяет URL-параметры (`path:"<name>" json:"-"`) и поля JSON-тела (`json:"..." validate:"..."`).
- Для ручек без параметров используется `router.EmptyRequest` (тело не читается, валидатор не запускается).
- Порядок декодирования в `router.DecodeRequest`:
  1. JSON-тело (только если у структуры есть экспортируемые JSON-поля; ограничено `MaxBodyBytes = 1 MiB` → `413`; невалидный JSON → `422`).
  2. `path:"<name>"` из `chi.URLParam` (выполняется **после** JSON, поэтому тело не может перезаписать URL-параметр). Поддерживаются `encoding.TextUnmarshaler` (для enum-типов), `string`, `int`, `int64`. Невалидный `path`-параметр всегда возвращает `404 Not Found`.
  3. Валидация через `validator/v10` (ошибки возвращаются как `422` в формате `{"message": "...", "errors": {"field": ["..."]}}`).

```go
type entityIdRequest struct {
	Id int `path:"id" json:"-"`
}

type updateEntityRequest struct {
	Id      int    `path:"id" json:"-"`
	Name    string `json:"name" validate:"required,min=1,max=255"`
	Enabled *bool  `json:"enabled" validate:"required"`
}
```

Для URL-ограничений в `Mount` используются хелперы `internal/modules/common/infra/http/urlHttpHelper`:
- `urlHttpHelper.IntPath("id")` → `/{id:[1-9][0-9]*}`;
- `urlHttpHelper.EnumPath("key", allKeys)` → `/{key:val1|val2}`.

#### Контракт ресурсов (`infra/http/resources.go`)

- Каждый JSON-ресурс — экспортируемая структура со встроенным `resource.Base` и экспортируемыми полями с `json`-тегами.
- `resource.Base` реализует `resource.Resource` на pointer receiver `(*Base) isHTTPResource()` — это на уровне компилятора запрещает передавать ресурсы по значению и не даёт случайно сериализовать доменные DTO (`objects.*`, `entities.*`) или модели БД.
- Конструктор всегда имеет вид `New<Entity>Resource(item *objects.Raw<Entity>) *<Entity>Resource`.
- Коллекции маппятся через `resource.Map(items, New<Entity>Resource)` → `*resource.Collection[*<Entity>Resource]` (гарантирует JSON `[]`, а не `null`, как в корне `{"data": []}`, так и во вложенных полях).
- Опциональные вложенные ресурсы маппятся через `resource.MapIfNotNil(item, New<Sub>Resource)`.
- Даты форматируются через `resource.FormatDateTime` (`2006-01-02 15:04:05` UTC), `resource.FormatNullableDateTime` (`*string`) и `resource.FormatDateTimeMicro`.

```go
type EntityResource struct {
	resource.Base

	Id        int     `json:"id"`
	Name      string  `json:"name"`
	UpdatedAt *string `json:"updated_at"`
}

func NewEntityResource(item *objects.RawEntity) *EntityResource {
	return &EntityResource{
		Id:        item.Id(),
		Name:      item.Name(),
		UpdatedAt: resource.FormatNullableDateTime(item.UpdatedAt()),
	}
}
```

#### Контракт хендлеров и маршрутизации (`infra/http/handler.go`)

- Все методы хендлера имеют единую сигнатуру `func (h *Handler) Action(ctx context.Context, req *Req) (Res, error)` — без `http.ResponseWriter` и `*http.Request` (легко тестируются напрямую).
- Каждый HTTP-адаптер реализует `router.Module` (`Mount(r chi.Router)`) и подключается в `cmd/http/main.go` одной строкой через `router.MountModules(r, modules...)`.
- Маршруты монтируются через `router.Route(r, "/prefix", mapError, func(r *router.Router) { ... })` или `router.New(r, mapError)` (для роутов без общего префикса).
- Для всех эндпоинтов достаточно **2 адаптеров**:
  - `router.JSON(fn)` — принимает `(ctx, *Req) (R, error)`: непустой ресурс отдаёт `200 {"data": ...}`, а `nil, nil` — пустой `200`.
  - `router.Response(fn)` — принимает `(ctx, *Req) (httpserver.Responder, error)`: для нестандартных статусов (`httpserver.NoContent()`, `httpserver.Created(...)`), чанкового стриминга и скачивания файлов (кастомный тип с методом `WriteHTTP(w, r)`); при `nil, nil` отдаёт пустой `200`.

```go
func (h *Handler) Mount(r chi.Router) {
	idPath := urlHttpHelper.IntPath("id")

	router.Route(r, "/entities", mapError, func(r *router.Router) {
		r.Get("/", router.JSON(h.Index))
		r.Get(idPath, router.JSON(h.Show))
		r.Patch(idPath, router.JSON(h.Update))
		r.Delete(idPath, router.JSON(h.Delete))
		r.Post("/custom", router.Response(h.Custom))
	})
}

func (h *Handler) Index(ctx context.Context, _ *router.EmptyRequest) (*resource.Collection[*EntityResource], error) {
	items, err := h.findEntitiesUseCase.Handle(ctx)
	if err != nil {
		return nil, err
	}

	return resource.Map(items, NewEntityResource), nil
}

func (h *Handler) Delete(ctx context.Context, req *entityIdRequest) (resource.Resource, error) {
	if err := h.deleteEntityUseCase.Handle(ctx, req.Id); err != nil {
		return nil, err
	}

	return nil, nil
}
```

#### Маппинг ошибок (`infra/http/error_mapper.go`)

Возвращённая из хендлера или `DecodeRequest` ошибка обрабатывается в `httpserver.WriteMappedError` строго в следующем порядке:
1. Явная `*httpserver.HTTPError` (из `DecodeRequest`, `httpserver.NewValidationError` или `httpserver.NewHTTPError`).
2. Модульный `mapError` (переводит ожидаемые доменные ошибки в `401`/`404`/`422`).
3. Глобальные мапперы (`httpserver.SetGlobalErrorMappers`, например `commonHttp.MapError` для `urlHttpHelper.UrlParamError` → `404`).
4. Fallback: полное логирование через `slog.Error` и безопасный ответ `500 {"message":"Server Error"}`.

### Консольная команда (`infra/console`)

```mermaid
flowchart TD
    cmd["cmd/console (cobra root + SIGINT/SIGTERM)"] <--> adapter["{mod}/infra/console"]
    adapter <-->|"флаги или Prompt / PromptSecret / WriteTable"| io["cmd.InOrStdin / cmd.OutOrStdout"]
    adapter <--> uc["UseCase / Action"]
    uc <--> repo["Repository"]
```

- Каждый CLI-адаптер реализует `console.Module` (`Register(root *cobra.Command)`) и подключается в `cmd/console/main.go` одной строкой через `console.RegisterModules(root, modules...)`.
- Имена команд используют двоеточие (`<domain>:<action>`).
- Интерактивные команды принимают значения через флаги и переходят к `console.Prompt` / `console.PromptSecret`, только если флаг не задан.
- Команды возвращают `error` из `RunE`; закрытие пулов БД и `os.Exit(1)` выполняются только в `cmd/console/main.go`.

### Планировщик (`infra/cron`)

```mermaid
flowchart TD
    cron["cmd/cron (pkg/foundation/cron + app.Run)"] <-->|"cron.Module: Tasks() []*cron.Task"| adapter["{mod}/infra/cron"]
    adapter <--> domain["UseCase / Action"]
    domain <--> repo["Repository"]
```

- `pkg/foundation/cron` оборачивает `robfig/cron/v3` в UTC, перехватывает паники, логирует длительность/ошибки, поддерживает `cron.WithoutOverlapping()`, константы расписаний (`cron.EveryMinute`, `cron.EveryFiveMinutes`, `cron.Hourly`, `cron.Daily`) и мягкую остановку по отмене `ctx` внутри `app.App.Run`.
- Каждый модуль реализует `cron.Module` (`Tasks() []*cron.Task`) в `infra/cron/init.go` (`Init()`, `NewWithConnection(conn)`) и выносит обработчики в отдельные файлы `infra/cron/<task>.go`.
- Бинарник `cmd/cron/main.go` подключает модули одной строкой через `scheduler.Register(modules...)`, запускает `scheduler.Run(ctx)` и закрывает пулы БД при выходе.

### События, слушатели и очереди RabbitMQ (`infra/listeners`, `infra/jobs`)

```mermaid
flowchart TD
    action["Action / UseCase"] -->|"PublishEvent(ctx, event)"| bus["pkg/foundation/events.Bus (sync)"]
    bus -->|"sync"| listener["{mod}/infra/listeners"]
    listener -->|"DispatchJob(ctx, job)"| disp["pkg/foundation/dispatcher"]
    disp -->|"Publisher Confirms"| rmq["internal/platform/rabbitmq"]
    rmq -->|"QoS + worker pool"| worker["cmd/worker -> {mod}/infra/jobs"]
    worker --> target["UseCase / Action"]
```

- **In-process события и слушатели (`pkg/foundation/events` + `infra/listeners`)**:
  - Типизированная шина `Bus` (`Subscribe[E]`, `Publish[E]`, `PublishAny`, `Register(modules...)`, `Freeze()`), `recover()` паник.
  - Слушатели **не могут отправляться как джобы в очередь** — они всегда выполняются синхронно в рамках процесса (если в коде нет явного `go ...`).
  - Постановка джоб в очередь разрешена **только по цепочке `Event -> Listener -> DispatchJob`**: доменные `Action`/`UseCase` публикуют события (`PublishEvent`), а слушатель в `infra/listeners` решает, какую джобу поставить в очередь.
- **Джобы как единая точка правды (`pkg/foundation/dispatcher` + `infra/jobs`)**:
  - **Все джобы живут строго в `infra/jobs`** (слой `domain` не знает про джобы и очереди):
    - спецификация и конструктор — в отдельном пакете `infra/jobs/<jobName>/job.go` через `dispatcher.NewJobSpec[Payload](name, queue, WithVersion/WithDelay/WithMaxAttempts/WithBackoff/WithTimeout)` + `New<Job>(...) dispatcher.Job`;
    - регистрация и обработчики — в `infra/jobs/init.go` и `infra/jobs/<job>.go`.
  - Политика джобы задаётся **только в `NewJobSpec`** (без переопределения в `Define` и `DispatchJob`), поэтому отправители (`registry.RegisterSpec(...)`) и воркер (`registry.Register(modJobs.Init())`) всегда работают по одинаковым правилам.
  - Обработчик в `infra/jobs/<job>.go` — приватный метод `func (j *Jobs) handle(ctx, *Payload) error`, вызывающий один UseCase и не содержащий кода ретраев. Особые доменные ошибки (например `FailPermanently()` / `FailWithRetryAfter(d)`) маппятся через `WithErrorClassifier` (аналог `infra/http/error_mapper.go`).
  - **Версионность при деплое (zero-downtime):** `JobRegistry` хранит обработчики по ключу `(name, version)`. При несовместимом изменении payload на время переходного деплоя в воркере регистрируются одновременно `v1` и `v2` (`WithVersion(1)` и `WithVersion(2)`), а продюсер переключается на `v2`. Если воркер со старой версией получает сообщение с более новой `version > maxVersion` — он не убивает его в DLQ, а откладывает через `.retry`, чтобы сообщение подхватил обновлённый воркер.
- **Транспорт RabbitMQ (`internal/platform/rabbitmq` + `cmd/worker`)**:
  - Топология (`<prefix><queue>`, `<prefix><queue>.retry`, `<prefix><queue>.dlq`) объявляется идемпотентно командой `make console c="queues:declare"`.
  - Публикация использует Publisher Confirms; ошибки ретраятся через `.retry` (с `Expiration`) до `max_attempts`, затем (или при `FailPermanently` / битом JSON / неизвестной джобе) уходят в `.dlq` с заголовком `x-error` до `Ack`.
  - Каждое попадание в `.dlq` пишется в отдельный ежедневный лог (`FAILED_JOBS_LOG_DIR/YYYY-MM-DD.log`, ротация через `FAILED_JOBS_LOG_KEEP_DAYS`, `logging.NewDailyFileLogger`) структурированной записью `failed_job` с `job`, `version`, `queue`, `dlq`, `job_id`, `attempt`, `reason` и **полным JSON `payload`**.
  - `cmd/worker` запускает `Consumer.Run` через `app.RunWithTimeout(30s, ...)` с мягким drain активных задач и реконнектом.
  - В юнит- и бизнес-тестах модулей используется `testkit.NewFakeDispatcher()`.

### Межмодульный вызов

```mermaid
flowchart TD
    caller["Module A: internal/domain/actions"] <-->|"интерфейс на стороне A"| facade["Module B: init.go + entities/"]
    facade <--> domainB["Module B: internal/domain/actions"]
```

- Модуль A не знает о `internal/` и репозиториях модуля B.
- В конструкторе `New(...)` Action модуля A принимает минимальный интерфейс шлюза (удобно тестировать), а `Get()` подставляет конкретный `moduleB.Init()`.

---

## 5. Законы кода

1. **Иммутабельность и указатели:** все сущности (`entities.*`, `objects.*`) и полные параметры (`Create*Params`, `Update*Params`) имеют только приватные поля, конструктор `New<Type>(...) *<Type>` и только публичные геттеры с pointer receiver `(x *<Type>)` без сеттеров. Исключение для открытых полей — только `Find*Params` и `PartialUpdate*Params`. Все DTO и параметры передаются и возвращаются по указателю.
2. **Списочные фильтры:** поля-списки в `Find*Params` имеют тип `*[]T` (`nil` — фильтр не задан; указатель на пустой слайс — `WHERE FALSE`).
3. **MySQL и soft-delete:** используется `go-jet/jet/v2` без имени схемы (`table.UseSchema("")`). `builderMaker` всегда делегирует финальную сборку в `mysql.ApplyQuery(..., WithDeleted: false)`, который автоматически добавляет `deleted_at IS NULL` для таблиц с этой колонкой. `WithDeleted` запрещён в `Find*Params`. Метод удаления всегда называется `Delete`.
4. **Ошибки:** модульная ошибка реализует `GetInternalError() error` без `Unwrap()`.
5. **Конструкторы и DI:** у каждого Action, UseCase, Collector и адаптера есть `New(...)` (для явной сборки и тестов с `env.Mysql()`) и `Get()`/`Init()` (синглтон для продакшен-сборки).
6. **HTTP-хендлеры и ресурсы:** хендлеры имеют единую сигнатуру `func(ctx context.Context, req *Req) (Res, error)` и монтируются через `router.Route` / `router.New` с адаптерами `router.JSON` (ресурс → `200 {"data": ...}`, `nil, nil` → пустой `200`) и `router.Response` (`httpserver.Responder`). Каждый HTTP-ресурс обязан быть экспортируемой структурой со встроенным `resource.Base` (pointer receiver запрещает передачу по значению и утечку доменных DTO/моделей БД в JSON) и конструктором `New<Name>Resource(...) *<Name>Resource`.
7. **События, слушатели и джобы:** слушатели (`infra/listeners`) всегда синхронны в рамках процесса (не отправляются как джобы в очередь; асинхронность — только при явном `go ...` или постановке джобы); все джобы (спецификации `<jobName>/job.go` и обработчики) живут строго в `infra/jobs`; диспатч джоб разрешён **только** по цепочке `Event -> Listener -> DispatchJob`.

---

## 6. Чек-лист добавления нового модуля

1. **БД (если добавлена MySQL-таблица):** применить миграцию и выполнить `make -f go.mk go-jet-gen` (или `make go-jet-gen`) для генерации `internal/platform/mysql/gen/{model,table}`.
2. **Данные и хранилище:** создать `internal/objects/`, `internal/parameters/`, `internal/errors/`, `internal/repository/` (`builder_maker.go`, `raw_repository.go`, `repository.go`) и `internal/deps/deps.go`.
3. **Домен:** реализовать `internal/domain/actions/{queries,mutations}/`, при необходимости `services/` и оркестрирующие `usecases/`.
4. **Публичный фасад (опционально):** если модуль вызывается другими модулями, добавить `entities/` и `init.go` (`Init()`, `NewWithConnection(conn)`) строго без транспортных импортов.
5. **Транспорт:**
   - HTTP: добавить `infra/http/{init,handler,requests,resources,error_mapper}.go`, смонтировать в `cmd/http/main.go`, перевести маршрут в `docker/nginx/templates/default.conf.template` (и при миграции с PHP — убрать старые роуты и перегенерировать OpenAPI).
   - CLI: добавить `infra/console/{init,<command>}.go` и зарегистрировать в `cmd/console/main.go`.
   - Cron: добавить `infra/cron/{init,<task>}.go` и зарегистрировать в `cmd/cron/main.go`.
   - Events / Jobs: добавить события в `domain/events/`, слушатели в `infra/listeners/{init,<listener>}.go` и джобы в `infra/jobs/{init,<jobName>/job.go,<job>.go}`, зарегистрировать в `cmd/worker/main.go` (и `RegisterSpec` в publisher-only процессах). Диспатч джоб — только из слушателей по цепочке `Event -> Listener -> DispatchJob`.
6. **Тесты:** добавить фабрики (`internal/testfactory/` или `testfactory/`), unit-тесты и интеграционные тесты (`//go:build integration`) с `internal/testkit` и `NewWithConnection(env.Mysql())`.
7. **Верификация:**
   - `make -f go.mk go-fmt` и проверка чистоты `gofmt -l cmd internal pkg`;
   - `make -f go.mk go-check` (`go vet` + unit-тесты) и `make -f go.mk go-test-integration` (предварительно `make test-prepare` в корне);
   - проверка изоляции бинарников через `go list -deps ./cmd/<binary>`;
   - сборка всех затронутых бинарников (`make -f go.mk go-build go-http-build go-console-build go-cron-build go-worker-build go-stats-build`).
