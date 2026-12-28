package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/mcp/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type McpRepository interface {
	Create(ctx context.Context, params *parameters.CreateMcpParams) (int, error)
	Update(ctx context.Context, params *parameters.UpdateMcpParams) error
	UpdateToken(ctx context.Context, id int, token string) error
	Delete(ctx context.Context, id int) (bool, error)
	Exists(ctx context.Context, params *parameters.FindMcpParams) (bool, error)
}

type MysqlMcpRepository struct {
	conn         *mysql.Connection
	builderMaker *mcpBuilderMaker
}

func NewMysqlMcpRepository(conn *mysql.Connection) *MysqlMcpRepository {
	return &MysqlMcpRepository{
		conn:         conn,
		builderMaker: &mcpBuilderMaker{},
	}
}

func (r *MysqlMcpRepository) Create(ctx context.Context, params *parameters.CreateMcpParams) (int, error) {
	if params == nil {
		return 0, errs.Err(errors.New("create mcp params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	now := time.Now().UTC()

	row := model.Mcps{
		Name:          params.Name(),
		Token:         params.Token(),
		Enabled:       params.Enabled(),
		RequestsCount: 0,
		CreatedAt:     &now,
		UpdatedAt:     &now,
	}

	result, err := table.Mcps.
		INSERT(table.Mcps.MutableColumns).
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

func (r *MysqlMcpRepository) Update(ctx context.Context, params *parameters.UpdateMcpParams) error {
	if params == nil {
		return errs.Err(errors.New("update mcp params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return errs.Err(err)
	}

	now := time.Now().UTC()

	_, err = table.Mcps.
		UPDATE(table.Mcps.Name, table.Mcps.Enabled, table.Mcps.UpdatedAt).
		SET(
			jetmysql.String(params.Name()),
			jetmysql.Bool(params.Enabled()),
			jetmysql.TimestampT(now),
		).
		WHERE(table.Mcps.ID.EQ(jetmysql.Int64(int64(params.Id())))).
		ExecContext(ctx, db)

	if err != nil {
		return errs.Err(err)
	}

	return nil
}

func (r *MysqlMcpRepository) UpdateToken(ctx context.Context, id int, token string) error {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return errs.Err(err)
	}

	now := time.Now().UTC()

	_, err = table.Mcps.
		UPDATE(table.Mcps.Token, table.Mcps.UpdatedAt).
		SET(
			jetmysql.String(token),
			jetmysql.TimestampT(now),
		).
		WHERE(table.Mcps.ID.EQ(jetmysql.Int64(int64(id)))).
		ExecContext(ctx, db)

	if err != nil {
		return errs.Err(err)
	}

	return nil
}

func (r *MysqlMcpRepository) Delete(ctx context.Context, id int) (bool, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return false, errs.Err(err)
	}

	result, err := table.Mcps.
		DELETE().
		WHERE(table.Mcps.ID.EQ(jetmysql.Int64(int64(id)))).
		ExecContext(ctx, db)

	if err != nil {
		return false, errs.Err(err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return false, errs.Err(err)
	}

	return affected > 0, nil
}

func (r *MysqlMcpRepository) Exists(ctx context.Context, params *parameters.FindMcpParams) (bool, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return false, errs.Err(err)
	}

	filterParams := parameters.FindMcpParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	stmt := r.builderMaker.make(
		jetmysql.SELECT(jetmysql.Int(1)).FROM(table.Mcps),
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
