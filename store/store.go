package store

import (
	"maps"

	"github.com/google/uuid"
	"github.com/matheuspiegas/inmemorycrud/models"
)

type usersMap map[models.ID]models.User

type Application struct {
	Data usersMap
}

func NewApplication() *Application {

	return &Application{
		Data: make(map[models.ID]models.User),
	}
}

type insertUserResponse struct {
	ID        models.ID
	FirstName string
	LastName  string
	Biography string
}

func Insert(app *Application, newUser models.User) insertUserResponse {

	id := uuid.New()

	app.Data[models.ID(id)] = newUser

	return insertUserResponse{
		ID:        models.ID(id),
		FirstName: newUser.FirstName,
		LastName:  newUser.LastName,
		Biography: newUser.Biography,
	}
}

func FindAll(app *Application) usersMap {
	cpy := make(usersMap, len(app.Data))

	maps.Copy(cpy, app.Data)

	return cpy
}

func FindById(app *Application, id models.ID) *models.User {
	user, ok := app.Data[id]
	if !ok {
		return nil
	}
	return &user
}

func Update(app *Application, id models.ID, userUpdates models.User) models.User {
	user := FindById(app, id)
	if user == nil {
		return models.User{}
	}

	app.Data[id] = models.User{
		FirstName: userUpdates.FirstName,
		LastName:  userUpdates.LastName,
		Biography: userUpdates.Biography,
	}

	updatedUser, ok := app.Data[id]
	if !ok {
		return models.User{}
	}

	return updatedUser
}

func Delete(app *Application, id models.ID) models.User {
	user := FindById(app, id)
	if user == nil {
		return models.User{}
	}
	delete(app.Data, id)
	return *user
}
