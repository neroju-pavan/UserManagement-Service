package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"test123/requests"
	"test123/service"
	"test123/utils"

	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	AuthService *service.AuthService
	Auth        *service.AuthorizeService
}

func NewAuthHandler(authService *service.AuthService, auth *service.AuthorizeService) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
		Auth:        auth,
	}
}

// POST /auth/passwordreset/generate
// Send reset-token for password reset
func (h *AuthHandler) GenerateResetToken(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Email string `json:"email"`
	}

	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	status, resp := h.AuthService.GenerateResetToken(r.Context(), body.Email)
	utils.RespondJSON(w, status, resp)
}

// POST /auth/reset-password?token=xyz
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Password string `json:"password"`
	}

	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		utils.RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "token required"})
		return
	}

	status, resp := h.AuthService.ResetPassword(r.Context(), token, body.Password)
	utils.RespondJSON(w, status, resp)
}

// POST /auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body requests.LoginReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	status, resp := h.AuthService.Login(r.Context(), body.Username, body.Password)
	utils.RespondJSON(w, status, resp)
}

// POST /auth/logout
func (h *AuthHandler) WipeOutSession(w http.ResponseWriter, r *http.Request) {
	var body requests.LoginTokenRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		utils.RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	status, resp := h.AuthService.WipeOutSession(r.Context(), body.AccessToken, body.RefreshToken)
	utils.RespondJSON(w, status, resp)
}

// POST /auth/token/refresh
func (h *AuthHandler) GenerateAccessToken(w http.ResponseWriter, r *http.Request) {
	token, err := utils.ExtractToken(r)
	if err != nil || token == "" {
		utils.RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid or missing token"})
		return
	}

	status, resp := h.AuthService.GenerateAccessToken(r.Context(), token)
	utils.RespondJSON(w, status, resp)
}

func (h *AuthHandler) FetchRolesAndPermissions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	val := chi.URLParam(r, "Id")
	userID, err := strconv.Atoi(val)
	log.Println("Fetched userID from URL param:", userID)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	log.Println("Fetching roles and permissions for user ID:", userID)
	cacheKey := fmt.Sprintf("user-perms:%d", userID)

	//  Try Redis cache first
	if cached, err := h.Auth.Cache.Get(ctx, cacheKey).Result(); err == nil {
		// Already cached
		var perms []string
		json.Unmarshal([]byte(cached), &perms)

		utils.RespondJSON(w, 200, perms)
		return
	}

	//  Cache miss → fetch from DB
	perms, err := h.Auth.GetPermissions(ctx, userID)
	if err != nil {
		utils.RespondJSON(w, http.StatusInternalServerError, "failed to fetch perms")
		return
	}

	//  Store to cache
	if bytes, err := json.Marshal(perms); err == nil {
		h.Auth.Cache.Set(ctx, cacheKey, bytes, 10*time.Minute) // TTL
	}

	//  Respond to user
	utils.RespondJSON(w, 200, perms)
}
