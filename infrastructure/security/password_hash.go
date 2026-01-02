package security

import (
	"fmt"

	"github.com/elsyarif/boilerplate-gin/domain/service"
	"golang.org/x/crypto/bcrypt"
)

type passwordHash struct{}

func (p passwordHash) Hash(password string) string {
	fmt.Println("implement security password hash")
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return ""
	}

	return string(bytes)
}

func (p passwordHash) Compare(password, hash string) bool {
	fmt.Println("implement security password Compare")
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

	return err == nil
}

func NewPasswordHash() service.PasswordHash {
	return &passwordHash{}
}
