package service

type PasswordHash interface {
	Hash(password string) string
	Compare(password, hash string) bool
}
