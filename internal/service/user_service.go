package service

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"user/internal/model"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

type UserService struct {
	db *sql.DB
}

var (
	userService *UserService
	once        sync.Once
)

func GetUserService() *UserService {
	once.Do(func() {
		db, err := sql.Open("mysql", getDSN())
		if err != nil {
			panic(err)
		}
		userService = &UserService{db: db}
	})
	return userService
}

func getDSN() string {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, pass, host, port, name)
}

func (s *UserService) FindUserByID(id string) (*model.User, error) {
	query := `
		SELECT id, name, email, password_hash, role, is_verified, verification_token,
		       created_at, deleted_at, last_login_at, password_changed_at, login_attempts, locked_until
		FROM users
		WHERE id = ? AND deleted_at IS NULL
	`
	row := s.db.QueryRow(query, id)
	var u model.User
	err := row.Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.IsVerified, &u.VerificationToken,
		&u.CreatedAt, &u.DeletedAt, &u.LastLoginAt, &u.PasswordChangedAt, &u.LoginAttempts, &u.LockedUntil,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *UserService) FindAllUsers() ([]model.User, error) {
	query := `
		SELECT id, name, email, password_hash, role, is_verified, verification_token,
		       created_at, deleted_at, last_login_at, password_changed_at, login_attempts, locked_until
		FROM users WHERE deleted_at IS NULL
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(
			&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.IsVerified, &u.VerificationToken,
			&u.CreatedAt, &u.DeletedAt, &u.LastLoginAt, &u.PasswordChangedAt, &u.LoginAttempts, &u.LockedUntil,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *UserService) CreateUser(input model.User) (*model.User, error) {
	input.ID = uuid.NewString()
	input.CreatedAt = time.Now()

	query := `
		INSERT INTO users (
			id, name, email, password_hash, role, is_verified, verification_token,
			created_at, login_attempts
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := s.db.Exec(query,
		input.ID, input.Name, input.Email, input.PasswordHash, input.Role, input.IsVerified,
		input.VerificationToken, input.CreatedAt, input.LoginAttempts,
	)
	if err != nil {
		return nil, err
	}

	return &input, nil
}

func (s *UserService) SoftDeleteUser(id string) error {
	query := `UPDATE users SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`
	res, err := s.db.Exec(query, time.Now(), id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("user not found or already deleted")
	}
	return nil
}
