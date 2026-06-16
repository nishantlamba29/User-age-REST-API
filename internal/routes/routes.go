package routes

import (
	"user-age-api/internal/handler"

	"github.com/gofiber/fiber/v2"
)

// Setup registers all the API routes for the application.
//
// What is routing?
//   - Routing maps HTTP methods + URL paths to handler functions.
//   - When a request comes in (e.g., GET /users), Fiber looks up the matching route
//     and calls the corresponding handler function.
//
// Our routes:
//   POST   /users      → Create a new user
//   GET    /users      → List all users
//   GET    /users/:id  → Get a specific user by ID
//   PUT    /users/:id  → Update a specific user
//   DELETE /users/:id  → Delete a specific user
//
// The ":id" part is a URL parameter — Fiber extracts it automatically.
// For example, GET /users/5 → :id = 5
func Setup(app *fiber.App, userHandler *handler.UserHandler) {
	// Group all user routes under /users.
	// This avoids repeating "/users" in every route definition.
	users := app.Group("/users")

	users.Post("/", userHandler.CreateUser)     // POST /users
	users.Get("/", userHandler.ListUsers)        // GET /users
	users.Get("/:id", userHandler.GetUser)       // GET /users/:id
	users.Put("/:id", userHandler.UpdateUser)    // PUT /users/:id
	users.Delete("/:id", userHandler.DeleteUser) // DELETE /users/:id
}
