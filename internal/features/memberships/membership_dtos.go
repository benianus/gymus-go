package memberships

import (
	"mime/multipart"
	"time"

	"github.com/benianus/gymus-go/internal/helpers"
)

// requests
type RegisterMemberRequestDto struct {
	FirstName             string                `form:"first_name" validate:"required,min=3,max=25"`
	LastName              string                `form:"last_name" validate:"required,min=3,max=25"`
	Email                 string                `form:"email" validate:"required,email"`
	PhoneNumber           string                `form:"phone_number" validate:"required,max=25"`
	Address               string                `form:"address" validate:"required"`
	Birthdate             string                `form:"birthdate" validate:"required"`
	MembershipType        string                `form:"membership_type" validate:"required"`
	MedicalCertificate    multipart.FileHeader  `form:"medical_certificate" validate:"required"`
	BirthCertificate      multipart.FileHeader  `form:"birth_certificate" validate:"required"`
	PersonalPhoto         multipart.FileHeader  `form:"personal_photo" validate:"required"`
	ParentalAuthorization *multipart.FileHeader `form:"parental_authorization" `
}

func (dto *RegisterMemberRequestDto) Age() (uint8, error) {
	birthdate, err := helpers.ParseDate(dto.Birthdate)
	if err != nil {
		return 0, err
	}
	return uint8(time.Now().Year() - birthdate.Year()), nil
}

type UpdateMemberRequestDto struct {
	Email                 string                `form:"email" validate:"required,email"`
	PhoneNumber           string                `form:"phone_number" validate:"required,max=25"`
	Address               string                `form:"address" validate:"required"`
	MedicalCertificate    multipart.FileHeader  `form:"medical_certificate" validate:"required"`
	BirthCertificate      multipart.FileHeader  `form:"birth_certificate" validate:"required"`
	PersonalPhoto         multipart.FileHeader  `form:"personal_photo" validate:"required"`
	ParentalAuthorization *multipart.FileHeader `form:"parental_authorization"`
	MembershipType        string                `form:"membership_type" validate:"required"`
}

// responses
type MemberCardResponseDto struct {
	MemberCardId  int       `json:"member_card_id"`
	MemberId      int       `json:"member_id"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	Birthdate     time.Time `json:"birthdate"`
	JoinDate      time.Time `json:"join_date"`
	StartDate     time.Time `json:"start_date"`
	EndDate       time.Time `json:"end_date"`
	PersonalPhoto string    `json:"personal_photo"`
	CheckDate     time.Time `json:"check_date"`
	LastRenewal   time.Time `json:"last_renewal"`
	Active        bool      `json:"active"`
	Checked       bool      `json:"checked"`
}

type MemberResponseDto struct {
	Id            int       `json:"id"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	Email         string    `json:"email"`
	PhoneNumber   string    `json:"phone_number"`
	Address       string    `json:"address"`
	Birthdate     time.Time `json:"birthdate"`
	PersonalPhoto string    `json:"personal_photo"`
	EndDate       time.Time `json:"end_date"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Active        bool      `json:"active"`
}

type RecentMemberChecksInDto struct {
	Id             int       `json:"id"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	PersonalPhoto  string    `json:"personal_photo"`
	MembershipType string    `json:"membership_type"`
	Status         bool      `json:"status"`
	CheckedInAt    time.Time `json:"checked_in_at"`
}
