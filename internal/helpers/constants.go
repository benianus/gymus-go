package helpers

/*
 * roles types
 */
const (
	OWNER    string = "OWNER"
	EMPLOYEE string = "EMPLOYEE"
	MEMBER   string = "MEMBER"
)

/*
 * documents types
 */
const (
	BIRTH_CERTIFICATE      string = "birth_certificate"
	MEDICAL_CERTIFICATE    string = "medical_certificate"
	PERSONAL_PHOTO         string = "personal_photo"
	PARENTAL_AUTHORIZATION string = "parental_authorization"
)

/*
 * misalenious
 */
const (
	LOGOUT_MESSAGE string = "logout succeed!"
	MAX_MEMORY     int64  = 10 << 10
	MAX_BYTES      int64  = 10
)
