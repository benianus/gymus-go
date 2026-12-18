package memberships

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/database"
	"github.com/benianus/gymus-go/internal/helpers"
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

func (s *MembershipService) registerMemberhsip(
	r *http.Request,
	reqDto RegisterMemberRequestDto,
	userId int,
) error {
	/*
	 * get the request context
	 */
	ctx := r.Context()

	/*
	 * verify age
	 */

	age, err := reqDto.Age()
	if err != nil {
		return err
	}

	if age < 18 && reqDto.ParentalAuthorization == nil {
		return errors.New("age under 18, parental authorization required")
	}

	/*
	 * begin database transaction
	 */
	tx, err := s.cfg.Db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queries := s.cfg.Queries.WithTx(tx)

	birthdate, err := helpers.ParseDate(reqDto.Birthdate)
	if err != nil {
		return err
	}

	memberId, err := queries.CreateMember(ctx, database.CreateMemberParams{
		FirstName:   reqDto.FirstName,
		LastName:    reqDto.LastName,
		Birthdate:   birthdate,
		Email:       reqDto.Email,
		PhoneNumber: reqDto.PhoneNumber,
		Address:     reqDto.Address,
		CreatedBy:   int32(userId),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	})
	if err != nil {
		return err
	}

	// upload file in fiel system & store metadata in the database
	birthCertificare, medicalCertificate, personalPhoto, parentalAuthorization, err := uploadFiles(r)
	if err != nil {
		return err
	}

	if err := queries.SaveMemberDocument(ctx, database.SaveMemberDocumentParams{
		BirthCertificate:   birthCertificare,
		MedicalCertificate: medicalCertificate,
		PersonalPhoto:      personalPhoto,
		ParentalAuthorization: sql.NullString{
			String: parentalAuthorization,
			Valid:  true,
		},
		MemberID:  memberId,
		AddedBy:   int32(userId),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}); err != nil {
		return err
	}

	membershipTypeId, err := queries.GetMembershipTypeByName(ctx, reqDto.MembershipType)
	if err != nil {
		return err
	}

	membershipId, err := queries.CreateMembership(ctx, database.CreateMembershipParams{
		MemberID:         memberId,
		StartDate:        time.Now(),
		EndDate:          time.Now().Add(time.Hour * 24 * 30),
		MembershipTypeID: membershipTypeId,
		CreatedBy:        int32(userId),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	})
	if err != nil {
		return err
	}

	if err := queries.CreateMemberCard(ctx, database.CreateMemberCardParams{
		JoinDate:     time.Now(),
		MemberID:     memberId,
		MembershipID: membershipId,
		CreatedBy:    int32(userId),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (s *MembershipService) renewMembership(ctx context.Context, userId, memberId int) {}

func (s *MembershipService) recordAttandance(ctx context.Context, userId, memberId int) {}

func (s *MembershipService) updateMember(ctx context.Context, userId, memberId int) {}

func (s *MembershipService) deleteMember(ctx context.Context, userId, memberId int) {}

func uploadFiles(r *http.Request) (string, string, string, string, error) {
	birthCertificate, err := helpers.UploadFile(r, "birth_certificate")
	if err != nil {
		return "", "", "", "", nil
	}

	medicalCertificate, err := helpers.UploadFile(r, "medical_certificate")
	if err != nil {
		return "", "", "", "", nil
	}

	personalPhoto, err := helpers.UploadFile(r, "personal_photo")
	if err != nil {
		return "", "", "", "", nil
	}

	parentalAuthorization, err := helpers.UploadFile(r, "parental_authorization")
	if err != nil {
		return "", "", "", "", nil
	}

	return birthCertificate, medicalCertificate, personalPhoto, parentalAuthorization, nil
}
