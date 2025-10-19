package helpers

import (
	"database/sql"
	"fmt"

	"github.com/ThePratikSah/goapi/models"
)

func GetUsers(db *sql.DB, limit int) ([]models.User, error) {
	rows, err := db.Query("SELECT id, name, email FROM users LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var u models.User

		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	// check for errors from iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return users, nil
}

func CreateUser() {

}
