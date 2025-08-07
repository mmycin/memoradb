package auth

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type User struct {
	Username string
	Password string
}

func (u *User) Validate() error {
	return validation.ValidateStruct(u,
		validation.Field(&u.Username, validation.Required, validation.Length(3, 20)),
		validation.Field(
			&u.Password,
			validation.Required,
			validation.Length(4, 20),
		),
	)
}
