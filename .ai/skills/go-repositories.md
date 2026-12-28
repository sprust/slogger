# Go-репозитории SLogger

Читать перед созданием или расширением MySQL-репозиториев в Go (`internal/modules/`)
вместе с [README.md](../README.md).

## Область применения

- **Все MySQL-модули** (`services`, `watchers`, и переносимые таблицы `users`,
  `user_tokens`, `mcps`, `notification_channels`, `settings`) используют
  единый комплект репозиториев поверх `go-jet/jet/v2` и `*mysql.Connection`.
- Специализированные потоковые/аналитические хранилища (`buffer`, `pendingTraces`,
  `traceMetrics`, `watcherTimelines`, ClickHouse `traces`) сохраняют свои
  специализированные репозитории без искусственного дробления.

## Комплект файлов на сущность

В модуле `internal/modules/<module>/internal/`:

1. `objects/raw_<entity>.go` (пакет `objects`) — `Raw<Entity>`: точное зеркало
   колонок таблицы в порядке миграции, без `DeletedAt` и без вычисляемых/связанных
   полей. Сюда же кладутся будущие `Detail<Entity>` DTO. (Публичные DTO,
   отдаваемые наружу через фасад `init.go`, живут вне `internal/`, как `entities/`.)
   **Закон полноты, иммутабельности и единообразия указателей:** все сущности
   (`objects.*`) и полные параметры (`Create*Params`, `Update*Params`) имеют
   **только приватные поля**, создаются через конструктор `New<Type>(...) *<Type>`
   со всеми обязательными полями, возвращают указатель и предоставляют **только
   публичные геттеры с pointer receiver `(x *<Type>)` без сеттеров** — частичное
   заполнение запрещено на уровне компилятора. Все сущности и параметры
   (включая `*Find*Params` и `*PartialUpdate*Params`) передаются и возвращаются
   **по указателю** (`*objects.Raw*`, `[]*objects.Raw*`, `*parameters.*Params`).
2. `parameters/find_<entity>_params.go` (пакет `parameters`) — `<Entity>SortField`,
   `<Entity>Sort`, `Find<Entity>Params`:
   - исключения из закона приватных полей — **только** поисковые `Find*Params`
     и частичные `PartialUpdate*Params`;
   - скалярные и списочные фильтры — указатели (`*int`, `*string`, `*bool`, `*[]int`),
     где `nil` означает «фильтр не задан», а указатель на пустой или `nil`-слайс
     (`*[]int` с `len(*ids) == 0`) — явно заданный пустой список (`WHERE FALSE`);
   - `Sort []<Entity>Sort`, `Limit *int64`, `Offset *int64`;
   - `WithDeleted` **запрещён** в `Find*Params` (не выносить наружу в параметры DTO).
   - для мутаций — `Create<Entity>Params` / `Update<Entity>Params` (приватные поля +
     `New...` + геттеры) или `PartialUpdate<Entity>Params` (с `mysql.Optional[T]`
     для различения «не передано» и явного `nil`).
3. `repository/` (или `repository/<entity>_repository/`, если в модуле несколько
   репозиториев):
   - `builder_maker.go` — **приватный** `<entity>BuilderMaker` с одним приватным
     методом `make(stmt jetmysql.SelectStatement, params *parameters.Find<Entity>Params) jetmysql.SelectStatement`:
     - собирает доменные `conditions` и `orderBy` и делегирует финальную сборку
       в `mysql.ApplyQuery(stmt, table.<Table>, mysql.Query{..., WithDeleted: false})`;
     - в `builderMaker` всегда захардкожено `WithDeleted: false` — `mysql.ApplyQuery`
       автоматически добавляет `<table_or_alias>.deleted_at IS NULL` для любой
       таблицы с колонкой `deleted_at` (через сгенерированный `cmd/jetgen` интерфейс
       `mysql.SoftDeletableTable` в `table_soft_delete.go`). Вручную `DeletedAt.IS_NULL()`
       в `builderMaker` писать не нужно; если для истории действительно нужно чтение
       удалённой записи, это оформляется отдельным явным методом репозитория;
     - для `*[]T` с `len(*v) == 0` добавляет `jetmysql.Bool(false)`, чтобы не
       генерировать невалидный `IN ()`;
     - пустой `Sort` не добавляет `ORDER BY`;
     - для `UPDATE`/`Delete` на soft-deletable таблицах используется `mysql.NotDeleted(table.<Table>)`.
   - `raw_repository.go` — read-side (`Raw<Entity>Repository` / `MysqlRaw<Entity>Repository`):
     - принимает `*mysql.Connection`, внутри создаёт `&<entity>BuilderMaker{}`;
     - методы: `FindOne`, `FindMany`, `Count` (принимают `*parameters.Find<Entity>Params`,
       возвращают `*objects.Raw<Entity>` / `[]*objects.Raw<Entity>`);
     - `Count` делает поверхностную копию `params` и обнуляет на ней `Sort`/`Limit`/`Offset`
       перед вызовом `builderMaker.make(...)`;
     - `FindOne` возвращает `(nil, nil)` при `qrm.ErrNoRows` (ошибку NotFound
       формирует `Domain`);
     - маппинг `modelToRaw(model.<Table>) *objects.Raw<Entity>` приватный; типы
       `gen/model` не выходят за пределы пакета репозитория.
   - `repository.go` — write-side (`<Entity>Repository` / `Mysql<Entity>Repository`):
     - принимает `*mysql.Connection`, внутри создаёт `&<entity>BuilderMaker{}`;
     - всегда содержит `Exists(ctx, params) (bool, error)` через `builderMaker.make(...)`
       (с обнулением `Sort`/`Limit`/`Offset` на копии `params` и `.LIMIT(1)`);
     - мутации (`Create`, `Update`, точечные `Update*`, `Delete`) возвращают
       только примитив/ID/bool/error, не DTO сущности (`Create` возвращает `int` ID);
       способ удаления (физическое или `deleted_at`) — деталь реализации внутри `Delete`,
       в имени метода (`SoftDelete`) не отражается;
     - транзакции выполняются внутри репозитория через `conn.WithTx(ctx, ...)`.
   - `detail_repository.go` *(ситуативно)* — создаётся только когда реально нужно
     представление с `JOIN` и денормализованным DTO из `objects`, переиспользует
     тот же приватный `<entity>BuilderMaker`.

## Инварианты

- Репозиторий не внедряет другой репозиторий; оркестрация нескольких хранилищ —
  в `Domain` (Actions/Services).
- Модульный `deps.Get()` регистрирует `<Entity>Repository` и `Raw<Entity>Repository`;
  приватный `<entity>BuilderMaker` остаётся инкапсулированным внутри пакета репозитория.
- Таблицы Jet работают без хардкода имени БД (`table.UseSchema("")` вызывается
  в `internal/platform/mysql`). После изменения схемы MySQL — `make -f go.mk go-jet-gen`.
- Проверка: `make -f go.mk go-check` и `make -f go.mk go-build go-stats-build go-http-build go-console-build`.
