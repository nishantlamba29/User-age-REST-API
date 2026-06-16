-- This migration creates the "users" table.
-- "Up" migrations move the database forward (create tables, add columns, etc.).

CREATE TABLE IF NOT EXISTS users (
    id   INT AUTO_INCREMENT PRIMARY KEY,  -- Unique identifier, auto-incremented by MySQL
    name TEXT NOT NULL,                    -- User's name, cannot be empty
    dob  DATE NOT NULL                    -- Date of birth, stored as YYYY-MM-DD
);
