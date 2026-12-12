package repository_users

type passwordVerifier interface {
	VerifyPassword(password, hash string) error
}
