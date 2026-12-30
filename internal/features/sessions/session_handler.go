package sessions

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"

	"github.com/benianus/gymus-go/internal/dtos"
	"github.com/benianus/gymus-go/internal/helpers"
	"github.com/go-playground/validator/v10"
)

type SessionHandler struct {
	service  *SessionService
	validate *validator.Validate
}

func NewSessionHandler(s *SessionService, v *validator.Validate) *SessionHandler {
	return &SessionHandler{
		service:  s,
		validate: v,
	}
}

func (h *SessionHandler) getAllSessions(w http.ResponseWriter, r *http.Request) {
	/*
	 *
	 */
	page, limit, offset, err := helpers.PageRequest(r.URL.Query())
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	/*
	 * call service layer
	 */
	sessions, err := h.service.GetAllSessions(r.Context(), h.service.cfg.UserId, limit, offset)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusInternalServerError, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// map to response dto
	sessionsDto := []SessionResponseDto{}
	for _, session := range sessions {
		sessionsDto = append(sessionsDto, ToSessionResponseDto(session))
	}

	// map response to paged response
	totalItems := helpers.GetTotalItems(sessions)
	pagedResponse := helpers.ToPagedResponse(sessionsDto, totalItems, page, limit)

	// return responset to client
	slog.Info("get all sessions request succeed")
	helpers.ResponseWithJson(w, http.StatusOK, pagedResponse)
}

func (h *SessionHandler) createSession(w http.ResponseWriter, r *http.Request) {
	// decode request
	var reqDto RegisterSessionRequestDto
	if err := json.UnmarshalRead(r.Body, &reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// validate the request
	if err := h.validate.Struct(reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// call service layer
	if err := h.service.CreateSession(r.Context(), reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusInternalServerError, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// return response
	slog.Info("create session request succeed!")
	helpers.ResponseWithJson(w, http.StatusCreated, "session created successfully!")
}
