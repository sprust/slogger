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

	if !params.WithDeleted {
		conditions = append(conditions, table.Watchers.DeletedAt.IS_NULL())
	}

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

	if where := mysql.And(conditions...); where != nil {
		stmt = stmt.WHERE(where)
	}

	if len(params.Sort) > 0 {
		clauses := make([]jetmysql.OrderByClause, 0, len(params.Sort))

		for _, item := range params.Sort {
			switch item.Field {
			case parameters.WatcherSortFieldId:
				clauses = append(clauses, mysql.OrderByColumn(table.Watchers.ID, item.Direction))
			}
		}

		if len(clauses) > 0 {
			stmt = stmt.ORDER_BY(clauses...)
		}
	}

	if params.Limit != nil {
		stmt = stmt.LIMIT(*params.Limit)
	}

	if params.Offset != nil {
		stmt = stmt.OFFSET(*params.Offset)
	}

	return stmt
}
