package model

import (
	"context"
	"fmt"

	"example.com/db-transactions/db"
)

type User struct {
	ID       int64
	Name     string
	Password string
	Email    string
	Profile
}

type Profile struct {
	ID int64
	UserId int64
	Avatar string
}

func (u *User) CreateUser() (int64, error) {

	ctx := context.Background()

	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}

	defer func(){
		fmt.Println("Rolling back...")
		tx.Rollback()
	}()

	stmt, err := tx.PrepareContext(ctx, "INSERT INTO users(name, email, password) VALUES(?, ?, ?)")
	if err != nil {
		return 0, err
	}

	defer stmt.Close()

	row, err := stmt.Exec(u.Name, u.Email, u.Password)

	if err != nil {
		return 0, err
	}

	lastUserId, err := row.LastInsertId()

	if err != nil {
		return 0, err
	}

	st, err := tx.PrepareContext(ctx, "INSERT INTO profiles(user_id, avatar) VALUES(?, ?)")
	if err != nil {
		return 0, err
	}

	row, err = st.Exec(lastUserId, u.Avatar)
	if err != nil {
		return 0, err
	}

	defer st.Close()

	err = tx.Commit()
	if err != nil {
		return 0, err
	}

	fmt.Println("commit has run, rolling back is useless")


	return lastUserId, nil

}
