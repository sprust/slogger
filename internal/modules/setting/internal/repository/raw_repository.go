package repository

import (
	"context"
	"errors"

	jetmysql "github.com/go-jet/jet/v2/mysql"
	"github.com/go-jet/jet/v2/qrm"

	"slogger/internal/modules/setting/internal/objects"
	"slogger/internal/modules/setting/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type RawSettingRepository interface {
	FindOne(ctx context.Context, params *parameters.FindSettingParams) (*objects.RawSetting, error)
	FindMany(ctx context.Context, params *parameters.FindSettingParams) ([]*objects.RawSetting, error)
	Count(ctx context.Context, params *parameters.FindSettingParams) (int64, error)
}

type MysqlRawSettingRepository struct {
	conn         *mysql.Connection
	builderMaker *settingBuilderMaker
}

func NewMysqlRawSettingRepository(conn *mysql.Connection) *MysqlRawSettingRepository {
	return &MysqlRawSettingRepository{
		conn:         conn,
		builderMaker: &settingBuilderMaker{},
	}
}

func (r *MysqlRawSettingRepository) FindOne(
	ctx context.Context,
	params *parameters.FindSettingParams,
) (*objects.RawSetting, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	stmt := r.builderMaker.make(
		jetmysql.SELECT(table.Settings.AllColumns).FROM(table.Settings),
		params,
	).LIMIT(1)

	var dest model.Settings

	err = stmt.QueryContext(ctx, db, &dest)

	if errors.Is(err, qrm.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, errs.Err(err)
	}

	return modelToRaw(dest), nil
}

func (r *MysqlRawSettingRepository) FindMany(
	ctx context.Context,
	params *parameters.FindSettingParams,
) ([]*objects.RawSetting, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	stmt := r.builderMaker.make(
		jetmysql.SELECT(table.Settings.AllColumns).FROM(table.Settings),
		params,
	)

	var dest []model.Settings

	if err := stmt.QueryContext(ctx, db, &dest); err != nil {
		return nil, errs.Err(err)
	}

	items := make([]*objects.RawSetting, 0, len(dest))

	for _, row := range dest {
		items = append(items, modelToRaw(row))
	}

	return items, nil
}

func (r *MysqlRawSettingRepository) Count(
	ctx context.Context,
	params *parameters.FindSettingParams,
) (int64, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	filterParams := parameters.FindSettingParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	stmt := r.builderMaker.make(
		jetmysql.SELECT(jetmysql.COUNT(jetmysql.STAR).AS("total")).FROM(table.Settings),
		&filterParams,
	)

	query, args := stmt.Sql()

	var total int64

	if err := db.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return 0, errs.Err(err)
	}

	return total, nil
}

func modelToRaw(row model.Settings) *objects.RawSetting {
	return objects.NewRawSetting(
		int(row.ID),
		row.Key,
		row.Value,
		row.CreatedAt,
		row.UpdatedAt,
	)
}
