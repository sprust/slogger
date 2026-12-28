package repository

import (
	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/setting/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
)

type settingBuilderMaker struct{}

func (m *settingBuilderMaker) make(
	stmt jetmysql.SelectStatement,
	params *parameters.FindSettingParams,
) jetmysql.SelectStatement {
	if params == nil {
		return mysql.ApplyQuery(stmt, table.Settings, mysql.Query{
			WithDeleted: false,
		})
	}

	var conditions []jetmysql.BoolExpression

	if params.Id != nil {
		conditions = append(conditions, table.Settings.ID.EQ(jetmysql.Int64(int64(*params.Id))))
	}

	if params.Key != nil {
		conditions = append(conditions, table.Settings.Key.EQ(jetmysql.String(*params.Key)))
	}

	if params.Keys != nil {
		if len(*params.Keys) == 0 {
			conditions = append(conditions, jetmysql.Bool(false))
		} else {
			values := make([]jetmysql.Expression, 0, len(*params.Keys))
			for _, key := range *params.Keys {
				values = append(values, jetmysql.String(key))
			}

			conditions = append(conditions, table.Settings.Key.IN(values...))
		}
	}

	orderBy := make([]jetmysql.OrderByClause, 0, len(params.Sort))

	for _, sort := range params.Sort {
		var col jetmysql.Column

		switch sort.Field {
		case parameters.SettingSortFieldId:
			col = table.Settings.ID
		case parameters.SettingSortFieldKey:
			col = table.Settings.Key
		default:
			continue
		}

		if sort.Direction == mysql.SortDesc {
			orderBy = append(orderBy, col.DESC())
		} else {
			orderBy = append(orderBy, col.ASC())
		}
	}

	return mysql.ApplyQuery(stmt, table.Settings, mysql.Query{
		Conditions:  conditions,
		OrderBy:     orderBy,
		Limit:       params.Limit,
		Offset:      params.Offset,
		WithDeleted: false,
	})
}
