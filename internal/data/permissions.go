package data

import (
	"context"
	"database/sql"
	"time"

	"github.com/lib/pq"
)

// contains
type Permissions []string

func (p Permissions) Include(code string) bool {
	for _, v := range p {
		if code == v {
			return true
		}
	}
	return false
}

type PermissonStorer interface {
	GetAllForUser(userID int64) (Permissions, error)
	AddForUser(userID int64, codes ...string) error
}

type PermissonStore struct {
	DB *sql.DB
}

func (p *PermissonStore) GetAllForUser(userID int64) (Permissions, error) {
	stmt := `
		SELECT permissions.code 
		FROM permissions 
		INNER JOIN users_permisions ON permissions.id = users_permisions.permission_id
		INNER JOIN users ON users.id = users_permisions.user_id
		WHERE users.id = $1
	`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := p.DB.QueryContext(ctx, stmt, userID)
	if err != nil {
		return nil, err
	}

	var permissions Permissions
	for rows.Next() {
		var permission string

		err = rows.Scan(&permission)
		if err != nil {
			return nil, err
		}

		permissions = append(permissions, permission)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return permissions, nil

}

func (p *PermissonStore) AddForUser(userID int64, codes ...string) error {
	stmt := `
		INSERT INTO users_permisions (user_id, permission_id)
		SELECT $1, permissions.id 
		FROM permissions 
		WHERE permissions.code = ANY($2);	
	`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := p.DB.ExecContext(ctx, stmt, userID, pq.Array(codes))
	return err

}
