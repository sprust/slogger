package userCron

import (
	"context"
	"log/slog"
)

func (s *Schedules) clearExpiredTokens(ctx context.Context) error {
	deleted, err := s.deleteExpiredUserTokensAction.Handle(ctx)
	if err != nil {
		return err
	}

	slog.Info("expired user sessions deleted", "deleted", deleted)

	return nil
}
