package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"gateway/models/auth"
	"gateway/service"
	"gateway/utils/helpers"

	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	Auth *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		Auth: authService,
	}
}

func (h *AuthHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "Id")
	user, err := h.Auth.GetUserByID(r.Context(), id)
	if err != nil {
		status := helpers.HttpStatusFromError(err)
		helpers.RespondJSON(w, status, map[string]string{
			"error": err.Error(),
		})
		return
	}
	helpers.RespondJSON(w, http.StatusOK, user)
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.RespondJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	cookiesModel, cookiesSlice, accessToken, refreshToken, err := h.Auth.Login(ctx, req.Username, req.Password)
	if err != nil {
		status := helpers.HttpStatusFromError(err)
		helpers.RespondJSON(w, status, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if cookiesModel != nil {
		cookiesModel.ChangeSameSiteForDevelopment(r)
		http.SetCookie(w, cookiesModel.AccessCookie)
		http.SetCookie(w, cookiesModel.RefreshCookie)
	}

	helpers.RespondJSON(w, http.StatusOK, map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"cookies":       strings.Join(cookiesSlice, ","),
	})
}

func (h *AuthHandler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var body auth.WipeOutSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		helpers.RespondJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	if err := body.Validate(); err != nil {
		helpers.RespondJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	status, _ := h.Auth.WipeOutSession(ctx, &body)

	helpers.RespondJSON(w, status, map[string]string{
		"message": "logged out",
	})
}

func (h *AuthHandler) GenerateAccessTokenHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		helpers.RespondJSON(w, http.StatusBadRequest, map[string]string{
			"error": "missing authorization header",
		})
		return
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		helpers.RespondJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid authorization header",
		})
		return
	}

	refreshToken := parts[1]

	status, newToken := h.Auth.GenerateAccessToken(ctx, refreshToken)

	helpers.RespondJSON(w, status, newToken)
}

func (h *AuthHandler) GenerateResetTokenRequest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var body auth.GenerateResetTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		helpers.RespondJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	if err := body.Validate(); err != nil {
		helpers.RespondJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	status, msg := h.Auth.ResetPassword(ctx, body.Email)

	helpers.RespondJSON(w, status, msg)
}
