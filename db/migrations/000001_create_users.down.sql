-- This migration undoes the "up" migration.
-- "Down" migrations move the database backward (drop tables, remove columns, etc.).
-- This is useful when you need to roll back a change.

DROP TABLE IF EXISTS users;
