package helpers

import (
	"encoding/json/v2"
	"log"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/benianus/gymus-go/internal/auth"
	"github.com/benianus/gymus-go/internal/dtos"
)

func ResponseWithJson[T any](w http.ResponseWriter, code int, payload T) {
	succesRes := dtos.Success[T]{
		Data: payload,
	}
	w.Header().Set("Contnet-type", "application/json")
	w.WriteHeader(code)
	if err := json.MarshalWrite(w, &succesRes); err != nil {
		log.Println(err)
		return
	}
}

func ResponseWithError[T any](w http.ResponseWriter, code int, msg dtos.ErrorResponseDto[T]) {
	w.Header().Set("Contnet-type", "application/json")
	w.WriteHeader(code)
	errorResponse := dtos.Error[dtos.ErrorResponseDto[T]]{
		Error: msg,
	}

	if err := json.MarshalWrite(w, &errorResponse); err != nil {
		log.Println(err)
		return
	}
}

func GetActiveUserId(r *http.Header, secretKey string) (*int, error) {
	token, err := auth.GetBearerToken(r)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	userId, err := auth.ValidateJwt(token, secretKey)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	return userId, nil
}

func PageRequest(values url.Values) (int, int, error) {
	page, err := strconv.Atoi(values.Get("page"))
	if err != nil {
		return 0, 0, err
	}

	pageSize, err := strconv.Atoi(values.Get("limit"))
	if err != nil {
		return 0, 0, err
	}

	offset := (page - 1) * pageSize
	return pageSize, offset, nil
}

func ParseDate(date string) (time.Time, error) {
	paredDate, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return time.Time{}, err
	}
	return paredDate, nil
}

func ParseMultiPartFormRequest(
	w http.ResponseWriter,
	r *http.Request,
) (map[string][]*multipart.FileHeader, map[string][]string, error) {
	http.MaxBytesReader(w, r.Body, MAX_BYTES)
	if err := r.ParseMultipartForm(MAX_MEMORY); err != nil {
		slog.Error(err.Error())
		ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return nil, nil, err
	}

	return r.MultipartForm.File, r.MultipartForm.Value, nil
}
