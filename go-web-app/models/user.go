package models


type User struct {
	ID       int64
	Name     string
	Password string
	Email    string
	Profile Profile
}

type Profile struct {
	ID int64
	UserId int64
	Avatar string
}
