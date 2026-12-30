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

/*
 * memberships types
 */
const (
	BODY_BUILDING_10_MINS_CARDIO   string = "Body Building + 10 Mins Cardio"
	BODY_BUIDLING_UNLIMITED_CARDIO string = "Body Building + Unlimited Cardio"
	UNLIMITED_CARDIO               string = "Unlimited Cardio"
)

/*
 * sessions types
 */
const (
	BODY_BUILDING        string = "Body Building"
	CARDIO               string = "Cardio"
	BODY_BUILDING_CARDIO string = "Body Building + Cardio"
)
