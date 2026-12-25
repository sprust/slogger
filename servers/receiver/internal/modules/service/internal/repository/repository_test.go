package repository

import (
	"strings"
	"testing"
	"time"

	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
)

func TestRawServiceRepositorySelectStatementFiltersAndSort(t *testing.T) {
	repo := NewMysqlRawServiceRepository(nil)

	ids := []int{1, 2}
	token := "secret-token"
	uniqueKey := "billing"
	limit := int64(20)
	offset := int64(5)

	query, args := repo.selectStatement(&parameters.FindServiceParams{
		Ids:       &ids,
		ApiToken:  &token,
		UniqueKey: &uniqueKey,
		Sort: []parameters.ServiceSort{
			{Field: parameters.ServiceSortFieldPosition, Direction: mysql.SortAsc},
			{Field: parameters.ServiceSortFieldId, Direction: mysql.SortDesc},
		},
		Limit:  &limit,
		Offset: &offset,
	}).Sql()

	if strings.Contains(query, "slogger.") {
		t.Fatalf("expected schema-less SQL, got:\n%s", query)
	}

	for _, fragment := range []string{
		"FROM services",
		"services.id IN (?, ?)",
		"services.api_token = ?",
		"services.unique_key = ?",
		"ORDER BY services.position ASC, services.id DESC",
		"LIMIT ?",
		"OFFSET ?",
	} {
		if !strings.Contains(query, fragment) {
			t.Fatalf("expected SQL to contain %q, got:\n%s", fragment, query)
		}
	}

	if len(args) != 6 ||
		args[0] != int64(1) ||
		args[1] != int64(2) ||
		args[2] != "secret-token" ||
		args[3] != "billing" ||
		args[4] != int64(20) ||
		args[5] != int64(5) {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestServiceBuilderMakerEmptyParamsHasNoWhereOrOrderBy(t *testing.T) {
	repo := NewMysqlRawServiceRepository(nil)

	query, args := repo.selectStatement(&parameters.FindServiceParams{}).Sql()

	if strings.Contains(query, "WHERE") || strings.Contains(query, "ORDER BY") {
		t.Fatalf("expected no WHERE or ORDER BY for empty params, got:\n%s", query)
	}

	if len(args) != 0 {
		t.Fatalf("expected no args, got %#v", args)
	}
}

func TestServiceBuilderMakerEmptyOrNilSlicePointerProducesFalseCondition(t *testing.T) {
	repo := NewMysqlRawServiceRepository(nil)

	var nilSlice []int
	emptySlice := []int{}

	for _, ids := range []*[]int{&nilSlice, &emptySlice} {
		query, args := repo.selectStatement(&parameters.FindServiceParams{Ids: ids}).Sql()

		if !strings.Contains(query, "WHERE ?") || len(args) != 1 || args[0] != false {
			t.Fatalf("expected false predicate for empty Ids pointer, got sql=%q args=%#v", query, args)
		}
	}
}

func TestServiceRepositoryExistsAndCountStatementsIgnoreSort(t *testing.T) {
	writeRepo := NewMysqlServiceRepository(nil)
	rawRepo := NewMysqlRawServiceRepository(nil)

	token := "tok"
	limit := int64(50)
	params := &parameters.FindServiceParams{
		ApiToken: &token,
		Sort: []parameters.ServiceSort{
			{Field: parameters.ServiceSortFieldId, Direction: mysql.SortDesc},
		},
		Limit: &limit,
	}

	existsQuery, existsArgs := writeRepo.existsStatement(params).Sql()

	if strings.Contains(existsQuery, "ORDER BY") || !strings.Contains(existsQuery, "LIMIT ?") {
		t.Fatalf("unexpected exists SQL:\n%s", existsQuery)
	}

	if len(existsArgs) != 3 || existsArgs[0] != int64(1) || existsArgs[1] != "tok" || existsArgs[2] != int64(1) {
		t.Fatalf("unexpected exists args: %#v", existsArgs)
	}

	countQuery, countArgs := rawRepo.countStatement(params).Sql()

	if strings.Contains(countQuery, "ORDER BY") || strings.Contains(countQuery, "LIMIT") || !strings.Contains(countQuery, "COUNT(*)") {
		t.Fatalf("unexpected count SQL:\n%s", countQuery)
	}

	if len(countArgs) != 1 || countArgs[0] != "tok" {
		t.Fatalf("unexpected count args: %#v", countArgs)
	}
}

func TestRawServiceModelToRaw(t *testing.T) {
	repo := NewMysqlRawServiceRepository(nil)
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)

	got := repo.modelToRaw(model.Services{
		ID:        42,
		Name:      "Billing",
		UniqueKey: "billing",
		APIToken:  "tok",
		Position:  3,
		CreatedAt: &now,
		UpdatedAt: &now,
	})

	if got.Id() != 42 || got.Name() != "Billing" || got.UniqueKey() != "billing" || got.ApiToken() != "tok" || got.Position() != 3 {
		t.Fatalf("unexpected mapped RawService: %+v", got)
	}
}
