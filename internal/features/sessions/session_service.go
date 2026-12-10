package sessions

import (
	"context"

	"github.com/benianus/gymus-go/internal/config"
)

type SessionService struct {
	cfg *config.ApiConfig
}

func NewSessionService(cfg *config.ApiConfig) *SessionService {
	return &SessionService{
		cfg: cfg,
	}
}

func (s *SessionService) GetAllSessions(ctx context.Context) {}

func (s *SessionService) CreateSession(ctx context.Context) {}
