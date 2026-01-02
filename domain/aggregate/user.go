package aggregate

import (
	"github.com/elsyarif/boilerplate-gin/domain/entity"
	"github.com/elsyarif/boilerplate-gin/domain/valueobject"
)

type UserAggregate struct {
	user     *entity.User
	email    valueobject.Email
	password valueobject.Password
}

func NewUserAggregate(name, username, email, password string) (*UserAggregate, error) {

	emailVO, err := valueobject.NewEmail(email)
	if err != nil {
		return nil, err
	}

	passwordVO, err := valueobject.NewPassword(password)
	if err != nil {
		return nil, err
	}

	usr := entity.NewUser(name, emailVO.String(), username)

	err = usr.Validate()
	if err != nil {
		return nil, err
	}

	return &UserAggregate{
		user:     usr,
		email:    emailVO,
		password: passwordVO,
	}, nil
}

func (u *UserAggregate) User() *entity.User {
	return u.user
}
