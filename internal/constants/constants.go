package constants

type contextKey string

const (
	LoggerContextKey = contextKey("LOGGER")
	UserContextKey   = contextKey("USER")
	RefreshTokenKey  = contextKey("REFRESH_TOKEN")

	AccessTokenCookieName  = "access_token"
	RefreshTokenCookieName = "refresh_token"
)
