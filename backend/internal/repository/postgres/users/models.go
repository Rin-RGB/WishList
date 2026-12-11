package repository_users

import "time"

type userRow struct {
	id       string
	email    string
	nickname string
	birthday *time.Time
}

type userCredentialsRow struct {
	id           string
	passwordHash string
	isAdmin      bool
}
