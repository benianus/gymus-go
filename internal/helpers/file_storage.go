package helpers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"uuid"

	"github.com/benianus/gymus-go/internal/dtos"
)

func UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	fileName, err := UploadFile(r, "file")
	if err != nil {
		log.Println(err)
		ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	ResponseWithJson(w, http.StatusOK, map[string]any{
		"file_path": fileName,
		"message":   "file uploaded successfully!",
	})
}

func DownloadFileHandler(w http.ResponseWriter, r *http.Request) {
	fileName := r.PathValue("filename")
	fileExtension := strings.Split(fileName, ".")[1]
	w.Header().Set("Content-type", fmt.Sprintf("image/%v", fileExtension))
	w.WriteHeader(http.StatusOK)
	http.ServeFile(w, r, "./uploads/"+fileName)
}

func DeleteFileHandler(w http.ResponseWriter, r *http.Request) {
	fileName := r.PathValue("filename")
	if err := DeleteFile(&fileName); err != nil {
		log.Println(err)
		ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	ResponseWithJson(w, http.StatusOK, "file deleted successfully!")
}

func UploadFile(r *http.Request, key string) (*string, error) {
	/*
	 *
	 */
	file, header, err := r.FormFile(key)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer file.Close()

	if file == nil {
		return nil, nil
	}
	/*
	 * check if the extension allowed
	 */
	extension := GetFileExtension(header.Filename)
	if !slices.Contains([]string{"png", "jpeg", "jpg"}, extension) {
		return nil, err
	}

	/*
	 * create file to write in
	 */
	tempfile, err := os.CreateTemp("./uploads", "image-*."+extension)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer tempfile.Close()

	/*
		 * read file comes from the client and convert it to bytes
			* this bytes will be written to the file in disk
	*/
	bytes, err := io.ReadAll(file)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	_, err = tempfile.Write(bytes)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	return GetFileName(tempfile.Name()), nil
}

func GetFileName(filePath string) *string {
	return &strings.Split(filePath, "/")[2]
}

func ChangeFileName(extension string) string {
	fileName := uuid.New().String() + "." + extension
	return fileName
}

func GetFileExtension(fileName string) string {
	return strings.Split(fileName, ".")[1]
}

func DeleteFile(fileName *string) error {
	if fileName == nil {
		return nil
	}
	if err := os.Remove("./uploads/" + *fileName); err != nil {
		return err
	}
	return nil
}

func DeleteFiles(files map[string]*string) error {
	if len(files) == 0 {
		return nil
	}
	for _, value := range files {
		if len(*value) == 0 {
			continue
		}

		if err := DeleteFile(value); err != nil {
			return err
		}
	}

	return nil
}

func UploadFiles(r *http.Request) (map[string]*string, error) {
	birthCertificate, err := UploadFile(r, BIRTH_CERTIFICATE)
	if err != nil {
		return nil, err
	}

	medicalCertificate, err := UploadFile(r, MEDICAL_CERTIFICATE)
	if err != nil {
		return nil, err
	}

	personalPhoto, err := UploadFile(r, PERSONAL_PHOTO)
	if err != nil {
		return nil, err
	}

	parentalAuthorization, err := UploadFile(r, PARENTAL_AUTHORIZATION)
	if err != nil {
		return nil, err
	}

	return map[string]*string{
		BIRTH_CERTIFICATE:      birthCertificate,
		MEDICAL_CERTIFICATE:    medicalCertificate,
		PERSONAL_PHOTO:         personalPhoto,
		PARENTAL_AUTHORIZATION: parentalAuthorization,
	}, nil
}
