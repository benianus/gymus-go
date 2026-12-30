package memberships

import (
	"log"
	"log/slog"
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
	page, limit, offset, err := helpers.PageRequest(r.URL.Query())
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{Message: err.Error()},
		)
		return
	}

	// call service
	members, err := h.service.getAllMembers(limit, offset, h.service.cfg.UserId, r.Context())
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

	// map the dto to paged response
	totalItems := helpers.GetTotalItems(members)
	pagedResponse := helpers.ToPagedResponse(membersDto, totalItems, page, limit)

	// send response
	helpers.ResponseWithJson(w, http.StatusOK, pagedResponse)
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

	/**
	 *  call service layer
	 */
	memberCard, err := h.service.getMemberCard(h.service.cfg.UserId, memberId, r.Context())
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
			Birthdate:     memberCard.Birthdate.Time,
			JoinDate:      memberCard.JoinDate.Time,
			StartDate:     memberCard.StartDate.Time,
			EndDate:       memberCard.EndDate.Time,
			PersonalPhoto: memberCard.PersonalPhoto,
			CheckDate:     memberCard.CheckedDate.Time,
			LastRenewal:   memberCard.LastRenewal.Time,
			Active:        memberCard.EndDate.Time.After(time.Now()),
			Checked:       memberCard.CheckedDate.Time.Equal(time.Now()),
		},
	)
}

func (h *MembershipHandler) GetRecentChecksInMembers(
	w http.ResponseWriter,
	r *http.Request,
) {

	// call service layer
	members, err := h.service.getRecentChecksInMembers(r.Context(), h.service.cfg.UserId)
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

func (h *MembershipHandler) RegisterMembership(w http.ResponseWriter, r *http.Request) {
	// parse multipart form data
	files, values, err := helpers.ParseMultiPartFormRequest(w, r)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	reqDto := RegisterMemberRequestDto{
		FirstName:             values["first_name"][0],
		LastName:              values["last_name"][0],
		Email:                 values["email"][0],
		PhoneNumber:           values["phone_number"][0],
		Address:               values["address"][0],
		Birthdate:             values["birthdate"][0],
		MembershipType:        values["membership_type"][0],
		MedicalCertificate:    *files[helpers.MEDICAL_CERTIFICATE][0],
		BirthCertificate:      *files[helpers.BIRTH_CERTIFICATE][0],
		PersonalPhoto:         *files[helpers.PERSONAL_PHOTO][0],
		ParentalAuthorization: files[helpers.PARENTAL_AUTHORIZATION][0],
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
	if err := h.service.registerMemberhsip(r, reqDto, h.service.cfg.UserId); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// return response to the client
	helpers.ResponseWithJson(w, http.StatusCreated, "member successfully registered!")
}

func (h *MembershipHandler) RenewMembership(w http.ResponseWriter, r *http.Request) {
	/*
	 *
	 */
	memberId, err := strconv.Atoi(r.PathValue("memberId"))
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}
	/*
	 * validate member id
	 */
	if memberId <= 0 {
		slog.Error("invalid member id", "memberId", memberId)
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: "invalid member id",
			},
		)
		return
	}

	/*
	 *
	 */
	userId := h.service.cfg.UserId
	if err := h.service.renewMembership(r.Context(), userId, memberId); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusInternalServerError,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	slog.Info("user renew membership", "user id", userId, "member id", memberId)
	helpers.ResponseWithJson(w, http.StatusCreated, "membership renewed successfully!")
}

func (h *MembershipHandler) RecordAttendance(w http.ResponseWriter, r *http.Request) {
	userId := h.service.cfg.UserId
	/*
	 *
	 */
	memberId, err := strconv.Atoi(r.PathValue("memberId"))
	if err != nil {
		slog.Error(
			"member check-in request failed, invalid member id",
			"user id", userId,
			"member id", memberId,
			"request", r.Method,
			"path", r.URL.Path,
			"time", time.Now().UTC(),
		)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	if memberId <= 0 {
		slog.Error(
			"member check-in request failed, invalid member id",
			"user id", userId,
			"member id", memberId,
			"request", r.Method,
			"path", r.URL.Path,
			"time", time.Now().UTC(),
		)
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: "invalid member id",
			},
		)
		return
	}

	/*
	 * call service layer
	 */
	if err := h.service.recordAttandance(r.Context(), userId, memberId); err != nil {
		slog.Error(
			"checks in failed",
			"user id", userId,
			"member id", memberId,
			"request", r.Method,
			"path", r.URL.Path,
			"time", time.Now().UTC(),
		)
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	slog.Error(
		"member check in succeed",
		"user id", userId,
		"request", r.Method,
		"path", r.URL.Path,
		"time", time.Now().UTC(),
	)
	helpers.ResponseWithJson(w, http.StatusOK, "member check in succeed!")
}

func (h *MembershipHandler) UpdateMember(w http.ResponseWriter, r *http.Request) {
	// parse the request
	memberId, err := strconv.Atoi(r.PathValue("memberId"))
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	if memberId <= 0 {
		slog.Error("invalid id")
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: "invalid id",
		})
		return
	}

	files, values, err := helpers.ParseMultiPartFormRequest(w, r)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	reqDto := UpdateMemberRequestDto{
		Email:                 values["email"][0],
		PhoneNumber:           values["phone_number"][0],
		Address:               values["address"][0],
		MedicalCertificate:    *files[helpers.MEDICAL_CERTIFICATE][0],
		BirthCertificate:      *files[helpers.BIRTH_CERTIFICATE][0],
		PersonalPhoto:         *files[helpers.PERSONAL_PHOTO][0],
		ParentalAuthorization: files[helpers.PARENTAL_AUTHORIZATION][0],
		MembershipType:        values["membership_type"][0],
	}

	// validate request dto
	if err := h.validate.Struct(reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// call service layer
	if err := h.service.updateMember(
		r,
		reqDto,
		h.service.cfg.UserId,
		memberId,
	); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// send response to client
	slog.Info("update member request succeed!")
	helpers.ResponseWithJson(w, http.StatusOK, "update member request succeed!")
}

func (h *MembershipHandler) DeleteMember(w http.ResponseWriter, r *http.Request) {
	// parse the request
	memberId, err := strconv.Atoi(r.PathValue("memberId"))
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	if memberId <= 0 {
		slog.Error("invalid id")
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: "invalid id",
		})
		return
	}

	// call service layer
	if err := h.service.deleteMember(r.Context(), h.service.cfg.UserId, memberId); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// send response
	slog.Info("member deleted successfully!")
	helpers.ResponseWithJson(w, http.StatusOK, "member deleted successfully!")
}
