package user

import "errors"

type User struct {
	firstName string
	lastName string
	email string
}


func (u *User) ClearUserData() {
	u.email = ""
	u.firstName = ""
	u.lastName = ""
}

func New(firstName, lastName, email string) (*User, error)  {

	if firstName == "" || lastName == "" || email == "" {
		return nil, errors.New("required field missing")
	}

	var newUser = &User{
		firstName: firstName,
		lastName: lastName,
		email: email,
	}

	return newUser, nil

}