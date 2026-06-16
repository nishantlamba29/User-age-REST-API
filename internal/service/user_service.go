package service

import (
	"context"
	"fmt"
	"time"

	"user-age-api/db/sqlc"
	"user-age-api/internal/models"
	"user-age-api/internal/repository"

	"go.uber.org/zap"
)

// UserService handles the business logic for user operations.
//
// What is a "service layer"?
//   - It sits between the handler (HTTP) and the repository (database).
//   - It contains business rules — logic that's specific to your application.
//   - In our case, the main business logic is calculating age from date of birth.
//
// Flow: Handler → Service → Repository → Database
type UserService struct {
	repo   repository.UserRepository // Used to talk to the database
	logger *zap.Logger               // Used for logging
}

// NewUserService creates a new UserService.
// It takes a repository and logger as dependencies.
func NewUserService(repo repository.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		repo:   repo,
		logger: logger,
	}
}

// CreateUser validates the input, saves the user to the database,
// and returns the created user data.
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
	// Parse the date of birth string into a time.Time value.
	// "2006-01-02" is Go's special reference date format for YYYY-MM-DD.
	// (It's always this exact date — Jan 2, 2006 — it's just how Go works!)
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		s.logger.Error("invalid date format", zap.String("dob", req.Dob), zap.Error(err))
		return nil, fmt.Errorf("invalid date format, expected YYYY-MM-DD")
	}

	// Call the repository to insert the user into the database.
	id, err := s.repo.Create(ctx, sqlc.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return nil, fmt.Errorf("failed to create user")
	}

	s.logger.Info("user created successfully",
		zap.Int64("id", id),
		zap.String("name", req.Name),
	)

	// Return the response. Note: no "age" field for create responses.
	return &models.UserResponse{
		ID:   int32(id),
		Name: req.Name,
		Dob:  req.Dob,
	}, nil
}

// GetUserByID fetches a user and calculates their age dynamically.
func (s *UserService) GetUserByID(ctx context.Context, id int32) (*models.UserResponse, error) {
	// Fetch the user from the database.
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("failed to get user", zap.Int32("id", id), zap.Error(err))
		return nil, fmt.Errorf("user not found")
	}

	// Calculate the age from the date of birth.
	age := calculateAge(user.Dob)

	s.logger.Info("user fetched", zap.Int32("id", id))

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"), // Format time.Time back to YYYY-MM-DD string
		Age:  &age,                           // Include age in GET response
	}, nil
}

// ListUsers fetches all users and calculates each user's age.
func (s *UserService) ListUsers(ctx context.Context) ([]models.UserResponse, error) {
	// Fetch all users from the database.
	users, err := s.repo.List(ctx)
	if err != nil {
		s.logger.Error("failed to list users", zap.Error(err))
		return nil, fmt.Errorf("failed to list users")
	}

	// Convert each database user to a response with calculated age.
	var response []models.UserResponse
	for _, user := range users {
		age := calculateAge(user.Dob)
		response = append(response, models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			Dob:  user.Dob.Format("2006-01-02"),
			Age:  &age,
		})
	}

	// If there are no users, return an empty array instead of null.
	if response == nil {
		response = []models.UserResponse{}
	}

	s.logger.Info("users listed", zap.Int("count", len(response)))

	return response, nil
}

// UpdateUser validates the input and updates the user in the database.
func (s *UserService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
	// First, check if the user exists.
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("user not found for update", zap.Int32("id", id), zap.Error(err))
		return nil, fmt.Errorf("user not found")
	}

	// Parse the new date of birth.
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		s.logger.Error("invalid date format", zap.String("dob", req.Dob), zap.Error(err))
		return nil, fmt.Errorf("invalid date format, expected YYYY-MM-DD")
	}

	// Update the user in the database.
	err = s.repo.Update(ctx, sqlc.UpdateUserParams{
		Name: req.Name,
		Dob:  dob,
		ID:   id,
	})
	if err != nil {
		s.logger.Error("failed to update user", zap.Error(err))
		return nil, fmt.Errorf("failed to update user")
	}

	s.logger.Info("user updated successfully", zap.Int32("id", id))

	// Return the updated data. Note: no "age" field for update responses.
	return &models.UserResponse{
		ID:   id,
		Name: req.Name,
		Dob:  req.Dob,
	}, nil
}

// DeleteUser removes a user from the database.
func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	// First, check if the user exists.
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("user not found for delete", zap.Int32("id", id), zap.Error(err))
		return fmt.Errorf("user not found")
	}

	// Delete the user.
	err = s.repo.Delete(ctx, id)
	if err != nil {
		s.logger.Error("failed to delete user", zap.Error(err))
		return fmt.Errorf("failed to delete user")
	}

	s.logger.Info("user deleted successfully", zap.Int32("id", id))
	return nil
}

// calculateAge computes a person's age from their date of birth.
//
// How it works:
//  1. Get the current year and the birth year → subtract to get a rough age.
//  2. Check if the birthday has already occurred this year.
//  3. If the birthday hasn't happened yet this year, subtract 1.
//
// Example:
//   - DOB: 1990-05-10, Today: 2026-06-16 → Age = 2026 - 1990 = 36
//     May 10 has passed, so age stays 36. ✓
//   - DOB: 1990-08-20, Today: 2026-06-16 → Age = 2026 - 1990 = 36
//     August 20 hasn't passed yet, so age = 36 - 1 = 35. ✓
func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// Check if the birthday hasn't occurred yet this year.
	// We compare month first, then day.
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	return age
}
