package repository

import (
	"context"
	"errors"

	jetmysql "github.com/go-jet/jet/v2/mysql"
	"github.com/go-jet/jet/v2/qrm"

	"slogger/internal/modules/mcp/internal/objects"
	"slogger/internal/modules/mcp/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type RawMcpRepository interface {
	FindOne(ctx context.Context, params *parameters.FindMcpParams) (*objects.RawMcp, error)
	FindMany(ctx context.Context, params *parameters.FindMcpParams) ([]*objects.RawMcp, error)
	Count(ctx context.Context, params *parameters.FindMcpParams) (int64, error)
}

type MysqlRawMcpRepository struct {
	conn         *mysql.Connection
	builderMaker *mcpBuilderMaker
}

func NewMysqlRawMcpRepository(conn *mysql.Connection) *MysqlRawMcpRepository {
	return &MysqlRawMcpRepository{
		conn:         conn,
		builderMaker: &mcpBuilderMaker{},
	}
}

func (r *MysqlRawMcpRepository) FindOne(
	ctx context.Context,
	params *parameters.FindMcpParams,
) (*objects.RawMcp, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	stmt := r.builderMaker.make(
		jetmysql.SELECT(table.Mcps.AllColumns).FROM(table.Mcps),
		params,
	).LIMIT(1)

	var dest model.Mcps

	err = stmt.QueryContext(ctx, db, &dest)

	if errors.Is(err, qrm.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, errs.Err(err)
	}

	return modelToRaw(dest), nil
}

func (r *MysqlRawMcpRepository) FindMany(
	ctx context.Context,
	params *parameters.FindMcpParams,
) ([]*objects.RawMcp, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	stmt := r.builderMaker.make(
		jetmysql.SELECT(table.Mcps.AllColumns).FROM(table.Mcps),
		params,
	)

	var dest []model.Mcps

	if err := stmt.QueryContext(ctx, db, &dest); err != nil {
		return nil, errs.Err(err)
	}

	items := make([]*objects.RawMcp, 0, len(dest))

	for _, row := range dest {
		items = append(items, modelToRaw(row))
	}

	return items, nil
}

func (r *MysqlRawMcpRepository) Count(
	ctx context.Context,
	params *parameters.FindMcpParams,
) (int64, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	filterParams := parameters.FindMcpParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	stmt := r.builderMaker.make(
		jetmysql.SELECT(jetmysql.COUNT(jetmysql.STAR).AS("total")).FROM(table.Mcps),
		&filterParams,
	)

	query, args := stmt.Sql()

	var total int64

	if err := db.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return 0, errs.Err(err)
	}

	return total, nil
}

func modelToRaw(row model.Mcps) *objects.RawMcp {
	return objects.NewRawMcp(
		int(row.ID),
		row.Name,
		row.Token,
		row.Enabled,
		int64(row.RequestsCount),
		row.LastUsedAt,
		row.CreatedAt,
		row.UpdatedAt,
	)
}
