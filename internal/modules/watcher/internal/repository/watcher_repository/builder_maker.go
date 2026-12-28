package watcher_repository

import (
	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/watcher/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
)

type watcherBuilderMaker struct{}

func (m *watcherBuilderMaker) make(
	stmt jetmysql.SelectStatement,
	params *parameters.FindWatcherParams,
) jetmysql.SelectStatement {
	if params == nil {
		params = &parameters.FindWatcherParams{}
	}

	var conditions []jetmysql.BoolExpression

	if params.Id != nil {
		conditions = append(conditions, table.Watchers.ID.EQ(jetmysql.Int(int64(*params.Id))))
	}

	if params.Ids != nil {
		if len(*params.Ids) == 0 {
			conditions = append(conditions, jetmysql.Bool(false))
		} else {
			values := make([]jetmysql.Expression, 0, len(*params.Ids))

			for _, id := range *params.Ids {
				values = append(values, jetmysql.Int(int64(id)))
			}

			conditions = append(conditions, table.Watchers.ID.IN(values...))
		}
	}

	if params.Enabled != nil {
		conditions = append(conditions, table.Watchers.Enabled.EQ(jetmysql.Bool(*params.Enabled)))
	}

	if params.HasTraceMatch != nil {
		if *params.HasTraceMatch {
			conditions = append(conditions, table.Watchers.TraceMatch.IS_NOT_NULL())
		} else {
			conditions = append(conditions, table.Watchers.TraceMatch.IS_NULL())
		}
	}

	var orderBy []jetmysql.OrderByClause

	for _, item := range params.Sort {
		switch item.Field {
		case parameters.WatcherSortFieldId:
			orderBy = append(orderBy, mysql.OrderByColumn(table.Watchers.ID, item.Direction))
		}
	}

	return mysql.ApplyQuery(stmt, table.Watchers, mysql.Query{
		Conditions:  conditions,
		OrderBy:     orderBy,
		Limit:       params.Limit,
		Offset:      params.Offset,
		WithDeleted: false,
	})
}
