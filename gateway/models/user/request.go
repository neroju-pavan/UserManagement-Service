package user

import (
	"gateway/errors"
	"regexp"
	"unicode"
)

// -----------------------------------------------------
// CREATE USER REQUEST
// -----------------------------------------------------
type CreateUserRequest struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	MobileNumber string `json:"mobile_number"`
}

func (r *CreateUserRequest) Validate() error {
	if r.Name == "" || r.Email == "" || r.Username == "" || r.Password == "" {
		return errors.ErrMissingField
	}

	if !isValidEmail(r.Email) {
		return errors.ErrInvalidEmail
	}

	if r.MobileNumber != "" && !isValidMobile(r.MobileNumber) {
		return errors.ErrInvalidField
	}

	if err := validatePassword(r.Password); err != nil {
		return err
	}
	return nil
}

// -----------------------------------------------------
// UPDATE USER REQUEST (PUT – all fields required except mobile)
// -----------------------------------------------------
type UpdateUserRequest struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Username     string `json:"username"`
	MobileNumber string `json:"mobile_number"`
}

func (r *UpdateUserRequest) Validate() error {
	if r.Name == "" || r.Email == "" || r.Username == "" {
		return errors.ErrMissingField
	}

	if !isValidEmail(r.Email) {
		return errors.ErrInvalidEmail
	}

	if r.MobileNumber != "" && !isValidMobile(r.MobileNumber) {
		return errors.ErrInvalidField
	}

	return nil
}

// Only validate fields that are provided
type PatchUserRequest struct {
	Name         *string `json:"name"`
	Email        *string `json:"email"`
	Username     *string `json:"username"`
	MobileNumber *string `json:"mobile_number"`
}

func (r *PatchUserRequest) Validate() error {

	if r.Email != nil && !isValidEmail(*r.Email) {
		return errors.ErrInvalidEmail
	}

	if r.MobileNumber != nil && !isValidMobile(*r.MobileNumber) {
		return errors.ErrInvalidField
	}

	return nil
}

//
// -----------------------------------------------------
// COMMON VALIDATION HELPERS
// -----------------------------------------------------
//

func isValidEmail(email string) bool {
	reg := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return reg.MatchString(email)
}

func isValidMobile(m string) bool {
	reg := regexp.MustCompile(`^[0-9]{10}$`)
	return reg.MatchString(m)
}

func validatePassword(password string) error {
	var (
		hasMinLen  = len(password) >= 8
		hasUpper   bool
		hasLower   bool
		hasDigit   bool
		hasSpecial bool
	)

	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		case unicode.IsPunct(ch) || unicode.IsSymbol(ch):
			hasSpecial = true
		}
	}

	if !(hasMinLen && hasUpper && hasLower && hasDigit && hasSpecial) {
		return errors.ErrWeakPassword
	}

	return nil
}
