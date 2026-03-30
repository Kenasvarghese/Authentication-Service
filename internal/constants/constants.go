package constants

type contextKey string

const (
	LoggerContextKey = contextKey("LOGGER")
	UserContextKey   = contextKey("USER")
	RefreshTokenKey  = contextKey("REFRESH_TOKEN")

	AccessTokenCookieName  = "access_token"
	RefreshTokenCookieName = "refresh_token"

	GoogleOAuthStateCookieName = "google_oauth_state"
	GoogleAuthCodeURLParam     = "code"
	GoogleAuthSateParam        = "state"
	GoogleAuthErrorParam       = "error"
)
