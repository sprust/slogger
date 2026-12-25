package watcher_repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/watcher/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type WatcherRepository interface {
	Create(ctx context.Context, params *parameters.CreateWatcherParams) (int, error)
	Delete(ctx context.Context, id int) error
	Exists(ctx context.Context, params *parameters.FindWatcherParams) (bool, error)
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

func (r *MysqlWatcherRepository) Create(ctx context.Context, params *parameters.CreateWatcherParams) (int, error) {
	if params == nil {
		return 0, errs.Err(errors.New("create watcher params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	now := time.Now().UTC()

	var notificationChannelId *uint64

	if params.NotificationChannelId() != nil {
		id := uint64(*params.NotificationChannelId())
		notificationChannelId = &id
	}

	row := model.Watchers{
		Name:                  params.Name(),
		Type:                  params.Type(),
		Enabled:               params.Enabled(),
		TraceMatch:            params.TraceMatch(),
		Settings:              params.Settings(),
		CooldownSeconds:       uint32(params.CooldownSeconds()),
		NotificationChannelID: notificationChannelId,
		NotifyOnOpened:        params.NotifyOnOpened(),
		NotifyOnEvent:         params.NotifyOnEvent(),
		NotifyOnClosed:        params.NotifyOnClosed(),
		CollectSince:          params.CollectSince(),
		CreatedAt:             &now,
		UpdatedAt:             &now,
	}

	result, err := table.Watchers.
		INSERT(table.Watchers.MutableColumns).
		MODEL(row).
		ExecContext(ctx, db)

	if err != nil {
		return 0, errs.Err(err)
	}

	id, err := result.LastInsertId()

	if err != nil {
		return 0, errs.Err(err)
	}

	return int(id), nil
}

func (r *MysqlWatcherRepository) Delete(ctx context.Context, id int) error {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return errs.Err(err)
	}

	now := time.Now().UTC()

	_, err = table.Watchers.
		UPDATE(table.Watchers.DeletedAt).
		SET(jetmysql.TimestampT(now)).
		WHERE(
			mysql.And(
				table.Watchers.ID.EQ(jetmysql.Int(int64(id))),
				mysql.NotDeleted(table.Watchers),
			),
		).
		ExecContext(ctx, db)

	if err != nil {
		return errs.Err(err)
	}

	return nil
}

func (r *MysqlWatcherRepository) Exists(ctx context.Context, params *parameters.FindWatcherParams) (bool, error) {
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

func (r *MysqlWatcherRepository) existsStatement(params *parameters.FindWatcherParams) jetmysql.SelectStatement {
	filterParams := parameters.FindWatcherParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.Int(1)).FROM(table.Watchers),
		&filterParams,
	).LIMIT(1)
}
