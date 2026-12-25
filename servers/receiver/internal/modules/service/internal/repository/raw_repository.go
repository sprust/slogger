package repository

import (
	"context"
	"errors"

	jetmysql "github.com/go-jet/jet/v2/mysql"
	"github.com/go-jet/jet/v2/qrm"

	"slogger/internal/modules/service/internal/objects"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type RawServiceRepository interface {
	FindOne(ctx context.Context, params *parameters.FindServiceParams) (*objects.RawService, error)
	FindMany(ctx context.Context, params *parameters.FindServiceParams) ([]*objects.RawService, error)
	Count(ctx context.Context, params *parameters.FindServiceParams) (int64, error)
	MaxPosition(ctx context.Context) (int, error)
}

type MysqlRawServiceRepository struct {
	conn         *mysql.Connection
	builderMaker *serviceBuilderMaker
}

func NewMysqlRawServiceRepository(conn *mysql.Connection) *MysqlRawServiceRepository {
	return &MysqlRawServiceRepository{
		conn:         conn,
		builderMaker: &serviceBuilderMaker{},
	}
}

func (r *MysqlRawServiceRepository) FindOne(ctx context.Context, params *parameters.FindServiceParams) (*objects.RawService, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	var row model.Services

	err = r.selectStatement(params).LIMIT(1).QueryContext(ctx, db, &row)

	if errors.Is(err, qrm.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, errs.Err(err)
	}

	return r.modelToRaw(row), nil
}

func (r *MysqlRawServiceRepository) FindMany(ctx context.Context, params *parameters.FindServiceParams) ([]*objects.RawService, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	var rows []model.Services

	err = r.selectStatement(params).QueryContext(ctx, db, &rows)

	if err != nil {
		return nil, errs.Err(err)
	}

	result := make([]*objects.RawService, 0, len(rows))

	for _, row := range rows {
		result = append(result, r.modelToRaw(row))
	}

	return result, nil
}

func (r *MysqlRawServiceRepository) Count(ctx context.Context, params *parameters.FindServiceParams) (int64, error) {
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

func (r *MysqlRawServiceRepository) MaxPosition(ctx context.Context) (int, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	query, args := jetmysql.SELECT(
		jetmysql.COALESCE(jetmysql.MAX(table.Services.Position), jetmysql.Int(0)),
	).FROM(table.Services).Sql()

	var maxPosition int

	if err := db.QueryRowContext(ctx, query, args...).Scan(&maxPosition); err != nil {
		return 0, errs.Err(err)
	}

	return maxPosition, nil
}

func (r *MysqlRawServiceRepository) selectStatement(params *parameters.FindServiceParams) jetmysql.SelectStatement {
	return r.builderMaker.make(
		jetmysql.SELECT(table.Services.AllColumns).FROM(table.Services),
		params,
	)
}

func (r *MysqlRawServiceRepository) countStatement(params *parameters.FindServiceParams) jetmysql.SelectStatement {
	filterParams := parameters.FindServiceParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.COUNT(jetmysql.STAR)).FROM(table.Services),
		&filterParams,
	)
}

func (r *MysqlRawServiceRepository) modelToRaw(row model.Services) *objects.RawService {
	return objects.NewRawService(
		int(row.ID),
		row.Name,
		row.UniqueKey,
		row.APIToken,
		int(row.Position),
		row.CreatedAt,
		row.UpdatedAt,
	)
}
