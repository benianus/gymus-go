package memberships

import (
	"time"

	"github.com/benianus/gymus-go/internal/database"
)

func ToMemberResponseDto(member database.GetAllMembersRow) MemberResponseDto {
	return MemberResponseDto{
		Id:            int(member.ID),
		FirstName:     member.FirstName,
		LastName:      member.LastName,
		Email:         member.Email,
		PhoneNumber:   member.PhoneNumber,
		Address:       member.Address,
		Birthdate:     member.Birthdate,
		PersonalPhoto: member.PersonalPhoto,
		EndDate:       member.EndDate,
		CreatedAt:     member.CreatedAt,
		UpdatedAt:     member.UpdatedAt,
		Active:        member.EndDate.After(time.Now()),
	}
}

func ToRecentChecksInResponseDto(
	member database.GetRecentChecksInMembersRow,
) RecentMemberChecksInDto {
	return RecentMemberChecksInDto{
		Id:             int(member.ID),
		FirstName:      member.FirstName,
		LastName:       member.LastName,
		PersonalPhoto:  member.PersonalPhoto,
		MembershipType: member.MembershipType,
		Status:         member.Status,
		CheckedInAt:    member.CheckedInAt,
	}
}
