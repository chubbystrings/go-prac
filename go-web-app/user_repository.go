package main

import (
	"context"
	"database/sql"
	"fmt"
	"example.com/go-wep-app/models"
)


type UserRepository interface {
	CreateUser(user *models.User)  error
	// GetUserByEmail(email string) (*User, error)
	// GetUsers() ([]User, error)
	// Authenticate(email, password string) (int, error)
}

type SQLUserRepository struct {
	SQLRepository
}

func NewSQLUserRepository(db *sql.DB) UserRepository {
	return &SQLUserRepository{
		db: db,
	}
}

func (r *SQLUserRepository) CreateUser(u *models.User) error {

	ctx := context.Background()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return  err
	}

	defer func(){
		fmt.Println("Rolling back...")
		tx.Rollback()
	}()

	stmt, err := tx.PrepareContext(ctx, "INSERT INTO users(name, email, password) VALUES(?, ?, ?)")
	if err != nil {
		return err
	}

	defer stmt.Close()

	row, err := stmt.Exec(u.Name, u.Email, u.Password)

	if err != nil {
		return err
	}

	lastUserId, err := row.LastInsertId()

	if err != nil {
		return err
	}

	st, err := tx.PrepareContext(ctx, "INSERT INTO profiles(user_id, avatar) VALUES(?, ?)")
	if err != nil {
		return err
	}

	row, err = st.Exec(lastUserId, u.Profile.Avatar)
	if err != nil {
		return err
	}

	defer st.Close()

	err = tx.Commit()
	if err != nil {
		return err
	}

	fmt.Println("commit has run, rolling back is useless")

	u.ID = lastUserId
	return nil

}

