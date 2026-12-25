package repository

import (
	"context"
	"database/sql"
	"errors"

	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type ServiceRepository interface {
	Exists(ctx context.Context, params parameters.FindServiceParams) (bool, error)
}

type MysqlServiceRepository struct {
	conn         *mysql.Connection
	builderMaker *serviceBuilderMaker
}

func NewMysqlServiceRepository(conn *mysql.Connection) *MysqlServiceRepository {
	return &MysqlServiceRepository{
		conn:         conn,
		builderMaker: &serviceBuilderMaker{},
	}
}

func (r *MysqlServiceRepository) Exists(ctx context.Context, params parameters.FindServiceParams) (bool, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return false, errs.Err(err)
	}

	query, args := r.existsStatement(params).Sql()

	var exists int

	err = db.QueryRowContext(ctx, query, args...).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, errs.Err(err)
	}

	return true, nil
}

func (r *MysqlServiceRepository) existsStatement(params parameters.FindServiceParams) jetmysql.SelectStatement {
	params.Sort = nil
	params.Limit = nil
	params.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.Int(1)).FROM(table.Services),
		params,
	).LIMIT(1)
}
