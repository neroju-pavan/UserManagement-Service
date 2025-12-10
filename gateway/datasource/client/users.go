package client

import (
	"context"
	"fmt"
	"gateway/models/auth"
	requests "gateway/models/user"
	responses "gateway/models/user"
	httpclient "gateway/utils/api"
	"gateway/utils/endpoints"
)

type UserDataSource struct {
	httpClient *httpclient.HTTPClient
}

func NewUserDataSource(baseUrl string) *UserDataSource {
	return &UserDataSource{
		httpClient: httpclient.NewHTTPClient(baseUrl),
	}
}

// GetUserByID returns user by ID
func (d *UserDataSource) GetUserByID(ctx context.Context, userId string) (*auth.UserModel, error) {
	path := fmt.Sprintf(endpoints.GetUserByID, userId)

	var response auth.UserModel
	if err := d.httpClient.Get(ctx, path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get user by ID %s: %w", userId, err)
	}
	return &response, nil
}

// GetUserByUsername returns user by username
func (d *UserDataSource) GetUserByUsername(ctx context.Context, username string) (*auth.UserModel, error) {
	path := fmt.Sprintf(endpoints.GetUserByUsername, username)

	var response auth.UserModel
	if err := d.httpClient.Get(ctx, path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get user by username %s: %w", username, err)
	}
	return &response, nil
}

// GetUserByEmail returns user by email
func (d *UserDataSource) GetUserByEmail(ctx context.Context, email string) (*auth.UserModel, error) {
	path := fmt.Sprintf(endpoints.GetUserByEmail, email)

	var response auth.UserModel
	if err := d.httpClient.Get(ctx, path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get user by email %s: %w", email, err)
	}
	return &response, nil
}

// GetUserPermissions returns user permissions
func (d *UserDataSource) GetUserPermissions(ctx context.Context, id string) ([]string, error) {
	path := fmt.Sprintf(endpoints.GetUserPermissions, id)

	var permissions []string
	if err := d.httpClient.GetWithHeaders(ctx, path, nil, &permissions); err != nil {
		return nil, fmt.Errorf("failed to fetch permissions for user %s: %w", id, err)
	}
	return permissions, nil
}

// CreateUser creates a new user
func (d *UserDataSource) CreateUser(ctx context.Context, req requests.CreateUserRequest) error {
	var resp responses.MessageResponse
	if err := d.httpClient.Post(ctx, endpoints.CreateUser, req, &resp); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

// CheckUsername checks if a username exists
func (d *UserDataSource) CheckUsername(ctx context.Context, username string) (bool, error) {
	path := fmt.Sprintf(endpoints.CheckUsername, username)

	var resp responses.UsernameExistsResponse
	if err := d.httpClient.Post(ctx, path, nil, &resp); err != nil {
		return false, fmt.Errorf("failed to check username %s: %w", username, err)
	}
	return resp.Exists, nil
}

// GetAllUsers returns all users with pagination
func (d *UserDataSource) GetAllUsers(ctx context.Context) (interface{}, string, error) {
	var resp responses.PaginatedUsersResponse

	if err := d.httpClient.Get(ctx, endpoints.GetAllUsers, nil, &resp); err != nil {
		return nil, "", fmt.Errorf("failed to get all users: %w", err)
	}

	return resp.Users, resp.NextCursor, nil
}

// UpdateUser updates a user
func (d *UserDataSource) UpdateUser(ctx context.Context, id string, req requests.UpdateUserRequest) error {
	var resp responses.MessageResponse
	path := fmt.Sprintf(endpoints.UpdateUser, id)
	if err := d.httpClient.Put(ctx, path, req, &resp); err != nil {
		return fmt.Errorf("failed to update user %s: %w", id, err)
	}
	return nil
}

// PatchUser patches a user
func (d *UserDataSource) PatchUser(ctx context.Context, id string, req requests.PatchUserRequest) error {
	var resp responses.MessageResponse
	path := fmt.Sprintf(endpoints.UpdateUser, id)
	if err := d.httpClient.Patch(ctx, path, req, &resp); err != nil {
		return fmt.Errorf("failed to patch user %s: %w", id, err)
	}
	return nil
}

// DeleteUser deletes a user
func (d *UserDataSource) DeleteUser(ctx context.Context, id string) error {
	var resp responses.MessageResponse
	path := fmt.Sprintf(endpoints.DeleteUser, id)
	if err := d.httpClient.Delete(ctx, path, &resp); err != nil {
		return fmt.Errorf("failed to delete user %s: %w", id, err)
	}
	return nil
}
