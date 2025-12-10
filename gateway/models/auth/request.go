package auth

import (
	"errors"
	"net/mail"
	"strings"
)

// LoginRequest represents the payload for login
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (l *LoginRequest) Validate() error {
	if strings.TrimSpace(l.Username) == "" {
		return errors.New("username is required")
	}
	if strings.TrimSpace(l.Password) == "" {
		return errors.New("password is required")
	}
	if len(l.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}

// ResetPasswordRequest represents the payload to reset password
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

func (r *ResetPasswordRequest) Validate() error {
	if strings.TrimSpace(r.NewPassword) == "" {
		return errors.New("new password is required")
	}
	if len(r.NewPassword) < 6 {
		return errors.New("new password must be at least 6 characters")
	}
	return nil
}

// GenerateResetTokenRequest represents the payload to request password reset
type GenerateResetTokenRequest struct {
	Email string `json:"email"`
}

func (g *GenerateResetTokenRequest) Validate() error {
	if strings.TrimSpace(g.Email) == "" {
		return errors.New("email is required")
	}
	_, err := mail.ParseAddress(g.Email)
	if err != nil {
		return errors.New("invalid email format")
	}
	return nil
}

// GenerateAccessTokenRequest represents the payload to generate new access token
type GenerateAccessTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (g *GenerateAccessTokenRequest) Validate() error {
	if strings.TrimSpace(g.RefreshToken) == "" {
		return errors.New("refresh token is required")
	}
	return nil
}

// WipeOutSessionRequest represents the payload to log out a user
type WipeOutSessionRequest struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (w *WipeOutSessionRequest) Validate() error {
	if strings.TrimSpace(w.AccessToken) == "" {
		return errors.New("access token is required")
	}
	if strings.TrimSpace(w.RefreshToken) == "" {
		return errors.New("refresh token is required")
	}
	return nil
}
