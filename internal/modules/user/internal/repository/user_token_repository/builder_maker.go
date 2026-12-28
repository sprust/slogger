package user_token_repository

import (
	"crypto/sha256"
	"encoding/hex"

	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
)

type userTokenBuilderMaker struct{}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func (m *userTokenBuilderMaker) make(
	stmt jetmysql.SelectStatement,
	params *parameters.FindUserTokenParams,
) jetmysql.SelectStatement {
	if params == nil {
		params = &parameters.FindUserTokenParams{}
	}

	var conditions []jetmysql.BoolExpression

	if params.Id != nil {
		conditions = append(conditions, table.UserTokens.ID.EQ(jetmysql.Int(int64(*params.Id))))
	}

	if params.UserId != nil {
		conditions = append(conditions, table.UserTokens.UserID.EQ(jetmysql.Int(int64(*params.UserId))))
	}

	if params.Token != nil {
		conditions = append(conditions, table.UserTokens.TokenHash.EQ(jetmysql.String(hashToken(*params.Token))))
	}

	if params.ExpiresAfter != nil {
		conditions = append(conditions, table.UserTokens.ExpiresAt.GT(jetmysql.TimestampT(params.ExpiresAfter.UTC())))
	}

	var orderBy []jetmysql.OrderByClause

	for _, item := range params.Sort {
		switch item.Field {
		case parameters.UserTokenSortFieldId:
			orderBy = append(orderBy, mysql.OrderByColumn(table.UserTokens.ID, item.Direction))
		}
	}

	return mysql.ApplyQuery(stmt, table.UserTokens, mysql.Query{
		Conditions:  conditions,
		OrderBy:     orderBy,
		Limit:       params.Limit,
		Offset:      params.Offset,
		WithDeleted: false,
	})
}
