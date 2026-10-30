package ctx

type Key string

const (
	KeySteamID     Key = "steamid"
	KeyUserJWTInfo Key = "user_jwt_info"
	KeyStatusCode  Key = "status_code"
	KeyDuration    Key = "duration"
	KeyError       Key = "error"
)
