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
flowchart LR
    daemon["cmd/receiver (TCP / фоновые задачи)"] -->|"только init.go"| facade["modules/{mod}"]
    http["cmd/http (HTTP API)"] -->|"infra/http"| infraHttp["modules/{mod}/infra/http"]
    cli["cmd/console (CLI)"] -->|"infra/console"| infraCli["modules/{mod}/infra/console"]
    future["cmd/worker, cmd/cron (будущие)"] -->|"infra/jobs, infra/listeners"| infraAsync["modules/{mod}/infra/{jobs,listeners}"]

    facade --> domain["modules/{mod}/internal/domain"]
    infraHttp --> domain
    infraCli --> domain
    infraAsync --> domain
    domain --> platform["internal/platform/{mysql,mongodb,clickhouse}"]
```

Правило изоляции бинарников:
- корень модуля `<mod>/init.go` **никогда** не импортирует транспортные пакеты (`chi`, `validator`, `httpserver`, `cobra`, `term` и т.д.);
- бинарник `cmd/<binary>` подключает только свой транспорт (`cmd/http` → `infra/http`, `cmd/console` → `infra/console`, `cmd/receiver` → только `init.go`).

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
│   └── console/
│       ├── init.go              # Init() / NewWithConnection(conn) -> *Commands, Register(root)
│       └── <command>.go         # Одна команда = один файл (флаги + интерактивный fallback)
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
    │   ├── services/            # Доменные сервисы и stateful-коллекторы
    │   └── usecases/            # <useCaseName>/usecase.go
    └── testfactory/             # Модульные фабрики для интеграционных тестов
```

---

## 4. Типовые потоки

### HTTP-запрос (`infra/http`)

```mermaid
flowchart LR
    req["HTTP Request"] <--> mw["Global MW: Recoverer -> AccessLog -> CORS"]
    mw <--> auth["Auth MW (для защищённых групп)"]
    auth <--> handler["{mod}/infra/http Handler"]
    handler <-->|"DecodeAndValidate / resources / ErrorMapper"| uc["{mod}/internal/domain/usecases"]
    uc <--> act["{mod}/internal/domain/actions"]
    act <--> repo["{mod}/internal/repository"]
    repo <--> db["internal/platform/*"]
```

- Запросы декодируются через `httpserver.DecodeAndValidate` (единый `422` в формате `{"message", "errors"}`).
- Успешные ответы отдаются через `httpserver.WriteData` (`{"data": ...}`) или `httpserver.WriteEmpty`.
- Ошибки маппятся через `httpserver.WriteMappedError(w, err, mapError)`: ожидаемые доменные ошибки получают свой статус (`401`/`404`/`422`), все остальные логируются и возвращают безопасный `500`.

### Консольная команда (`infra/console`)

```mermaid
flowchart LR
    cmd["cmd/console (cobra root + SIGINT/SIGTERM)"] <--> adapter["{mod}/infra/console"]
    adapter <-->|"флаги или Prompt / PromptSecret / WriteTable"| io["cmd.InOrStdin / cmd.OutOrStdout"]
    adapter <--> uc["UseCase / Action"]
    uc <--> repo["Repository"]
```

- Имена команд используют двоеточие (`<domain>:<action>`).
- Интерактивные команды принимают значения через флаги и переходят к `console.Prompt` / `console.PromptSecret`, только если флаг не задан.
- Команды возвращают `error` из `RunE`; закрытие пулов БД и `os.Exit(1)` выполняются только в `cmd/console/main.go`.

### Межмодульный вызов

```mermaid
flowchart LR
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

---

## 6. Чек-лист добавления нового модуля

1. **БД (если добавлена MySQL-таблица):** применить миграцию и выполнить `make -f go.mk go-jet-gen` (или `make go-jet-gen`) для генерации `internal/platform/mysql/gen/{model,table}`.
2. **Данные и хранилище:** создать `internal/objects/`, `internal/parameters/`, `internal/errors/`, `internal/repository/` (`builder_maker.go`, `raw_repository.go`, `repository.go`) и `internal/deps/deps.go`.
3. **Домен:** реализовать `internal/domain/actions/{queries,mutations}/`, при необходимости `services/` и оркестрирующие `usecases/`.
4. **Публичный фасад (опционально):** если модуль вызывается другими модулями, добавить `entities/` и `init.go` (`Init()`, `NewWithConnection(conn)`) строго без транспортных импортов.
5. **Транспорт:**
   - HTTP: добавить `infra/http/{init,handler,requests,resources,error_mapper}.go`, смонтировать в `cmd/http/main.go`, перевести маршрут в `docker/nginx/templates/default.conf.template` (и при миграции с PHP — убрать старые роуты и перегенерировать OpenAPI).
   - CLI: добавить `infra/console/{init,<command>}.go` и зарегистрировать в `cmd/console/main.go`.
6. **Тесты:** добавить фабрики (`internal/testfactory/` или `testfactory/`), unit-тесты и интеграционные тесты (`//go:build integration`) с `internal/testkit` и `NewWithConnection(env.Mysql())`.
7. **Верификация:**
   - `make -f go.mk go-fmt` и проверка чистоты `gofmt -l cmd internal pkg`;
   - `make -f go.mk go-check` (`go vet` + unit-тесты) и `make -f go.mk go-test-integration` (предварительно `make test-prepare` в корне);
   - проверка изоляции бинарников через `go list -deps ./cmd/<binary>`;
   - сборка всех затронутых бинарников (`make -f go.mk go-build go-http-build go-console-build go-stats-build`).
