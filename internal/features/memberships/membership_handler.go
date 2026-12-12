package memberships

import (
	"encoding/json/v2"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/benianus/gymus-go/internal/dtos"
	"github.com/benianus/gymus-go/internal/helpers"
	"github.com/go-playground/validator/v10"
)

type MembershipHandler struct {
	service  *MembershipService
	validate *validator.Validate
}

func NewMembershipHandler(s *MembershipService, v *validator.Validate) *MembershipHandler {
	return &MembershipHandler{
		service:  s,
		validate: v,
	}
}

func (h *MembershipHandler) GetAllMembers(w http.ResponseWriter, r *http.Request) {
	// get query parameter
	pageSize, offset, err := helpers.PageRequest(r.URL.Query())
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{Message: err.Error()},
		)
		return
	}

	// get active user id
	userId, err := helpers.GetActiveUserId(&r.Header, h.service.cfg.EnvVar.SecretKey)
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(
			w,
			http.StatusUnauthorized,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// call service
	members, err := h.service.getAllMembers(pageSize, offset, *userId, r.Context())
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(
			w,
			http.StatusInternalServerError,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// map the response
	var membersDto []MemberResponseDto
	for _, member := range members {
		membersDto = append(membersDto, ToMemberResponseDto(member))
	}

	// send response
	helpers.ResponseWithJson(w, http.StatusOK, membersDto)
}

func (h *MembershipHandler) GetMemberCard(w http.ResponseWriter, r *http.Request) {
	// extract path parameter
	memberId, err := strconv.Atoi(r.PathValue("memberId"))
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// authentication & get active user
	userId, err := helpers.GetActiveUserId(&r.Header, h.service.cfg.EnvVar.SecretKey)
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(
			w,
			http.StatusUnauthorized,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	/**
	 *  call service layer
	 */
	memberCard, err := h.service.getMemberCard(*userId, memberId, r.Context())
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusNotFound, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// return response
	helpers.ResponseWithJson(
		w,
		http.StatusOK,
		MemberCardResponseDto{
			MemberCardId:  int(memberCard.MemberCardID),
			MemberId:      int(memberCard.MemberID),
			FirstName:     memberCard.FirstName,
			LastName:      memberCard.LastName,
			Birthdate:     memberCard.Birthdate,
			JoinDate:      memberCard.JoinDate,
			StartDate:     memberCard.StartDate,
			EndDate:       memberCard.EndDate,
			PersonalPhoto: memberCard.PersonalPhoto,
			CheckDate:     memberCard.CheckDate,
			LastRenewal:   memberCard.LastRenewal,
			Active:        memberCard.EndDate.After(time.Now()),
			Checked:       memberCard.CheckDate.Equal(time.Now()),
		},
	)
}

func (h *MembershipHandler) GetRecentChecksInMembers(
	w http.ResponseWriter,
	r *http.Request,
) {
	// authentication & authorization
	userId, err := helpers.GetActiveUserId(&r.Header, h.service.cfg.EnvVar.SecretKey)
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(
			w,
			http.StatusUnauthorized,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// call service layer
	members, err := h.service.getRecentChecksInMembers(r.Context(), *userId)
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(
			w,
			http.StatusInternalServerError,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// map teh response to dto
	var membersDto []RecentMemberChecksInDto
	for _, member := range members {
		membersDto = append(membersDto, ToRecentChecksInResponseDto(member))
	}

	// return response
	helpers.ResponseWithJson(w, http.StatusOK, membersDto)
}

func (h *MembershipHandler) RegisterMemberhsip(w http.ResponseWriter, r *http.Request) {
	// decode request
	var reqDto RegisterMemberRequestDto
	if err := json.UnmarshalRead(r.Body, &reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// validate request
	if err := h.validate.Struct(reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// call service layer
	if err := h.service.registerMemberhsip(reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// return response to the client
	helpers.ResponseWithJson(w, http.StatusCreated, "member successfully registered!")
}

func (h *MembershipHandler) RenewMembership(w http.ResponseWriter, r *http.Request) {}

func (h *MembershipHandler) RecordAttandance(w http.ResponseWriter, r *http.Request) {}

func (h *MembershipHandler) UpdateMember(w http.ResponseWriter, r *http.Request) {}

func (h *MembershipHandler) DeleteMember(w http.ResponseWriter, r *http.Request) {}
