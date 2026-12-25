package watcher_repository

import (
	"strings"
	"testing"
	"time"

	"slogger/internal/modules/watcher/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
)

func TestRawWatcherRepositorySelectStatementDefaultsToNotDeleted(t *testing.T) {
	repo := NewMysqlRawWatcherRepository(nil)

	enabled := true
	hasTraceMatch := true

	query, args := repo.selectStatement(&parameters.FindWatcherParams{
		Enabled:       &enabled,
		HasTraceMatch: &hasTraceMatch,
	}).Sql()

	if strings.Contains(query, "slogger.") {
		t.Fatalf("expected schema-less SQL, got:\n%s", query)
	}

	for _, fragment := range []string{
		"FROM watchers",
		"watchers.deleted_at IS NULL",
		"watchers.enabled = ?",
		"watchers.trace_match IS NOT NULL",
	} {
		if !strings.Contains(query, fragment) {
			t.Fatalf("expected SQL to contain %q, got:\n%s", fragment, query)
		}
	}

	if strings.Contains(query, "ORDER BY") {
		t.Fatalf("expected no ORDER BY when Sort is empty, got:\n%s", query)
	}

	if len(args) != 1 || args[0] != true {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestWatcherBuilderMakerWithDeletedAndSort(t *testing.T) {
	repo := NewMysqlRawWatcherRepository(nil)

	ids := []int{3, 5}
	hasTraceMatch := false
	limit := int64(10)

	query, args := repo.selectStatement(&parameters.FindWatcherParams{
		Ids:           &ids,
		HasTraceMatch: &hasTraceMatch,
		WithDeleted:   true,
		Sort: []parameters.WatcherSort{
			{Field: parameters.WatcherSortFieldId, Direction: mysql.SortDesc},
		},
		Limit: &limit,
	}).Sql()

	if strings.Contains(query, "watchers.deleted_at IS NULL") {
		t.Fatalf("expected deleted_at filter omitted with WithDeleted=true, got:\n%s", query)
	}

	for _, fragment := range []string{
		"watchers.id IN (?, ?)",
		"watchers.trace_match IS NULL",
		"ORDER BY watchers.id DESC",
		"LIMIT ?",
	} {
		if !strings.Contains(query, fragment) {
			t.Fatalf("expected SQL to contain %q, got:\n%s", fragment, query)
		}
	}

	if len(args) != 3 || args[0] != int64(3) || args[1] != int64(5) || args[2] != int64(10) {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestWatcherBuilderMakerEmptyOrNilSlicePointerProducesFalseCondition(t *testing.T) {
	repo := NewMysqlRawWatcherRepository(nil)

	var nilSlice []int
	emptySlice := []int{}

	for _, ids := range []*[]int{&nilSlice, &emptySlice} {
		query, args := repo.selectStatement(&parameters.FindWatcherParams{Ids: ids, WithDeleted: true}).Sql()

		if !strings.Contains(query, "WHERE ?") || len(args) != 1 || args[0] != false {
			t.Fatalf("expected false predicate for empty Ids pointer, got sql=%q args=%#v", query, args)
		}
	}
}

func TestWatcherRepositoryExistsAndCountStatementsIgnoreSort(t *testing.T) {
	writeRepo := NewMysqlWatcherRepository(nil)
	rawRepo := NewMysqlRawWatcherRepository(nil)

	enabled := true
	limit := int64(50)
	params := &parameters.FindWatcherParams{
		Enabled: &enabled,
		Sort: []parameters.WatcherSort{
			{Field: parameters.WatcherSortFieldId, Direction: mysql.SortAsc},
		},
		Limit: &limit,
	}

	existsQuery, existsArgs := writeRepo.existsStatement(params).Sql()

	if strings.Contains(existsQuery, "ORDER BY") || !strings.Contains(existsQuery, "LIMIT ?") {
		t.Fatalf("unexpected exists SQL:\n%s", existsQuery)
	}

	if len(existsArgs) != 3 || existsArgs[0] != int64(1) || existsArgs[1] != true || existsArgs[2] != int64(1) {
		t.Fatalf("unexpected exists args: %#v", existsArgs)
	}

	countQuery, countArgs := rawRepo.countStatement(params).Sql()

	if strings.Contains(countQuery, "ORDER BY") || strings.Contains(countQuery, "LIMIT") || !strings.Contains(countQuery, "COUNT(*)") {
		t.Fatalf("unexpected count SQL:\n%s", countQuery)
	}

	if len(countArgs) != 1 || countArgs[0] != true {
		t.Fatalf("unexpected count args: %#v", countArgs)
	}
}

func TestRawWatcherModelToRaw(t *testing.T) {
	repo := NewMysqlRawWatcherRepository(nil)
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	match := `{"v":2}`
	channelId := uint64(11)

	got := repo.modelToRaw(model.Watchers{
		ID:                    7,
		Name:                  "Errors",
		Type:                  "many_traces",
		Enabled:               true,
		TraceMatch:            &match,
		Settings:              `{"threshold":5}`,
		CooldownSeconds:       60,
		NotificationChannelID: &channelId,
		NotifyOnOpened:        true,
		NotifyOnEvent:         false,
		NotifyOnClosed:        true,
		CreatedAt:             &now,
		UpdatedAt:             &now,
		DeletedAt:             &now,
	})

	if got.Id() != 7 || got.Name() != "Errors" || !got.Enabled() || got.TraceMatch() == nil || *got.TraceMatch() != match {
		t.Fatalf("unexpected mapped RawWatcher: %+v", got)
	}

	if got.NotificationChannelId() == nil || *got.NotificationChannelId() != 11 {
		t.Fatalf("expected NotificationChannelId=11, got %v", got.NotificationChannelId())
	}
}
