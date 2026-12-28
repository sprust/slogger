package repository

import (
	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/mcp/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
)

type mcpBuilderMaker struct{}

func (m *mcpBuilderMaker) make(
	stmt jetmysql.SelectStatement,
	params *parameters.FindMcpParams,
) jetmysql.SelectStatement {
	if params == nil {
		return mysql.ApplyQuery(stmt, table.Mcps, mysql.Query{
			WithDeleted: false,
		})
	}

	var conditions []jetmysql.BoolExpression

	if params.Id != nil {
		conditions = append(conditions, table.Mcps.ID.EQ(jetmysql.Int64(int64(*params.Id))))
	}

	if params.Ids != nil {
		if len(*params.Ids) == 0 {
			conditions = append(conditions, jetmysql.Bool(false))
		} else {
			values := make([]jetmysql.Expression, 0, len(*params.Ids))
			for _, id := range *params.Ids {
				values = append(values, jetmysql.Int64(int64(id)))
			}

			conditions = append(conditions, table.Mcps.ID.IN(values...))
		}
	}

	if params.Token != nil {
		conditions = append(conditions, table.Mcps.Token.EQ(jetmysql.String(*params.Token)))
	}

	if params.Enabled != nil {
		conditions = append(conditions, table.Mcps.Enabled.EQ(jetmysql.Bool(*params.Enabled)))
	}

	orderBy := make([]jetmysql.OrderByClause, 0, len(params.Sort))

	for _, sort := range params.Sort {
		var col jetmysql.Column

		switch sort.Field {
		case parameters.McpSortFieldId:
			col = table.Mcps.ID
		default:
			continue
		}

		if sort.Direction == mysql.SortDesc {
			orderBy = append(orderBy, col.DESC())
		} else {
			orderBy = append(orderBy, col.ASC())
		}
	}

	return mysql.ApplyQuery(stmt, table.Mcps, mysql.Query{
		Conditions:  conditions,
		OrderBy:     orderBy,
		Limit:       params.Limit,
		Offset:      params.Offset,
		WithDeleted: false,
	})
}
