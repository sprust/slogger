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
