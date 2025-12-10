package auth

import (
	"net/http"
	"strings"
)

// GenericResponse is used for simple messages and errors
type GenericResponse struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// LoginResponse is used for returning access and refresh tokens
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// GenerateAccessTokenResponse returns a new access token
type GenerateAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
}

type CookiesModel struct {
	AccessCookie  *http.Cookie
	RefreshCookie *http.Cookie
}

// ChangeSameSiteForDevelopment adjusts SameSite for local development.
func (c *CookiesModel) ChangeSameSiteForDevelopment(r *http.Request) {
	origin := r.Header.Get("Origin")
	if strings.Contains(origin, "localhost") {
		c.AccessCookie.SameSite = http.SameSiteNoneMode
		c.RefreshCookie.SameSite = http.SameSiteNoneMode
	}
}
