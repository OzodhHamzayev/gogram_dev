package handler

type Handler struct {
	GoogleOAuth GoogleOAuthService

	// GoogleRedirectURL is the OAuth callback URL. GoogleLogin uses its host so
	// the oauth cookies are set on the same host Google redirects back to.
	GoogleRedirectURL string
}