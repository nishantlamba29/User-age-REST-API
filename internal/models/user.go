package models

// CreateUserRequest represents the JSON body sent by the client when creating a user.
//
// Example JSON:
//
//	{
//	    "name": "Alice",
//	    "dob": "1990-05-10"
//	}
//
// Tags explained:
//   - `json:"name"` tells Go how to map JSON fields to struct fields.
//   - `validate:"required"` tells go-playground/validator that this field must not be empty.
type CreateUserRequest struct {
	Name string `json:"name" validate:"required"` // User's name — must not be empty
	Dob  string `json:"dob"  validate:"required"` // Date of birth in YYYY-MM-DD format
}

// UpdateUserRequest represents the JSON body sent when updating a user.
// It has the same fields as CreateUserRequest, but we keep them separate
// for clarity and future flexibility (e.g., you might want to make some fields optional later).
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required"`
	Dob  string `json:"dob"  validate:"required"`
}

// UserResponse represents the JSON data we send back to the client.
//
// Example response for GET /users/1:
//
//	{
//	    "id": 1,
//	    "name": "Alice",
//	    "dob": "1990-05-10",
//	    "age": 35
//	}
//
// Why is Age a pointer (*int)?
//   - A pointer can be "nil" (no value).
//   - With `omitempty`, if Age is nil, it won't appear in the JSON response.
//   - This is useful because POST and PUT responses don't include age,
//     but GET responses do.
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  *int   `json:"age,omitempty"` // Only included in GET responses
}

// ErrorResponse is a simple struct for sending error messages to the client.
//
// Example:
//
//	{
//	    "error": "user not found"
//	}
type ErrorResponse struct {
	Error string `json:"error"`
}
