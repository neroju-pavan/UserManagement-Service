package endpoints

// Auth endpoints
const (
	GetUserPermissions  = "/api/v1/auth/permissions/%s"
	ValidateUserByEmail = "/api/v1/users/validate/email"
	InviteUser          = "/api/v1/users/invite"
)

// User endpoints
const (
	GetUserByID       = "/api/v1/users/%s"
	GetUserByUsername = "/api/v1/users/user/%s"
	GetUserByEmail    = "/api/v1/users/user/%s"
	GetAllUsers       = "/api/v1/users/all"
	CreateUser        = "/api/v1/users"
	UpdateUser        = "/api/v1/users/%s"
	DeleteUser        = "/api/v1/users/%s"
	CheckUsername     = "/api/v1/users/%s/check"
)
