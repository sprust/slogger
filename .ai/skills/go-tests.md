# Go-тесты SLogger (`servers/receiver`)

Читать перед добавлением или изменением тестов в `servers/receiver` вместе с
[go-repositories.md](go-repositories.md) и [tests.md](tests.md).

## Разделение unit и integration

- Обычные `*_test.go` — быстрые unit-тесты без внешних хранилищ (`make test` / `make check`).
- Интеграционные тесты с реальными хранилищами помечаются тегом `//go:build integration`
  в файлах `*_integration_test.go` и запускаются через `make test-integration`.
- Тестовые БД (`test-mysql`, `test-mongo`, `test-clickhouse`, `test-redis` на tmpfs)
  поднимаются и мигрируются один раз корневой командой `make test-prepare`
  (и повторно после `make test-down` / перезапуска контейнеров).

## Изоляция и `testkit`

- `servers/receiver/.env.testing` — статический отслеживаемый файл с тестовыми
  кредами, синхронный с корневым `.env.testing`.
- Каждый интеграционный тест открывает окружение через `env := testkit.New(t)`:
  - `LoadTestingEnv(t)` перебивает переменные из `.env.testing` (`godotenv.Overload`);
  - `AssertIsolated()` проверяет, что MySQL/MongoDB/ClickHouse указывают строго на
    `test-mysql` (`slogger_test`), `test-mongo` (`traces_test`) и `test-clickhouse`
    (`slogger_test`) до создания подключений;
  - соединения закрываются автоматически в `t.Cleanup`.
- Для защиты от случайных внешних HTTP-вызовов используется `testkit.PreventStrayHTTP(t)`.
- Никакого сброса/отката БД между тестами: каждый тест создаёт уникальные записи
  через фабрики и `testkit.Unique(...)` и должен проходить повторно без reset.

## Фабрики и стиль тестов

- Фабрика живёт в `internal/modules/<module>/internal/testfactory/` и принимает
  собственный write-репозиторий (`<Entity>Repository`) + зависимые фабрики.
- Метод `Create(t *testing.T, opts <Entity>Opts) int` вызывает `t.Helper()`,
  заполняет непереданные (`nil`) поля уникальными дефолтами, собирает полноценные
  параметры через `parameters.NewCreate<Entity>Params(...)` и возвращает ID.
  (`*Opts` — тестовые опции фабрики; продовые сущности и `Create*Params` всегда
  создаются только через `New...`.)
- Бизнес-тесты (`*_integration_test.go`) проверяют реальные Actions/Services и
  репозитории на `test-mysql`, без подмены репозиториев моками (фейки/стабы —
  только для unit-тестов сбоев и внешних границ).
- Для вариаций одного сценария использовать table-driven тесты с `t.Run(tc.name, ...)`.
- Для ассертов использовать `github.com/stretchr/testify`: `require.*` для
  предусловий и `assert.*` для проверок результата.
