package watcher_repository

import (
	"context"
	"errors"

	jetmysql "github.com/go-jet/jet/v2/mysql"
	"github.com/go-jet/jet/v2/qrm"

	"slogger/internal/modules/watcher/internal/objects"
	"slogger/internal/modules/watcher/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type RawWatcherRepository interface {
	FindOne(ctx context.Context, params *parameters.FindWatcherParams) (*objects.RawWatcher, error)
	FindMany(ctx context.Context, params *parameters.FindWatcherParams) ([]*objects.RawWatcher, error)
	Count(ctx context.Context, params *parameters.FindWatcherParams) (int64, error)
}

type MysqlRawWatcherRepository struct {
	conn         *mysql.Connection
	builderMaker *watcherBuilderMaker
}

func NewMysqlRawWatcherRepository(conn *mysql.Connection) *MysqlRawWatcherRepository {
	return &MysqlRawWatcherRepository{
		conn:         conn,
		builderMaker: &watcherBuilderMaker{},
	}
}

func (r *MysqlRawWatcherRepository) FindOne(ctx context.Context, params *parameters.FindWatcherParams) (*objects.RawWatcher, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	var row model.Watchers

	err = r.selectStatement(params).LIMIT(1).QueryContext(ctx, db, &row)

	if errors.Is(err, qrm.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, errs.Err(err)
	}

	return r.modelToRaw(row), nil
}

func (r *MysqlRawWatcherRepository) FindMany(ctx context.Context, params *parameters.FindWatcherParams) ([]*objects.RawWatcher, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	var rows []model.Watchers

	err = r.selectStatement(params).QueryContext(ctx, db, &rows)

	if err != nil {
		return nil, errs.Err(err)
	}

	result := make([]*objects.RawWatcher, 0, len(rows))

	for _, row := range rows {
		result = append(result, r.modelToRaw(row))
	}

	return result, nil
}

func (r *MysqlRawWatcherRepository) Count(ctx context.Context, params *parameters.FindWatcherParams) (int64, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	query, args := r.countStatement(params).Sql()

	var count int64

	if err := db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, errs.Err(err)
	}

	return count, nil
}

func (r *MysqlRawWatcherRepository) selectStatement(params *parameters.FindWatcherParams) jetmysql.SelectStatement {
	return r.builderMaker.make(
		jetmysql.SELECT(table.Watchers.AllColumns).FROM(table.Watchers),
		params,
	)
}

func (r *MysqlRawWatcherRepository) countStatement(params *parameters.FindWatcherParams) jetmysql.SelectStatement {
	filterParams := parameters.FindWatcherParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.COUNT(jetmysql.STAR)).FROM(table.Watchers),
		&filterParams,
	)
}

func (r *MysqlRawWatcherRepository) modelToRaw(row model.Watchers) *objects.RawWatcher {
	var notificationChannelId *int

	if row.NotificationChannelID != nil {
		id := int(*row.NotificationChannelID)
		notificationChannelId = &id
	}

	return objects.NewRawWatcher(
		int(row.ID),
		row.Name,
		row.Type,
		row.Enabled,
		row.TraceMatch,
		row.Settings,
		int(row.CooldownSeconds),
		notificationChannelId,
		row.NotifyOnOpened,
		row.NotifyOnEvent,
		row.NotifyOnClosed,
		row.CollectSince,
		row.LastCheckedAt,
		row.LastTriggeredAt,
		row.CreatedAt,
		row.UpdatedAt,
	)
}
