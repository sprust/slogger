package watcher_repository

import (
	"context"
	"database/sql"
	"errors"

	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/watcher/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type WatcherRepository interface {
	Exists(ctx context.Context, params parameters.FindWatcherParams) (bool, error)
}

type MysqlWatcherRepository struct {
	conn         *mysql.Connection
	builderMaker *watcherBuilderMaker
}

func NewMysqlWatcherRepository(conn *mysql.Connection) *MysqlWatcherRepository {
	return &MysqlWatcherRepository{
		conn:         conn,
		builderMaker: &watcherBuilderMaker{},
	}
}

func (r *MysqlWatcherRepository) Exists(ctx context.Context, params parameters.FindWatcherParams) (bool, error) {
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

func (r *MysqlWatcherRepository) existsStatement(params parameters.FindWatcherParams) jetmysql.SelectStatement {
	params.Sort = nil
	params.Limit = nil
	params.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.Int(1)).FROM(table.Watchers),
		params,
	).LIMIT(1)
}
