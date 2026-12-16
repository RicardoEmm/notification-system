package domain

import (
	"net/mail"
	"strings"
)

type RegisterInput struct {
	Name  string
	Email string
}

type Register struct {
	Name  string
	Email string
}

type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

func (r *RegisterInput) Normalize() (RegisterInput, error) {
	name := strings.TrimSpace(r.Name)
	email := strings.TrimSpace(r.Email)

	validationErrors := make(map[string]string)

	if name == "" {
		validationErrors["name"] = "required"
	}

	if email == "" {
		validationErrors["email"] = "required"
	} else if _, err := mail.ParseAddress(email); err != nil {
		validationErrors["email"] = "invalid format"
	}

	if len(validationErrors) > 0 {
		return RegisterInput{}, &ValidationError{
			Fields: validationErrors,
		}
	}

	return RegisterInput{
		Name:  name,
		Email: email,
	}, nil
}
