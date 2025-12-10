package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"

	"fmt"
	"gateway/config"
	"gateway/datasource"
	kafka "gateway/kafka/producer"
	"gateway/logger"
	"gateway/models/auth"
	"gateway/utils"
	"gateway/utils/jwt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type AuthService struct {
	UserDataSource datasource.UserDataSource
	Redis          *redis.Client
	JWT            *jwt.Jwt
	prod           *kafka.KafkaNotificationProducer
}

func NewAuthService(
	userDs datasource.UserDataSource,
	redisClient *redis.Client,
	cfg config.JWT,
	prod *kafka.KafkaNotificationProducer,
) *AuthService {
	return &AuthService{
		UserDataSource: userDs,
		Redis:          redisClient,
		JWT: &jwt.Jwt{
			SecretKey:     cfg.SecretKey,
			SecretKeyByte: []byte(cfg.SecretKey),
		},
		prod: prod,
	}
}

func (s *AuthService) GetUserByID(ctx context.Context, userId string) (*auth.UserModel, error) {
	return s.UserDataSource.GetUserByID(ctx, userId)

}

type CookiesModel struct {
	AccessCookie  *http.Cookie
	RefreshCookie *http.Cookie
}

// ChangeSameSiteForDevelopment adjusts SameSite for local development.
func (c *CookiesModel) ChangeSameSiteForDevelopment(r *http.Request) {
	origin := r.Header.Get("Origin")
	if strings.Contains(origin, "localhost") || strings.Contains(origin, "127.0.0.1") {
		c.AccessCookie.SameSite = http.SameSiteNoneMode
		c.RefreshCookie.SameSite = http.SameSiteNoneMode
	}
}

// Login authenticates a user and returns CookiesModel, a slice of 4 cookie strings,
// access token, refresh token and error.
func (s *AuthService) Login(ctx context.Context, username, password string) (*CookiesModel, []string, string, string, error) {
	// Validate input
	if username == "" || password == "" {
		return nil, nil, "", "", fmt.Errorf("username and password required")
	}

	// Fetch user by email or username
	user, err := s.UserDataSource.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, nil, "", "", fmt.Errorf("user not found")
	}

	// Check login attempt limit (rate limiting)
	attemptKey := "attempt_key:" + username
	count, _ := s.Redis.Get(ctx, attemptKey).Int()
	if count > 20 {
		s.Redis.Expire(ctx, attemptKey, 10*time.Minute)

		//Send email notification for security alert
		event := utils.NewEmailNotificationEvent(
			user.ID,
			"security",
			"Verify it's you",
			"Someone tried to login to your account",
			user.Email,
			nil,
		)
		eventBytes, _ := json.Marshal(event)
		s.prod.Send(ctx, eventBytes)

		return nil, nil, "", "", fmt.Errorf("too many requests, try after 10 minutes")
	}
	// Validate password
	if user.Password != password {
		s.Redis.Incr(ctx, attemptKey)
		return nil, nil, "", "", fmt.Errorf("wrong password")
	}

	// Generate access and refresh tokens
	accessToken, err := s.JWT.GenerateJWTtoken(user.ID, 15)
	if err != nil {
		logger.Error("Login", "failed to generate access token", map[string]interface{}{"username": username, "error": err.Error()})
		return nil, nil, "", "", fmt.Errorf("failed to generate access token")
	}

	refreshToken, err := s.JWT.GenerateJWTtoken(user.ID, 240)
	if err != nil {
		logger.Error("Login", "failed to generate refresh token", map[string]interface{}{"username": username, "error": err.Error()})
		return nil, nil, "", "", fmt.Errorf("failed to generate refresh token")
	}

	// Generate session cookies for access and refresh tokens
	accessCookie := &http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Expires:  time.Now().Add(15 * time.Minute),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
		Secure:   true,
	}

	refreshCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Expires:  time.Now().Add(4 * time.Hour),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
		Secure:   true,
	}

	cookiesModel := &CookiesModel{
		AccessCookie:  accessCookie,
		RefreshCookie: refreshCookie,
	}

	// Store the tokens in Redis for session tracking
	err = s.Redis.Set(ctx, "access_token:"+user.Username, accessToken, 15*time.Minute).Err()
	if err != nil {
		return nil, nil, "", "", fmt.Errorf("internal server error")
	}
	err = s.Redis.Set(ctx, "refresh_token:"+user.Username, refreshToken, 4*time.Hour).Err()
	if err != nil {
		return nil, nil, "", "", fmt.Errorf("internal server error")
	}

	cookieStrings := []string{
		accessCookie.String(),
		refreshCookie.String(),
	}

	return cookiesModel, cookieStrings, accessToken, refreshToken, nil
}

