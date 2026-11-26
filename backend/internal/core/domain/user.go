package core_domain

import "time"

type ID string

type User struct {
	PublicProfile
	Email    string
	Birthday *time.Time
}

type PublicProfile struct {
	ID       ID
	Nickname string
}

type Credentials struct {
	Email    string
	Password string
}

type Registration struct {
	Credentials
	Nickname string
	Birthday *time.Time
}

type AccessToken struct {
	Value     string
	ExpiresAt time.Time
}
