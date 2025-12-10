package service

import (
	"context"
	"fmt"
	"gateway/datasource"
	"gateway/models/auth"
	requests "gateway/models/user"
)

type UserService struct {
	userSource datasource.UserDataSource
}

func NewUserService(userSource datasource.UserDataSource) *UserService {
	return &UserService{
		userSource: userSource,
	}
}

func (s *UserService) CreateUser(ctx context.Context, req requests.CreateUserRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("invalid create user request: %w", err)
	}

	if err := s.userSource.CreateUser(ctx, req); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *UserService) GetUserById(ctx context.Context, id string) (*auth.UserModel, error) {
	user, err := s.userSource.GetUserByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by ID %s: %w", id, err)
	}
	return user, nil
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*auth.UserModel, error) {
	user, err := s.userSource.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email %s: %w", email, err)
	}
	return user, nil
}

func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*auth.UserModel, error) {
	user, err := s.userSource.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username %s: %w", username, err)
	}
	return user, nil
}

func (s *UserService) CheckUsername(ctx context.Context, username string) (bool,error) {
	res, err := s.userSource.CheckUsername(ctx, username)
	if err != nil {
		return false, fmt.Errorf("failed to check username %s: %w", username, err)
	}
	return res,nil
}

func (s *UserService) GetAllUsers(ctx context.Context) (interface{}, string, error) {
	users, next, err := s.userSource.GetAllUsers(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get all users: %w", err)
	}
	return users, next, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id string, req requests.UpdateUserRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("invalid update user request: %w", err)
	}

	if err := s.userSource.UpdateUser(ctx, id, req); err != nil {
		return fmt.Errorf("failed to update user %s: %w", id, err)
	}

	return nil
}

func (s *UserService) PatchUser(ctx context.Context, id string, req requests.PatchUserRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("invalid patch user request: %w", err)
	}

	if err := s.userSource.PatchUser(ctx, id, req); err != nil {
		return fmt.Errorf("failed to patch user %s: %w", id, err)
	}

	return nil
}

func (s *UserService) DeleteUser(ctx context.Context, id string) error {
	if err := s.userSource.DeleteUser(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user %s: %w", id, err)
	}

	return nil
}
