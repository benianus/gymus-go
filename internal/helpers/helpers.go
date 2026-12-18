package helpers

import (
	"encoding/json/v2"
	"fmt"
	"log"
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

func ResponseWithImage[T any](w http.ResponseWriter, code int, payload T) {
	w.Header().Set("Contnet-type", fmt.Sprintf("image/%v", "png"))
	w.WriteHeader(code)

	/**
	 * encoded := base64.StdEncoding.EncodeToString(payload)
		if err := json.MarshalWrite(w, &encoded); err != nil {
			log.Println(err)
			return
		}
	*/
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

	pageSize, err := strconv.Atoi(values.Get("pageSize"))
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
