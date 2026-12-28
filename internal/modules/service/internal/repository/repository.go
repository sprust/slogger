package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type ServiceRepository interface {
	Create(ctx context.Context, params *parameters.CreateServiceParams) (int, error)
	Update(ctx context.Context, params *parameters.UpdateServiceParams) error
	UpdatePositions(ctx context.Context, ids []int) error
	Exists(ctx context.Context, params *parameters.FindServiceParams) (bool, error)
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

func (r *MysqlServiceRepository) Create(ctx context.Context, params *parameters.CreateServiceParams) (int, error) {
	if params == nil {
		return 0, errs.Err(errors.New("create service params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	now := time.Now().UTC()

	row := model.Services{
		Name:      params.Name(),
		UniqueKey: params.UniqueKey(),
		APIToken:  params.ApiToken(),
		Position:  uint32(params.Position()),
		CreatedAt: &now,
		UpdatedAt: &now,
	}

	result, err := table.Services.
		INSERT(table.Services.MutableColumns).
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

func (r *MysqlServiceRepository) Update(ctx context.Context, params *parameters.UpdateServiceParams) error {
	if params == nil {
		return errs.Err(errors.New("update service params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return errs.Err(err)
	}

	now := time.Now().UTC()

	_, err = table.Services.
		UPDATE(
			table.Services.Name,
			table.Services.UniqueKey,
			table.Services.UpdatedAt,
		).
		SET(
			jetmysql.String(params.Name()),
			jetmysql.String(params.UniqueKey()),
			jetmysql.TimestampT(now),
		).
		WHERE(table.Services.ID.EQ(jetmysql.Int(int64(params.Id())))).
		ExecContext(ctx, db)

	if err != nil {
		return errs.Err(err)
	}

	return nil
}

func (r *MysqlServiceRepository) UpdatePositions(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}

	return r.conn.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		for index, id := range ids {
			_, err := table.Services.
				UPDATE(table.Services.Position).
				SET(jetmysql.Int(int64(index+1))).
				WHERE(table.Services.ID.EQ(jetmysql.Int(int64(id)))).
				ExecContext(ctx, tx)

			if err != nil {
				return errs.Err(err)
			}
		}

		return nil
	})
}

func (r *MysqlServiceRepository) Exists(ctx context.Context, params *parameters.FindServiceParams) (bool, error) {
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

func (r *MysqlServiceRepository) existsStatement(params *parameters.FindServiceParams) jetmysql.SelectStatement {
	filterParams := parameters.FindServiceParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.Int(1)).FROM(table.Services),
		&filterParams,
	).LIMIT(1)
}
