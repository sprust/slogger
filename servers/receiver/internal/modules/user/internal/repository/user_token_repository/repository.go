package user_token_repository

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

type UserTokenRepository interface {
	Create(ctx context.Context, params *parameters.CreateUserTokenParams) (int, error)
	Touch(ctx context.Context, token string, now time.Time, expiresAt time.Time) (bool, error)
	Delete(ctx context.Context, token string) error
	DeleteExpired(ctx context.Context, now time.Time) (int64, error)
	Exists(ctx context.Context, params *parameters.FindUserTokenParams) (bool, error)
}

type MysqlUserTokenRepository struct {
	conn         *mysql.Connection
	builderMaker *userTokenBuilderMaker
}

func NewMysqlUserTokenRepository(conn *mysql.Connection) *MysqlUserTokenRepository {
	return &MysqlUserTokenRepository{
		conn:         conn,
		builderMaker: &userTokenBuilderMaker{},
	}
}

func (r *MysqlUserTokenRepository) Create(ctx context.Context, params *parameters.CreateUserTokenParams) (int, error) {
	if params == nil {
		return 0, errs.Err(errors.New("create user token params is nil"))
	}

	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	row := model.UserTokens{
		UserID:     uint64(params.UserId()),
		TokenHash:  hashToken(params.Token()),
		CreatedAt:  params.Now().UTC(),
		LastUsedAt: params.Now().UTC(),
		ExpiresAt:  params.ExpiresAt().UTC(),
	}

	result, err := table.UserTokens.
		INSERT(table.UserTokens.MutableColumns).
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

// Touch pushes a session's expiry out only while the token is still active as of now.
func (r *MysqlUserTokenRepository) Touch(ctx context.Context, token string, now time.Time, expiresAt time.Time) (bool, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return false, errs.Err(err)
	}

	result, err := table.UserTokens.
		UPDATE(table.UserTokens.LastUsedAt, table.UserTokens.ExpiresAt).
		SET(
			jetmysql.TimestampT(now.UTC()),
			jetmysql.TimestampT(expiresAt.UTC()),
		).
		WHERE(
			table.UserTokens.TokenHash.EQ(jetmysql.String(hashToken(token))).
				AND(table.UserTokens.ExpiresAt.GT(jetmysql.TimestampT(now.UTC()))),
		).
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

func (r *MysqlUserTokenRepository) Delete(ctx context.Context, token string) error {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return errs.Err(err)
	}

	_, err = table.UserTokens.
		DELETE().
		WHERE(table.UserTokens.TokenHash.EQ(jetmysql.String(hashToken(token)))).
		ExecContext(ctx, db)

	if err != nil {
		return errs.Err(err)
	}

	return nil
}

func (r *MysqlUserTokenRepository) DeleteExpired(ctx context.Context, now time.Time) (int64, error) {
	db, err := r.conn.DB(ctx)

	if err != nil {
		return 0, errs.Err(err)
	}

	result, err := table.UserTokens.
		DELETE().
		WHERE(table.UserTokens.ExpiresAt.LT_EQ(jetmysql.TimestampT(now.UTC()))).
		ExecContext(ctx, db)

	if err != nil {
		return 0, errs.Err(err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return 0, errs.Err(err)
	}

	return affected, nil
}

func (r *MysqlUserTokenRepository) Exists(ctx context.Context, params *parameters.FindUserTokenParams) (bool, error) {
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

func (r *MysqlUserTokenRepository) existsStatement(params *parameters.FindUserTokenParams) jetmysql.SelectStatement {
	filterParams := parameters.FindUserTokenParams{}
	if params != nil {
		filterParams = *params
	}

	filterParams.Sort = nil
	filterParams.Limit = nil
	filterParams.Offset = nil

	return r.builderMaker.make(
		jetmysql.SELECT(jetmysql.Int(1)).FROM(table.UserTokens),
		&filterParams,
	).LIMIT(1)
}
