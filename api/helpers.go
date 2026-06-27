package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/matheuspiegas/inmemorycrud/models"
)

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (v *ValidationError) Error() string {
	errMessage := "Validation error on field '" + v.Field + "': " + v.Message
	return errMessage
}

func sendJSON(w http.ResponseWriter, resp Response, code int) {
	w.WriteHeader(code)

	if resp.Error == "" {
		if err := json.NewEncoder(w).Encode(&resp.Data); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

	if err := json.NewEncoder(w).Encode(&resp); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

func validateUserSchema(schema *models.User) error {
	firstName := schema.FirstName
	lastName := schema.LastName
	biography := schema.Biography

	isMissingFields := strings.TrimSpace(firstName) == "" || strings.TrimSpace(lastName) == "" || strings.TrimSpace(biography) == ""
	if isMissingFields {
		return &ValidationError{
			Field:   "first_name, last_name, biography",
			Message: "all fields are required",
		}
	}

	if utf8.RuneCountInString(firstName) < 2 || utf8.RuneCountInString(firstName) > 20 {
		return &ValidationError{
			Field:   "first_name",
			Message: "first name must be between 2 and 20 characters",
		}
	}

	if utf8.RuneCountInString(lastName) < 2 || utf8.RuneCountInString(lastName) > 20 {
		return &ValidationError{
			Field:   "last_name",
			Message: "last name must be between 2 and 20 characters",
		}
	}

	if utf8.RuneCountInString(biography) < 20 || utf8.RuneCountInString(biography) > 450 {
		return &ValidationError{
			Field:   "biography",
			Message: "biography must be between 20 and 450 characters",
		}
	}
	return nil
}
