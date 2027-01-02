package users

import (
	"context"
	"errors"
	"time"

	"github.com/benianus/gymus-go/internal/auth"
	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/database"
	"github.com/benianus/gymus-go/internal/helpers"
	"github.com/jackc/pgx/v5/pgtype"
)

type IAuthService interface {
	Login()
	Register()
	Refresh()
	Logout()
}

type AuthService struct {
	cfg *config.ApiConfig
}

func NewAuthService(cfg *config.ApiConfig) *AuthService {
	return &AuthService{
		cfg: cfg,
	}
}

func (s *AuthService) login(req LoginRequestDto, ctx context.Context) (*AuthResponseDto, error) {
	queries := s.cfg.Queries

	user, err := queries.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}

	if user.Username != req.Username {
		return nil, errors.New("invalid credentials!")
	}

	isValid, err := auth.CheckPasswordHash(req.Password, user.Password)
	if err != nil {
		return nil, err
	}

	if !isValid {
		return nil, errors.New("invalid credentials!")
	}

	// generate tokens
	accessToken, err := auth.MakeJwt(int(user.ID), s.cfg.EnvVar.SecretKey, time.Hour)
	if err != nil {
		return nil, err
	}

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		return nil, err
	}

	// save refresh token
	savedRefToken, err := s.cfg.Queries.SaveRefreshToken(ctx, database.SaveRefreshTokenParams{
		Token: refreshToken,
		CreatedAt: pgtype.Timestamp{
			Time:             time.Now(),
			InfinityModifier: 0,
			Valid:            true,
		},
		UpdatedAt: pgtype.Timestamp{
			Time:             time.Now(),
			InfinityModifier: 0,
			Valid:            true,
		},
		UserID: user.ID,
		RevokedAt: pgtype.Timestamp{
			Time:             time.Time{},
			InfinityModifier: 0,
			Valid:            false,
		},
		ExpiresAt: pgtype.Timestamp{
			Time:             time.Now().Add(time.Hour * 24 * 7),
			InfinityModifier: 0,
			Valid:            isValid,
		},
	})
	if err != nil {
		return nil, err
	}

	// return response to handler
	return &AuthResponseDto{
		Username:     user.Username,
		Role:         user.Role,
		ExpiresIn:    savedRefToken.ExpiresAt.Time.UnixMilli(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) register(registerRequestDto RegisterRequestDto, ctx context.Context) (*AuthResponseDto, error) {

	queries := s.cfg.Queries

	// save the password hashed
	hasehdPassword, err := auth.HashPassword(registerRequestDto.Password)
	if err != nil {
		return nil, err
	}

	savedUser, err := queries.CreateUser(ctx, database.CreateUserParams{
		Username: registerRequestDto.Username,
		Password: hasehdPassword,
		Role:     helpers.OWNER,
		CreatedAt: pgtype.Timestamp{
			Time:             time.Now(),
			InfinityModifier: 0,
			Valid:            true,
		},
		UpdatedAt: pgtype.Timestamp{
			Time:             time.Now(),
			InfinityModifier: 0,
			Valid:            true,
		},
	})
	if err != nil {
		return nil, err
	}

	accessToken, err := auth.MakeJwt(int(savedUser.ID), s.cfg.EnvVar.SecretKey, time.Hour)
	if err != nil {
		return nil, err
	}

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		return nil, err
	}

	refToken, err := queries.SaveRefreshToken(ctx, database.SaveRefreshTokenParams{
		Token: refreshToken,
		CreatedAt: pgtype.Timestamp{
			Time:             time.Now(),
			InfinityModifier: 0,
			Valid:            true,
		},
		UpdatedAt: pgtype.Timestamp{
			Time:             time.Now(),
			InfinityModifier: 0,
			Valid:            true,
		},
		UserID: savedUser.ID,
		ExpiresAt: pgtype.Timestamp{
			Time:             time.Now(),
			InfinityModifier: 0,
			Valid:            true,
		},
		RevokedAt: pgtype.Timestamp{
			Time:             time.Time{},
			InfinityModifier: 0,
			Valid:            false,
		},
	})
	if err != nil {
		return nil, err
	}

	return &AuthResponseDto{
		Username:     savedUser.Username,
		Role:         savedUser.Role,
		ExpiresIn:    refToken.ExpiresAt.Time.UnixMilli(),
		AccessToken:  accessToken,
		RefreshToken: refToken.Token,
	}, nil
}

func (s *AuthService) refresh(refreshRequestDto RefreshRequestDto, ctx context.Context) (*RefreshResponseDto, error) {
	user, err := s.cfg.Queries.GetUserByUsername(ctx, refreshRequestDto.Username)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.cfg.Queries.GetRefreshTokenByUserId(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	if refreshToken.RevokedAt.Valid || refreshToken.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("ivalid token!")
	}

	accessToken, err := auth.MakeJwt(int(user.ID), s.cfg.EnvVar.SecretKey, time.Hour)
	if err != nil {
		return nil, err
	}

	return &RefreshResponseDto{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *AuthService) logout(logoutRequestDto LogoutRequestDto, ctx context.Context) (string, error) {
	user, err := s.cfg.Queries.GetUserByUsername(ctx, logoutRequestDto.Username)
	if err != nil {
		return helpers.LOGOUT_MESSAGE, err
	}

	refreshToken, err := s.cfg.Queries.GetRefreshTokenByUserId(ctx, user.ID)
	if err != nil {
		return helpers.LOGOUT_MESSAGE, err
	}

	if refreshToken.RevokedAt.Valid || refreshToken.ExpiresAt.Time.Before(time.Now()) {
		return helpers.LOGOUT_MESSAGE, errors.New(helpers.LOGOUT_MESSAGE)
	}

	if err := s.cfg.Queries.RevokeRefreshToken(ctx, refreshToken.Token); err != nil {
		return helpers.LOGOUT_MESSAGE, err
	}

	return helpers.LOGOUT_MESSAGE, nil
}
