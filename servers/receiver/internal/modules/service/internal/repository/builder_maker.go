package repository

import (
	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
)

type serviceBuilderMaker struct{}

func (m *serviceBuilderMaker) make(
	stmt jetmysql.SelectStatement,
	params *parameters.FindServiceParams,
) jetmysql.SelectStatement {
	if params == nil {
		params = &parameters.FindServiceParams{}
	}

	var conditions []jetmysql.BoolExpression

	if params.Id != nil {
		conditions = append(conditions, table.Services.ID.EQ(jetmysql.Int(int64(*params.Id))))
	}

	if params.ExceptId != nil {
		conditions = append(conditions, table.Services.ID.NOT_EQ(jetmysql.Int(int64(*params.ExceptId))))
	}

	if params.Ids != nil {
		if len(*params.Ids) == 0 {
			conditions = append(conditions, jetmysql.Bool(false))
		} else {
			values := make([]jetmysql.Expression, 0, len(*params.Ids))

			for _, id := range *params.Ids {
				values = append(values, jetmysql.Int(int64(id)))
			}

			conditions = append(conditions, table.Services.ID.IN(values...))
		}
	}

	if params.ApiToken != nil {
		conditions = append(conditions, table.Services.APIToken.EQ(jetmysql.String(*params.ApiToken)))
	}

	if params.UniqueKey != nil {
		conditions = append(conditions, table.Services.UniqueKey.EQ(jetmysql.String(*params.UniqueKey)))
	}

	var orderBy []jetmysql.OrderByClause

	for _, item := range params.Sort {
		switch item.Field {
		case parameters.ServiceSortFieldId:
			orderBy = append(orderBy, mysql.OrderByColumn(table.Services.ID, item.Direction))
		case parameters.ServiceSortFieldPosition:
			orderBy = append(orderBy, mysql.OrderByColumn(table.Services.Position, item.Direction))
		}
	}

	return mysql.ApplyQuery(stmt, table.Services, mysql.Query{
		Conditions:  conditions,
		OrderBy:     orderBy,
		Limit:       params.Limit,
		Offset:      params.Offset,
		WithDeleted: false,
	})
}
