package models

import "github.com/google/uuid"

type ID uuid.UUID
type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}
