package valueobject

import (
	"errors"
	"regexp"
)

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	if !isValidEmail(value) {
		return Email{}, errors.New("invalid email")
	}

	return Email{value: value}, nil
}

func (e *Email) String() string {
	return e.value
}

func isValidEmail(email string) bool {
	regex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	return regexp.MustCompile(regex).MatchString(email)
}
