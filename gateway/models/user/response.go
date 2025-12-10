package user

// Generic success message
type MessageResponse struct {
	Message string `json:"message"`
}

// Generic error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// Username check response
type UsernameExistsResponse struct {
	Exists bool `json:"exists"`
}

// Paginated users response
type PaginatedUsersResponse struct {
	Users      interface{} `json:"users"`
	NextCursor string      `json:"next_cursor"`
}
