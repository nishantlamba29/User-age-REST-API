package handler

import (
	"strconv"

	"user-age-api/internal/models"
	"user-age-api/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// UserHandler handles HTTP requests for user endpoints.
//
// What is a handler?
//   - A handler is a function that processes an incoming HTTP request.
//   - It reads the request data, calls the service layer, and sends back a response.
//   - Think of it as the "receptionist" — it receives requests and delegates work.
//
// Flow: HTTP Request → Router → Handler → Service → Repository → Database
type UserHandler struct {
	service  *service.UserService   // The service layer that does the actual work
	logger   *zap.Logger            // For logging
	validate *validator.Validate    // For validating request data
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(service *service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service:  service,
		logger:   logger,
		validate: validator.New(), // Create a new validator instance
	}
}

// CreateUser handles POST /users
// It reads the request body, validates it, and creates a new user.
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	// Step 1: Parse the JSON request body into our struct.
	// BodyParser reads the JSON and fills in the struct fields.
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid request body",
		})
	}

	// Step 2: Validate the request using go-playground/validator.
	// This checks the `validate` tags on the struct (e.g., "required").
	if err := h.validate.Struct(req); err != nil {
		h.logger.Error("validation failed", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "validation failed: name and dob are required",
		})
	}

	// Step 3: Call the service layer to create the user.
	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Step 4: Return the created user with HTTP 201 (Created).
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser handles GET /users/:id
// It reads the user ID from the URL and fetches the user.
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	// Read the "id" parameter from the URL (e.g., /users/1 → id = "1").
	// c.Params("id") returns a string, so we need to convert it to an integer.
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid user ID",
		})
	}

	// Call the service layer to fetch the user (which also calculates age).
	user, err := h.service.GetUserByID(c.Context(), int32(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return the user with HTTP 200 (OK).
	return c.Status(fiber.StatusOK).JSON(user)
}

// ListUsers handles GET /users
// It fetches all users with their calculated ages.
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	// Call the service layer to get all users.
	users, err := h.service.ListUsers(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return the list of users with HTTP 200 (OK).
	return c.Status(fiber.StatusOK).JSON(users)
}

// UpdateUser handles PUT /users/:id
// It reads the user ID and request body, then updates the user.
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	// Step 1: Read and validate the user ID from the URL.
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid user ID",
		})
	}

	// Step 2: Parse the JSON request body.
	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid request body",
		})
	}

	// Step 3: Validate the request.
	if err := h.validate.Struct(req); err != nil {
		h.logger.Error("validation failed", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "validation failed: name and dob are required",
		})
	}

	// Step 4: Call the service layer to update the user.
	user, err := h.service.UpdateUser(c.Context(), int32(id), req)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return the updated user with HTTP 200 (OK).
	return c.Status(fiber.StatusOK).JSON(user)
}

// DeleteUser handles DELETE /users/:id
// It reads the user ID and deletes the user.
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	// Read and validate the user ID.
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid user ID",
		})
	}

	// Call the service layer to delete the user.
	err = h.service.DeleteUser(c.Context(), int32(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return HTTP 204 (No Content) — the standard response for successful deletes.
	// No body is sent with a 204 response.
	return c.SendStatus(fiber.StatusNoContent)
}