// WipeOutSession logs out the user by deleting tokens from Redis using request/response models.
func (s *AuthService) WipeOutSession(ctx context.Context, req *auth.WipeOutSessionRequest) (int, auth.GenericResponse) {
	if req == nil {
		return 400, auth.GenericResponse{Error: "invalid request"}
	}
	if err := req.Validate(); err != nil {
		return 400, auth.GenericResponse{Error: err.Error()}
	}

	// validate access token and get user id
	claims, err := s.JWT.Decode(req.AccessToken)
	if err != nil {
		return 401, auth.GenericResponse{Error: "invalid access token"}
	}

	userID := int(claims["user"].(float64))
	user, err := s.UserDataSource.GetUserByID(ctx, fmt.Sprintf("%d", userID))
	if err != nil {
		return 404, auth.GenericResponse{Error: "user not found"}
	}

	storedToken, err := s.Redis.Get(ctx, "access_token:"+user.Username).Result()
	if err != nil || storedToken != req.AccessToken {
		return 400, auth.GenericResponse{Error: "token already expired or logged out"}
	}
	s.Redis.Del(ctx, "access_token:"+user.Username)

	// validate refresh token
	if _, err := s.JWT.Decode(req.RefreshToken); err != nil {
		return 400, auth.GenericResponse{Error: "invalid or expired refresh token"}
	}

	storedRefresh, err := s.Redis.Get(ctx, "refresh_token:"+user.Username).Result()
	if err != nil || storedRefresh != req.RefreshToken {
		return 403, auth.GenericResponse{Error: "refresh token invalid or expired"}
	}
	s.Redis.Del(ctx, "refresh_token:"+user.Username)

	return 200, auth.GenericResponse{Message: "user logged out successfully"}
}

// GenerateAccessToken generates a new access token using a valid refresh token (request/response models).
func (s *AuthService) GenerateAccessToken(ctx context.Context, req string) (int, map[string]string) {

	if req == "" {
		return 400, map[string]string{
			"error": "refresh token is required",
		}
	}
	claims, err := s.JWT.Decode(req)
	if err != nil {
		return 401, map[string]string{
			"error": "invalid refresh token",
		}
	}

	userID := int(claims["user"].(float64))
	user, err := s.UserDataSource.GetUserByID(ctx, fmt.Sprintf("%d", userID))
	if err != nil {
		return 404, map[string]string{
			"error": "user not found",
		}
	}

	storedRefresh, err := s.Redis.Get(ctx, "refresh_token:"+user.Username).Result()
	if err != nil || storedRefresh != req {
		return 403, map[string]string{
			"error": "refresh token invalid or expired",
		}
	}

	newAccess, err := s.JWT.GenerateJWTtoken(userID, 15)
	if err != nil {
		return 500, map[string]string{
			"error": "failed to generate access token",
		}
	}

	s.Redis.Set(ctx, "access_token:"+user.Username, newAccess, 15*time.Minute)
	return 200, map[string]string{
		"access_token": newAccess,
	}
}

// Authorize validates the access token in the HTTP request and returns the user id string.
func (s *AuthService) Authorize(ctx context.Context, r *http.Request) (string, error) {
	token, err := utils.ExtractToken(r)
	if err != nil || token == "" {
		return "", fmt.Errorf("missing token")
	}

	claims, err := s.JWT.Decode(token)
	if err != nil {
		return "", fmt.Errorf("invalid token")
	}

	userID := int(claims["user"].(float64))
	user, err := s.UserDataSource.GetUserByID(ctx, fmt.Sprintf("%d", userID))
	if err != nil {
		return "", fmt.Errorf("user not found")
	}

	storedToken, err := s.Redis.Get(ctx, "access_token:"+user.Username).Result()
	if err != nil || storedToken != token {
		return "", fmt.Errorf("token expired or logged out")
	}

	return fmt.Sprintf("%d", userID), nil
}

func (s *AuthService) ResetPassword(ctx context.Context, email string) (int, map[string]string) {

	if email == "" {
		return 400, map[string]string{
			"error": "email is required",
		}
	}

	// Fetch user by email
	user, err := s.UserDataSource.GetUserByEmail(ctx, email)
	if err != nil {
		return 404, map[string]string{
			"error": "user not found",
		}
	}
	if existingToken, _ := s.Redis.Get(ctx, "reset:active:"+user.Username).Result(); existingToken != "" {

		return 400, map[string]string{"error": "A reset link is already sent. Please check your email."}
	}

	// Here you would typically generate a reset token and send an email.
	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	token := base64.URLEncoding.EncodeToString(tokenBytes)
	resetURL := fmt.Sprintf("http://localhost:8083/api/v1/auth/reset-password?token=%s", token)

	event := utils.NewEmailNotificationEvent(
		user.ID,
		"Token",
		"Password Reset",
		"Click the link to reset your password.Your token "+resetURL+" Token expires in 10 minutes.",
		user.Email,
		nil,
	)
	event.EventID = uuid.New()
	event.CreatedAt = time.Now()
	event.NotificationType = "email"

	eventBytes, err := json.Marshal(event)
	if err != nil {

		return 500, map[string]string{"error": "failed to serialize event"}
	}

	if err := s.Redis.Set(ctx, "reset_token:"+token, user.Username, 2*time.Minute).Err(); err != nil {

		return 500, map[string]string{"error": "internal server error"}
	}

	if err := s.Redis.Set(ctx, "reset:active:"+user.Username, token, 2*time.Minute).Err(); err != nil {

		return 500, map[string]string{"error": "failed to store active token reference"}
	}

	s.Redis.Set(ctx, "reset:invalid:"+user.Username, 0, 2*time.Minute)

	if err := s.prod.Send(ctx, eventBytes); err != nil {

		return 500, map[string]string{"error": "failed to send notification event"}
	}

	return 200, map[string]string{"message": "reset link sent successfully"}
}
