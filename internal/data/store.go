package data

import (
	"database/sql"
	"errors"
)

var (
	ErrRecordNotFound = errors.New("record not found")
	ErrEditConflict   = errors.New("edit conflict")
	ErrDuplicateEmail = errors.New("duplicate email")
)

type Store struct {
	Movie      MovieStorer
	User       UserStorer
	Token      TokenStorer
	Permission PermissonStorer
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		Movie:      &MovieStore{DB: db},
		User:       &UserStore{DB: db},
		Token:      &TokenModel{DB: db},
		Permission: &PermissonStore{DB: db},
	}
}
