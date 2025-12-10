package datasource

import (
	"context"

	authModel "gateway/models/auth"
	userModel "gateway/models/user"
)

type UserDataSource interface {
	GetUserByID(ctx context.Context, userId string) (*authModel.UserModel, error)
	GetUserByUsername(ctx context.Context, username string) (*authModel.UserModel, error)
	GetUserByEmail(ctx context.Context, email string) (*authModel.UserModel, error)

	GetUserPermissions(ctx context.Context, Id string) ([]string, error)

	// Matches: func (u *UserDataSource) GetAllUsers(ctx context.Context) (interface{}, string, error)
	GetAllUsers(ctx context.Context) (interface{}, string, error)

	// Matches: func (d *UserDataSource) CreateUser(...) error
	CreateUser(ctx context.Context, req userModel.CreateUserRequest) error

	CheckUsername(ctx context.Context, username string) (bool, error)

	// Matches: func (u *UserDataSource) DeleteUser(...) error
	DeleteUser(ctx context.Context, userId string) error

	// Matches: func (u *UserDataSource) UpdateUser(...) error
	UpdateUser(ctx context.Context, userId string, req userModel.UpdateUserRequest) error

	// Matches: func (u *UserDataSource) PatchUser(...) error
	PatchUser(ctx context.Context, userId string, req userModel.PatchUserRequest) error
}

// package datasource

// import (
// 	"context"

// 	authModel "gateway/models/auth"
// 	userModel "gateway/models/user"
// )

// type UserDataSource interface {
// 	GetUserByID(ctx context.Context, userId string) (*authModel.UserModel, error)
// 	GetUserByUsername(ctx context.Context, username string) (*authModel.UserModel, error)
// 	GetUserByEmail(ctx context.Context, email string) (*authModel.UserModel, error)

// 	GetUserPermissions(ctx context.Context, Id string) ([]string, error)

// 	GetAllUsers(ctx context.Context) (userModel.PaginatedUsersResponse, string, error)

// 	CreateUser(ctx context.Context, req userModel.CreateUserRequest) (*userModel.MessageResponse, error)

// 	CheckUsername(ctx context.Context, username string) (*userModel.UsernameExistsResponse, error)

// 	DeleteUser(ctx context.Context, userId string) error

// 	UpdateUser(ctx context.Context, userId string, req userModel.UpdateUserRequest) (*userModel.MessageResponse, error)

// 	PatchUser(ctx context.Context, userId string, req userModel.PatchUserRequest) (*userModel.MessageResponse, error)
// }
