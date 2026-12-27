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

	/*
	 * parse time from string
	 */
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
	documents, err := helpers.UploadFiles(r)
	if err != nil {
		return err
	}

	if err := queries.SaveMemberDocument(ctx, database.SaveMemberDocumentParams{
		BirthCertificate:   documents[helpers.BIRTH_CERTIFICATE],
		MedicalCertificate: documents[helpers.MEDICAL_CERTIFICATE],
		PersonalPhoto:      documents[helpers.PERSONAL_PHOTO],
		ParentalAuthorization: sql.NullString{
			String: documents[helpers.PARENTAL_AUTHORIZATION],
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
		/*
		 * delete files if commit not closed
		 */
		if err := helpers.DeleteFiles(documents); err != nil {
			return err
		}

		return err
	}

	return nil
}

func (s *MembershipService) renewMembership(ctx context.Context, userId, memberId int) error {
	endDate, err := s.cfg.Queries.GetMembershipEndDate(ctx, database.GetMembershipEndDateParams{
		MemberID:  int32(memberId),
		CreatedBy: int32(userId),
	})
	if err != nil {
		return err
	}

	/*
	 * check if the membership already active
	 */
	if endDate.After(time.Now()) {
		return errors.New("membership already active")
	}

	return s.cfg.Queries.RenewMembership(ctx, database.RenewMembershipParams{
		StartDate: time.Now(),
		EndDate:   time.Now().Add(time.Hour * 24 * 30),
		MemberID:  int32(memberId),
		CreatedBy: int32(userId),
	})
}

func (s *MembershipService) recordAttandance(ctx context.Context, userId, memberId int) error {
	checkDate, err := s.cfg.Queries.GetMemberCheckDate(ctx, database.GetMemberCheckDateParams{
		MemberID:  int32(memberId),
		CreatedBy: int32(userId),
	})
	if err != nil {
		return err
	}

	/**
	 * check if the member is already checked in today
	 */
	if checkDate.Format(time.DateOnly) == time.Now().Format(time.DateOnly) {
		return errors.New("member already checked in!")
	}

	return s.cfg.Queries.RecordAttendance(ctx, database.RecordAttendanceParams{
		CheckedDate: time.Now(),
		MemberID:    int32(memberId),
		CreatedBy:   int32(userId),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	})
}

func (s *MembershipService) updateMember(
	r *http.Request,
	reqDto UpdateMemberRequestDto,
	userId, memberId int,
) error {
	ctx := r.Context()
	tx, err := s.cfg.Db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queries := s.cfg.Queries.WithTx(tx)

	/*
	 * get old to delete in case the update succeed
	 */
	oldDocuments, err := queries.GetMemberDocumentsByMemberId(ctx, database.GetMemberDocumentsByMemberIdParams{
		MemberID: int32(memberId),
		AddedBy:  int32(userId),
	})
	if err != nil {
		return err
	}

	if err := queries.UpdateMember(ctx, database.UpdateMemberParams{
		Email:       reqDto.Email,
		PhoneNumber: reqDto.PhoneNumber,
		Address:     reqDto.Address,
		UpdatedAt:   time.Now(),
		ID:          int32(memberId),
		CreatedBy:   int32(userId),
	}); err != nil {
		return err
	}

	// upload files to file system
	documents, err := helpers.UploadFiles(r)
	if err != nil {
		return err
	}

	if err := queries.UpdateMemberDocuments(ctx, database.UpdateMemberDocumentsParams{
		MedicalCertificate: documents[helpers.MEDICAL_CERTIFICATE],
		BirthCertificate:   documents[helpers.BIRTH_CERTIFICATE],
		PersonalPhoto:      documents[helpers.PERSONAL_PHOTO],
		ParentalAuthorization: sql.NullString{
			String: documents[helpers.PARENTAL_AUTHORIZATION],
			Valid:  true,
		},
		UpdatedAt: time.Now().UTC(),
		MemberID:  int32(memberId),
		AddedBy:   int32(userId),
	}); err != nil {
		return err
	}

	if err := queries.UpdateMembershipType(ctx, database.UpdateMembershipTypeParams{
		Name:      reqDto.MembershipType,
		UpdatedAt: time.Now().UTC(),
		MemberID:  int32(memberId),
		CreatedBy: int32(userId),
	}); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		if err := helpers.DeleteFiles(documents); err != nil {
			return err
		}
		return err
	}

	/*
	 * delete old files form disk if update succeed
	 */
	if err := deleteOldDocuments(oldDocuments); err != nil {
		return err
	}

	return nil
}

func (s *MembershipService) deleteMember(ctx context.Context, userId, memberId int) error {
	oldDocuments, err := s.cfg.Queries.GetMemberDocumentsByMemberId(
		ctx,
		database.GetMemberDocumentsByMemberIdParams{
			MemberID: int32(memberId),
			AddedBy:  int32(userId),
		},
	)
	if err != nil {
		return err
	}

	/**
	 * if not deletion not succeed don't delete documents from disk
	 */
	if err := s.cfg.Queries.DeleteMember(ctx, database.DeleteMemberParams{
		ID:        int32(memberId),
		CreatedBy: int32(userId),
	}); err != nil {
		return err
	}

	/*
	* if succeed delete them
	* then return nil
	 */

	if err := deleteOldDocuments(oldDocuments); err != nil {
		return err
	}

	return nil
}

func deleteOldDocuments(oldDocuments database.GetMemberDocumentsByMemberIdRow) error {
	documentsMap := map[string]string{
		helpers.MEDICAL_CERTIFICATE:    oldDocuments.MedicalCertificate,
		helpers.BIRTH_CERTIFICATE:      oldDocuments.BirthCertificate,
		helpers.PERSONAL_PHOTO:         oldDocuments.PersonalPhoto,
		helpers.PARENTAL_AUTHORIZATION: oldDocuments.ParentalAuthorization.String,
	}

	if err := helpers.DeleteFiles(documentsMap); err != nil {
		return err
	}

	return nil
}
