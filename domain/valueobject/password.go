package valueobject

import "errors"

type Password struct {
	hash string
}

func NewPassword(plant string) (Password, error) {
	if len(plant) < 8 {
		return Password{}, errors.New("password must be at least 8 characters")
	}

	return Password{hash: plant}, nil
}

func (p *Password) Hash() string {
	return p.hash
}
