package helpers

import (
	"encoding/json/v2"
	"log"
	"log/slog"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/benianus/gymus-go/internal/auth"
	"github.com/benianus/gymus-go/internal/database"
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

/*
 * parse the url query and return (limit, offset & error) in order
 */
func PageRequest(values url.Values) (page int, limit int, offset int, err error) {
	page, err = strconv.Atoi(values.Get("page"))
	if err != nil {
		return 0, 0, 0, err
	}

	limit, err = strconv.Atoi(values.Get("limit"))
	if err != nil {
		return 0, 0, 0, err
	}

	offset = (page - 1) * limit
	return page, limit, offset, nil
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
) (files map[string][]*multipart.FileHeader, values map[string][]string, err error) {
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

func ToPagedResponse[T any](data T, totalItems int64, page int, limit int) dtos.PagedResponse[T] {
	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))
	hasNext := page < totalPages
	hasPrevious := page > 1
	return dtos.PagedResponse[T]{
		Content:     data,
		PageNumber:  page,
		PageSize:    limit,
		TotalPages:  totalPages,
		TotalItems:  totalItems,
		HasNext:     hasNext,
		HasPrevious: hasPrevious,
	}
}

func GetTotalItems(data any) int64 {
	switch v := data.(type) {
	case []database.GetAllMembersRow:
		if len(v) == 0 {
			return 0
		}
		return v[0].TotalItems
	case []database.GetAllSessionsRow:
		if len(v) == 0 {
			return 0
		}
		return v[0].TotalItems
	default:
		return 0
	}
}
