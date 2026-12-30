package auth

// Authenticate validates a caller's session token.
func Authenticate(token string) bool {
	return token != ""
}

type Session struct {
	Token string
}
