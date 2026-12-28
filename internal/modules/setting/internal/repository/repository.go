package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/setting/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type SettingRepository interface {
	Upsert(ctx context.Context, params *parameters.UpsertSettingParams) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, params *parameters.FindSettingParams) (bool, error)
}

type MysqlSettingRepository struct {
	conn         *mysql.Connection
	builderMaker *settingBuilderMaker
}

func NewMysqlSettingRepository(conn *mysql.Connection) *MysqlSettingRepository {
	return &MysqlSettingRepository{
		conn:         conn,
		builderMaker: &settingBuilderMaker{},
	}
}

func (r *MysqlSettingRepository) Upsert(ctx context.Context, params *parameters.UpsertSettingParams) error {
	if params == nil {
		return errs.Err(errors.New("upsert setting params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return errs.Err(err)
	}

	now := time.Now().UTC()

	row := model.Settings{
		Key:       params.Key(),
		Value:     params.Value(),
		CreatedAt: &now,
		UpdatedAt: &now,
	}

	_, err = table.Settings.
		INSERT(table.Settings.MutableColumns).
		MODEL(row).
		ON_DUPLICATE_KEY_UPDATE(
			table.Settings.Value.SET(jetmysql.String(params.Value())),
			table.Settings.UpdatedAt.SET(jetmysql.TimestampT(now)),
		).
		ExecContext(ctx, db)

	if err != nil {
		return errs.Err(err)
	}

	return nil
}

func (r *MysqlSettingRepository) Delete(ctx context.Context, key string) error {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return errs.Err(err)
	}

	_, err = table.Settings.
		DELETE().
		WHERE(table.Settings.Key.EQ(jetmysql.String(key))).
		ExecContext(ctx, db)

	if err != nil {
		return errs.Err(err)
	}

	return nil
}

func (r *MysqlSettingRepository) Exists(ctx context.Context, params *parameters.FindSettingParams) (bool, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return false, errs.Err(err)
	}

	filterParams := parameters.FindSettingParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	stmt := r.builderMaker.make(
		jetmysql.SELECT(jetmysql.Int(1)).FROM(table.Settings),
		&filterParams,
	).LIMIT(1)

	query, args := stmt.Sql()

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
