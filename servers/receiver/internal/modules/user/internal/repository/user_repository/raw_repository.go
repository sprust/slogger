package user_repository

import (
	"context"
	"errors"

	jetmysql "github.com/go-jet/jet/v2/mysql"
	"github.com/go-jet/jet/v2/qrm"

	"slogger/internal/modules/user/internal/objects"
	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/model"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
)

type RawUserRepository interface {
	FindOne(ctx context.Context, params *parameters.FindUserParams) (*objects.RawUser, error)
	FindMany(ctx context.Context, params *parameters.FindUserParams) ([]*objects.RawUser, error)
	Count(ctx context.Context, params *parameters.FindUserParams) (int64, error)
}

type MysqlRawUserRepository struct {
	conn         *mysql.Connection
	builderMaker *userBuilderMaker
}

func NewMysqlRawUserRepository(conn *mysql.Connection) *MysqlRawUserRepository {
	return &MysqlRawUserRepository{
		conn:         conn,
		builderMaker: &userBuilderMaker{},
	}
}

func (r *MysqlRawUserRepository) FindOne(ctx context.Context, params *parameters.FindUserParams) (*objects.RawUser, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	var row model.Users

	err = r.selectStatement(params).LIMIT(1).QueryContext(ctx, db, &row)

	if errors.Is(err, qrm.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, errs.Err(err)
	}

	return r.modelToRaw(row), nil
}

func (r *MysqlRawUserRepository) FindMany(ctx context.Context, params *parameters.FindUserParams) ([]*objects.RawUser, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	var rows []model.Users

	err = r.selectStatement(params).QueryContext(ctx, db, &rows)

	if err != nil {
		return nil, errs.Err(err)
	}

	result := make([]*objects.RawUser, 0, len(rows))

	for _, row := range rows {
		result = append(result, r.modelToRaw(row))
	}

	return result, nil
}

func (r *MysqlRawUserRepository) Count(ctx context.Context, params *parameters.FindUserParams) (int64, error) {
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

func (r *MysqlRawUserRepository) selectStatement(params *parameters.FindUserParams) jetmysql.SelectStatement {
	return r.builderMaker.make(
		jetmysql.SELECT(table.Users.AllColumns).FROM(table.Users),
		params,
	)
}

func (r *MysqlRawUserRepository) countStatement(params *parameters.FindUserParams) jetmysql.SelectStatement {
	filterParams := parameters.FindUserParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.COUNT(jetmysql.STAR)).FROM(table.Users),
		&filterParams,
	)
}

func (r *MysqlRawUserRepository) modelToRaw(row model.Users) *objects.RawUser {
	return objects.NewRawUser(
		int(row.ID),
		row.FirstName,
		row.LastName,
		row.Email,
		row.EmailVerifiedAt,
		row.Password,
		row.CreatedAt,
		row.UpdatedAt,
	)
}
