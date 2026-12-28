package user_token_repository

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

type RawUserTokenRepository interface {
	FindOne(ctx context.Context, params *parameters.FindUserTokenParams) (*objects.RawUserToken, error)
	FindMany(ctx context.Context, params *parameters.FindUserTokenParams) ([]*objects.RawUserToken, error)
	Count(ctx context.Context, params *parameters.FindUserTokenParams) (int64, error)
}

type MysqlRawUserTokenRepository struct {
	conn         *mysql.Connection
	builderMaker *userTokenBuilderMaker
}

func NewMysqlRawUserTokenRepository(conn *mysql.Connection) *MysqlRawUserTokenRepository {
	return &MysqlRawUserTokenRepository{
		conn:         conn,
		builderMaker: &userTokenBuilderMaker{},
	}
}

func (r *MysqlRawUserTokenRepository) FindOne(ctx context.Context, params *parameters.FindUserTokenParams) (*objects.RawUserToken, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	var row model.UserTokens

	err = r.selectStatement(params).LIMIT(1).QueryContext(ctx, db, &row)

	if errors.Is(err, qrm.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, errs.Err(err)
	}

	return r.modelToRaw(row), nil
}

func (r *MysqlRawUserTokenRepository) FindMany(ctx context.Context, params *parameters.FindUserTokenParams) ([]*objects.RawUserToken, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return nil, errs.Err(err)
	}

	var rows []model.UserTokens

	err = r.selectStatement(params).QueryContext(ctx, db, &rows)

	if err != nil {
		return nil, errs.Err(err)
	}

	result := make([]*objects.RawUserToken, 0, len(rows))

	for _, row := range rows {
		result = append(result, r.modelToRaw(row))
	}

	return result, nil
}

func (r *MysqlRawUserTokenRepository) Count(ctx context.Context, params *parameters.FindUserTokenParams) (int64, error) {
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

func (r *MysqlRawUserTokenRepository) selectStatement(params *parameters.FindUserTokenParams) jetmysql.SelectStatement {
	return r.builderMaker.make(
		jetmysql.SELECT(table.UserTokens.AllColumns).FROM(table.UserTokens),
		params,
	)
}

func (r *MysqlRawUserTokenRepository) countStatement(params *parameters.FindUserTokenParams) jetmysql.SelectStatement {
	filterParams := parameters.FindUserTokenParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.COUNT(jetmysql.STAR)).FROM(table.UserTokens),
		&filterParams,
	)
}

func (r *MysqlRawUserTokenRepository) modelToRaw(row model.UserTokens) *objects.RawUserToken {
	return objects.NewRawUserToken(
		int(row.ID),
		int(row.UserID),
		row.TokenHash,
		row.CreatedAt,
		row.LastUsedAt,
		row.ExpiresAt,
	)
}
