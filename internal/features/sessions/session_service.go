package sessions

import (
	"context"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/database"
)

type SessionService struct {
	cfg *config.ApiConfig
}

func NewSessionService(cfg *config.ApiConfig) *SessionService {
	return &SessionService{
		cfg: cfg,
	}
}

func (s *SessionService) GetAllSessions(
	ctx context.Context,
	userId, limit, offset int,
) ([]database.GetAllSessionsRow, error) {
	return s.cfg.Queries.GetAllSessions(ctx, database.GetAllSessionsParams{
		CreatedBy: int32(userId),
		Limit:     int32(limit),
		Offset:    int32(offset),
	})
}

func (s *SessionService) CreateSession(
	ctx context.Context,
	reqDto RegisterSessionRequestDto,
) error {
	return s.cfg.Queries.CreateSession(ctx, database.CreateSessionParams{
		FullName:  reqDto.FullName,
		Name:      reqDto.SessionType,
		CreatedBy: int32(s.cfg.UserId),
	})
}
