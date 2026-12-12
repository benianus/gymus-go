package memberships

import (
	"context"
	"errors"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/database"
)

type MembershipService struct {
	cfg *config.ApiConfig
}

func NewMembershipService(cfg *config.ApiConfig) *MembershipService {
	return &MembershipService{
		cfg: cfg,
	}
}

func (s *MembershipService) getAllMembers(
	limit int,
	offset int,
	userId int,
	ctx context.Context,
) ([]database.GetAllMembersRow, error) {
	return s.cfg.Queries.GetAllMembers(
		ctx,
		database.GetAllMembersParams{
			ID:     int32(userId),
			Limit:  int32(limit),
			Offset: int32(offset),
		},
	)
}

func (s *MembershipService) getMemberCard(
	userId int,
	memberId int,
	ctx context.Context,
) (database.GetMemberCardRow, error) {
	return s.cfg.Queries.GetMemberCard(ctx, database.GetMemberCardParams{
		MemberID: int32(memberId),
		ID:       int32(userId),
	})
}

func (s *MembershipService) getRecentChecksInMembers(
	ctx context.Context,
	userId int,
) ([]database.GetRecentChecksInMembersRow, error) {
	return s.cfg.Queries.GetRecentChecksInMembers(ctx, int32(userId))
}

func (s *MembershipService) registerMemberhsip(reqDto RegisterMemberRequestDto) error {
	if reqDto.Age() < 18 {
		return errors.New("age under 18, you need parental authorization")
	}

	return nil
}

func (s *MembershipService) renewMembership() {}

func (s *MembershipService) recordAttandance() {}

func (s *MembershipService) updateMember() {}

func (s *MembershipService) deleteMember() {}
