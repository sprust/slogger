package user_repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	jetmysql "github.com/go-jet/jet/v2/mysql"

	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type UserRepository interface {
	Create(ctx context.Context, params *parameters.CreateUserParams) (int, error)
	UpdateName(ctx context.Context, params *parameters.UpdateUserParams) error
	Exists(ctx context.Context, params *parameters.FindUserParams) (bool, error)
}

type MysqlUserRepository struct {
	conn         *mysql.Connection
	builderMaker *userBuilderMaker
}

func NewMysqlUserRepository(conn *mysql.Connection) *MysqlUserRepository {
	return &MysqlUserRepository{
		conn:         conn,
		builderMaker: &userBuilderMaker{},
	}
}

func (r *MysqlUserRepository) Create(ctx context.Context, params *parameters.CreateUserParams) (int, error) {
	if params == nil {
		return 0, errs.Err(errors.New("create user params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	now := time.Now().UTC()

	row := model.Users{
		FirstName: params.FirstName(),
		LastName:  params.LastName(),
		Email:     params.Email(),
		Password:  params.Password(),
		CreatedAt: &now,
		UpdatedAt: &now,
	}

	result, err := table.Users.
		INSERT(table.Users.MutableColumns).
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

func (r *MysqlUserRepository) UpdateName(ctx context.Context, params *parameters.UpdateUserParams) error {
	if params == nil {
		return errs.Err(errors.New("update user params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return errs.Err(err)
	}

	now := time.Now().UTC()

	var lastNameExpr jetmysql.Expression = jetmysql.NULL
	if params.LastName() != nil {
		lastNameExpr = jetmysql.String(*params.LastName())
	}

	_, err = table.Users.
		UPDATE(table.Users.FirstName, table.Users.LastName, table.Users.UpdatedAt).
		SET(
			jetmysql.String(params.FirstName()),
			lastNameExpr,
			jetmysql.TimestampT(now),
		).
		WHERE(table.Users.ID.EQ(jetmysql.Int64(int64(params.Id())))).
		ExecContext(ctx, db)

	if err != nil {
		return errs.Err(err)
	}

	return nil
}

func (r *MysqlUserRepository) Exists(ctx context.Context, params *parameters.FindUserParams) (bool, error) {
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

func (r *MysqlUserRepository) existsStatement(params *parameters.FindUserParams) jetmysql.SelectStatement {
	filterParams := parameters.FindUserParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.Int(1)).FROM(table.Users),
		&filterParams,
	).LIMIT(1)
}
