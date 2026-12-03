package main

import "database/sql"

type SQLRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *SQLRepository  {
	return &SQLRepository{
		db: db,
	}
}