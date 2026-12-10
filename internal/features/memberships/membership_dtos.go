package memberships

import (
	"mime/multipart"
	"time"
)

// requests
type RegisterMemberRequestDto struct {
	FirstName             string          `json:"first_name" validate:"required,min=3,max=25"`
	LastName              string          `json:"last_name" validate:"required,min=3,max=25"`
	Email                 string          `json:"email" validate:"required,email"`
	PhoneNumber           string          `json:"phone_number" validate:"required,max=25"`
	Address               string          `json:"address" validate:"required"`
	Birthdate             time.Time       `json:"birthdate" validate:"required,past_or_present"`
	MedicalCertificate    multipart.File  `json:"medical_certificate" validate:"required"`
	BirthCertificate      multipart.File  `json:"birth_certificate" validate:"required"`
	PersonalPhoto         multipart.File  `json:"personal_photo" validate:"required"`
	ParentalAuthorization *multipart.File `json:"parental_authorization"`
	MembershipType        string          `json:"membership_type" validate:"required"`
}

func (dto *RegisterMemberRequestDto) Age() int {
	return time.Now().Year() - dto.Birthdate.Year()
}

type UpdateMemberRequestDto struct {
	Email                 string          `json:"email" validate:"required,email"`
	PhoneNumber           string          `json:"phone_number" validate:"required,max=25"`
	Address               string          `json:"address" validate:"required"`
	Birthdate             time.Time       `json:"birthdate" validate:"required,past_or_present"`
	MedicalCertificate    multipart.File  `json:"medical_certificate" validate:"required"`
	BirthCertificate      multipart.File  `json:"birth_certificate" validate:"required"`
	PersonalPhoto         multipart.File  `json:"personal_photo" validate:"required"`
	ParentalAuthorization *multipart.File `json:"parental_authorization"`
	MembershipType        string          `json:"membership_type" validate:"required"`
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
