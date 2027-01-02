package users

import (
	"encoding/json/v2"
	"log"
	"log/slog"
	"net/http"

	"github.com/benianus/gymus-go/internal/dtos"
	"github.com/benianus/gymus-go/internal/helpers"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	service  *AuthService
	validate *validator.Validate
}

func NewAuthHandler(s *AuthService, v *validator.Validate) *AuthHandler {
	return &AuthHandler{
		service:  s,
		validate: v,
	}
}

func (h *AuthHandler) handlerLogin(w http.ResponseWriter, r *http.Request) {
	// decode the request body to go object
	var reqDto LoginRequestDto
	if err := json.UnmarshalRead(r.Body, &reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}
	defer r.Body.Close()

	// validate the request
	if err := h.validate.Struct(reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// login service logic
	authRes, err := h.service.login(reqDto, r.Context())
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// return json response to the client
	slog.Info(
		"login request succeed!",
		"user", authRes.Username,
		"host", r.Host,
	)
	helpers.ResponseWithJson(w, http.StatusOK, authRes)
}

func (h *AuthHandler) handlerRegister(w http.ResponseWriter, r *http.Request) {
	// decoding the requst to an object
	var reqDto RegisterRequestDto
	if err := json.UnmarshalRead(r.Body, &reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}
	defer r.Body.Close()

	// validate the request
	if err := h.validate.Struct(reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: "password should not be empty or blank!",
		})
		return
	}

	// send it to the service layer to implement the logic
	authRes, err := h.service.register(reqDto, r.Context())
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// encode the result and return response to the client
	helpers.ResponseWithJson(w, http.StatusCreated, authRes)
}

func (h *AuthHandler) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	// deserialization
	var reqDto RefreshRequestDto
	if err := json.UnmarshalRead(r.Body, &reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}
	defer r.Body.Close()

	// validation
	if err := h.validate.Struct(reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// logic
	refResDto, err := h.service.refresh(reqDto, r.Context())
	if err != nil {
		log.Println(err)
		helpers.ResponseWithError(w, http.StatusInternalServerError, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	//  response
	helpers.ResponseWithJson(w, http.StatusOK, refResDto)
}

func (h *AuthHandler) handlerLogout(w http.ResponseWriter, r *http.Request) {
	// request decoding
	var reqDto LogoutRequestDto
	if err := json.UnmarshalRead(r.Body, &reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithJson(
			w,
			http.StatusOK,
			helpers.LOGOUT_MESSAGE,
		)
		return
	}
	defer r.Body.Close()

	// request validation
	if err := h.validate.Struct(reqDto); err != nil {
		log.Println(err)
		helpers.ResponseWithJson(
			w,
			http.StatusOK,
			helpers.LOGOUT_MESSAGE,
		)
		return
	}

	// logic to the service layer
	logoutMessage, err := h.service.logout(reqDto, r.Context())
	if err != nil {
		log.Println(err)
		helpers.ResponseWithJson(
			w,
			http.StatusOK,
			helpers.LOGOUT_MESSAGE,
		)
		return
	}

	// json response
	helpers.ResponseWithJson(
		w,
		http.StatusOK,
		logoutMessage,
	)
}
