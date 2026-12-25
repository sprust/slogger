package mysql

import (
	"strings"
	"testing"

	jetmysql "github.com/go-jet/jet/v2/mysql"
	"slogger/internal/platform/mysql/gen/table"
)

func TestAndCombinesOnlyNonNilConditions(t *testing.T) {
	if got := And(nil, nil); got != nil {
		t.Fatalf("expected nil for all-nil conditions, got %v", got)
	}

	cond := And(
		nil,
		table.Services.ID.EQ(jetmysql.Int(1)),
		nil,
		table.Services.APIToken.EQ(jetmysql.String("tok")),
	)

	query, args := jetmysql.SELECT(table.Services.ID).FROM(table.Services).WHERE(cond).Sql()

	if !strings.Contains(query, "services.id = ?") || !strings.Contains(query, "services.api_token = ?") {
		t.Fatalf("unexpected SQL:\n%s", query)
	}

	if len(args) != 2 || args[0] != int64(1) || args[1] != "tok" {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestOrderByColumn(t *testing.T) {
	ascQuery, _ := jetmysql.SELECT(table.Services.ID).
		FROM(table.Services).
		ORDER_BY(OrderByColumn(table.Services.ID, SortAsc)).
		Sql()

	if !strings.Contains(ascQuery, "ORDER BY services.id ASC") {
		t.Fatalf("expected ASC order, got:\n%s", ascQuery)
	}

	descQuery, _ := jetmysql.SELECT(table.Services.ID).
		FROM(table.Services).
		ORDER_BY(OrderByColumn(table.Services.ID, SortDesc)).
		Sql()

	if !strings.Contains(descQuery, "ORDER BY services.id DESC") {
		t.Fatalf("expected DESC order, got:\n%s", descQuery)
	}
}

func TestOptionalDistinguishesUnsetFromNil(t *testing.T) {
	unset := Unset[*string]()

	if unset.IsSet() {
		t.Fatal("expected unset Optional to report IsSet()=false")
	}

	explicitNil := Some[*string](nil)

	if !explicitNil.IsSet() || explicitNil.Get() != nil {
		t.Fatalf("expected explicit nil Optional to report IsSet()=true and Get()=nil")
	}

	value := "hello"
	present := Some(&value)

	if !present.IsSet() || present.Get() == nil || *present.Get() != "hello" {
		t.Fatalf("unexpected present Optional: %+v", present)
	}
}

func TestNotDeletedDetectsSoftDeletableTablesAndAliases(t *testing.T) {
	if got := NotDeleted(table.Services); got != nil {
		t.Fatalf("expected nil for table without deleted_at, got %v", got)
	}

	watchersCond := NotDeleted(table.Watchers)
	if watchersCond == nil {
		t.Fatal("expected non-nil condition for watchers table")
	}

	query, _ := jetmysql.SELECT(table.Watchers.ID).FROM(table.Watchers).WHERE(watchersCond).Sql()
	if !strings.Contains(query, "watchers.deleted_at IS NULL") {
		t.Fatalf("expected watchers.deleted_at IS NULL, got:\n%s", query)
	}

	aliased := table.Watchers.AS("w")
	aliasedQuery, _ := jetmysql.SELECT(aliased.ID).FROM(aliased).WHERE(NotDeleted(aliased)).Sql()
	if !strings.Contains(aliasedQuery, "w.deleted_at IS NULL") {
		t.Fatalf("expected w.deleted_at IS NULL for aliased table, got:\n%s", aliasedQuery)
	}
}

func TestApplyQueryAddsSoftDeleteByDefaultAndSkipsWhenWithDeleted(t *testing.T) {
	defaultQuery, args := ApplyQuery(
		jetmysql.SELECT(table.Watchers.ID).FROM(table.Watchers),
		table.Watchers,
		Query{
			Conditions: []jetmysql.BoolExpression{
				table.Watchers.Enabled.EQ(jetmysql.Bool(true)),
			},
		},
	).Sql()

	if !strings.Contains(defaultQuery, "watchers.deleted_at IS NULL") || !strings.Contains(defaultQuery, "watchers.enabled = ?") {
		t.Fatalf("expected soft-delete + enabled condition, got:\n%s", defaultQuery)
	}

	if len(args) != 1 || args[0] != true {
		t.Fatalf("unexpected args: %#v", args)
	}

	withDeletedQuery, _ := ApplyQuery(
		jetmysql.SELECT(table.Watchers.ID).FROM(table.Watchers),
		table.Watchers,
		Query{
			Conditions: []jetmysql.BoolExpression{
				table.Watchers.Enabled.EQ(jetmysql.Bool(true)),
			},
			WithDeleted: true,
		},
	).Sql()

	if strings.Contains(withDeletedQuery, "deleted_at") {
		t.Fatalf("expected deleted_at omitted when WithDeleted=true, got:\n%s", withDeletedQuery)
	}
}
