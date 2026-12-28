package user_repository

import (
	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
)

type userBuilderMaker struct{}

func (m *userBuilderMaker) make(
	stmt jetmysql.SelectStatement,
	params *parameters.FindUserParams,
) jetmysql.SelectStatement {
	if params == nil {
		params = &parameters.FindUserParams{}
	}

	var conditions []jetmysql.BoolExpression

	if params.Id != nil {
		conditions = append(conditions, table.Users.ID.EQ(jetmysql.Int(int64(*params.Id))))
	}

	if params.Ids != nil {
		if len(*params.Ids) == 0 {
			conditions = append(conditions, jetmysql.Bool(false))
		} else {
			values := make([]jetmysql.Expression, 0, len(*params.Ids))

			for _, id := range *params.Ids {
				values = append(values, jetmysql.Int(int64(id)))
			}

			conditions = append(conditions, table.Users.ID.IN(values...))
		}
	}

	if params.Email != nil {
		conditions = append(conditions, table.Users.Email.EQ(jetmysql.String(*params.Email)))
	}

	var orderBy []jetmysql.OrderByClause

	for _, item := range params.Sort {
		switch item.Field {
		case parameters.UserSortFieldId:
			orderBy = append(orderBy, mysql.OrderByColumn(table.Users.ID, item.Direction))
		}
	}

	return mysql.ApplyQuery(stmt, table.Users, mysql.Query{
		Conditions:  conditions,
		OrderBy:     orderBy,
		Limit:       params.Limit,
		Offset:      params.Offset,
		WithDeleted: false,
	})
}
