package sessions

import (
	"github.com/benianus/gymus-go/internal/database"
)

func ToSessionResponseDto(session database.GetAllSessionsRow) SessionResponseDto {
	return SessionResponseDto{
		Id:          int(session.ID),
		FullName:    session.FullName,
		SessionType: session.SessionType,
		CreatedAt:   session.CreatedAt.Time,
		UpdatedAt:   session.UpdatedAt.Time,
	}
}
