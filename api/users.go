package api

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/matheuspiegas/inmemorycrud/models"
	"github.com/matheuspiegas/inmemorycrud/store"
)

type userSchema struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

type createUserResponse userSchema

func Insert(db *store.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := r.Body

		var schema models.User

		if err := json.NewDecoder(req).Decode(&schema); err != nil {
			res := Response{
				Error: "failed to decode request body",
			}
			sendJSON(w, res, http.StatusBadRequest)
			return
		}

		if err := validateUserSchema(&schema); err != nil {
			sendJSON(w, Response{Error: err.Error()}, http.StatusBadRequest)
			return
		}

		createdUser := store.Insert(db, schema)

		resID := uuid.UUID(createdUser.ID).String()

		res := createUserResponse{
			ID:        resID,
			FirstName: createdUser.FirstName,
			LastName:  createdUser.LastName,
			Biography: createdUser.Biography,
		}
		sendJSON(w, Response{Data: res}, http.StatusCreated)
	}
}

type findAllResponse []userSchema

func FindAll(db *store.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users := store.FindAll(db)

		var usersResponse findAllResponse
		for id, user := range users {
			usersResponse = append(usersResponse, userSchema{
				ID:        uuid.UUID(id).String(),
				FirstName: user.FirstName,
				LastName:  user.LastName,
				Biography: user.Biography,
			})
		}
		sendJSON(w, Response{Data: usersResponse}, http.StatusOK)
	}
}

type findByIdResponse userSchema

func FindById(db *store.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		receivedId := r.PathValue("id")
		if receivedId == "" {
			sendJSON(w, Response{Error: "id cannot be empty"}, http.StatusBadRequest)
			return
		}

		parsedReceivedId, err := uuid.Parse(receivedId)
		if err != nil {
			sendJSON(w, Response{Error: "invalid id"}, http.StatusBadRequest)
			return
		}

		user := store.FindById(db, models.ID(parsedReceivedId))
		if user == nil {
			sendJSON(w, Response{Error: "user with this id not found"}, http.StatusNotFound)
			return
		}

		userResponse := findByIdResponse{
			ID:        receivedId,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Biography: user.Biography,
		}

		sendJSON(w, Response{Data: userResponse}, http.StatusOK)
	}
}

func Update(db *store.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := r.Body
		receivedId := r.PathValue("id")
		if receivedId == "" {
			sendJSON(w, Response{Error: "id cannot be empty"}, http.StatusBadRequest)
			return
		}

		var updateUserBody models.User

		if err := json.NewDecoder(req).Decode(&updateUserBody); err != nil {
			sendJSON(w, Response{Error: "error decoding json"}, http.StatusBadRequest)
			return
		}

		parsedReceivedId, err := uuid.Parse(receivedId)
		if err != nil {
			sendJSON(w, Response{Error: "invalid id"}, http.StatusBadRequest)
			return
		}

		if err := validateUserSchema(&updateUserBody); err != nil {
			sendJSON(w, Response{Error: err.Error()}, http.StatusBadRequest)
			return
		}

		user := store.FindById(db, models.ID(parsedReceivedId))
		if user == nil {
			sendJSON(w, Response{Error: "user with this id not found"}, http.StatusNotFound)
			return
		}

		updatedUser := store.Update(db, models.ID(parsedReceivedId), updateUserBody)

		userResponse := findByIdResponse{
			ID:        receivedId,
			FirstName: updatedUser.FirstName,
			LastName:  updatedUser.LastName,
			Biography: updatedUser.Biography,
		}

		sendJSON(w, Response{Data: userResponse}, http.StatusOK)
	}
}

func Delete(db *store.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		receivedId := r.PathValue("id")
		if receivedId == "" {
			sendJSON(w, Response{Error: "id cannot be empty"}, http.StatusBadRequest)
			return
		}

		parsedReceivedId, err := uuid.Parse(receivedId)
		if err != nil {
			sendJSON(w, Response{Error: "invalid id"}, http.StatusBadRequest)
			return
		}

		user := store.FindById(db, models.ID(parsedReceivedId))
		if user == nil {
			sendJSON(w, Response{Error: "user with this id not found"}, http.StatusNotFound)
			return
		}

		deletedUser := store.Delete(db, models.ID(parsedReceivedId))

		userResponse := findByIdResponse{
			ID:        receivedId,
			FirstName: deletedUser.FirstName,
			LastName:  deletedUser.LastName,
			Biography: deletedUser.Biography,
		}

		sendJSON(w, Response{Data: userResponse}, http.StatusOK)
	}
}
