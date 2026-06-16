package repository

import (
	"context"

	"user-age-api/db/sqlc"
)

// UserRepository defines the methods for interacting with the users table.
//
// Why use an interface?
//   - It defines a "contract" — any struct that implements these methods can be used.
//   - This makes testing easier — you can create a mock/fake repository for tests.
//   - It decouples the service layer from the database implementation.
//
// Think of it as a menu at a restaurant — it tells you what's available,
// but the kitchen (implementation) can change without affecting the menu.
type UserRepository interface {
	Create(ctx context.Context, arg sqlc.CreateUserParams) (int64, error)
	GetByID(ctx context.Context, id int32) (sqlc.User, error)
	List(ctx context.Context) ([]sqlc.User, error)
	Update(ctx context.Context, arg sqlc.UpdateUserParams) error
	Delete(ctx context.Context, id int32) error
}

// userRepository is the concrete (real) implementation of UserRepository.
// It uses the SQLC-generated Queries to talk to the database.
// Note: the struct name starts with a lowercase letter, making it "unexported" (private).
// Outside code uses the interface (UserRepository), not this struct directly.
type userRepository struct {
	queries *sqlc.Queries
}

// NewUserRepository creates a new UserRepository.
// This is a "constructor function" — a common Go pattern for creating structs.
func NewUserRepository(queries *sqlc.Queries) UserRepository {
	return &userRepository{queries: queries}
}

// Create inserts a new user into the database and returns the new ID.
func (r *userRepository) Create(ctx context.Context, arg sqlc.CreateUserParams) (int64, error) {
	return r.queries.CreateUser(ctx, arg)
}

// GetByID fetches a user by their ID.
func (r *userRepository) GetByID(ctx context.Context, id int32) (sqlc.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

// List fetches all users from the database.
func (r *userRepository) List(ctx context.Context) ([]sqlc.User, error) {
	return r.queries.ListUsers(ctx)
}

// Update modifies an existing user's name and date of birth.
func (r *userRepository) Update(ctx context.Context, arg sqlc.UpdateUserParams) error {
	return r.queries.UpdateUser(ctx, arg)
}

// Delete removes a user from the database.
func (r *userRepository) Delete(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}
