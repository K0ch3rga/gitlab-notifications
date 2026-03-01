package sqlite3

import (
	"context"
	"database/sql"
	"example/gitlab-notifications/internal/entity"
	"fmt"

	_ "modernc.org/sqlite"
)

type UserDatabase struct {
	db *sql.DB
}

func CreateUserDatabase() (*UserDatabase, error) {
	db, err := sql.Open("sqlite", "./users.db")

	if err != nil {
		return nil, fmt.Errorf("can't open user database %w", err)
	}

	// if err = db.Ping(); err != nil {
	// 	return nil, err
	// }

	return &UserDatabase{
		db: db,
	}, nil
}

func (udb *UserDatabase) Init(ctx context.Context) error {
	q := `
	CREATE TABLE IF NOT EXISTS user (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		token TEXT NOT NULL,
		description TEXT,
		created_at INTEGER,
		chat_id INTEGER
	)`
	_, err := udb.db.ExecContext(ctx, q)
	return err
}

func (udb *UserDatabase) CreateUserToken(ctx context.Context, token string, description string) error {
	q := `INSERT INTO user (token, description, created_at) VALUES (?, ?, strftime('%s', 'now'))`
	_, err := udb.db.ExecContext(ctx, q, token, description)
	return err
}

func (udb *UserDatabase) AddUser(ctx context.Context, token string, chat int64) error {
	q := `UPDATE user SET chat_id = ? WHERE token = ?`
	res, err := udb.db.ExecContext(ctx, q, chat, token)
	if err != nil {
		return fmt.Errorf("can't save user: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't determine rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("no user found with token %s", token)
	}
	return nil
}

func (udb *UserDatabase) GetChatById(ctx context.Context, id string) (*entity.User, error) {
	q := `SELECT id, token, description, created_at, chat_id FROM user WHERE id = ?`
	row := udb.db.QueryRowContext(ctx, q, id)
	var user entity.User
	err := row.Scan(&user.Token, &user.Token, &user.Description, &user.CreationDate, &user.ChatId)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("can't get user: %w", err)
	}
	return &user, nil
}

func (udb *UserDatabase) GetAllUsers(ctx context.Context) (*[]entity.User, error) {
	q := `SELECT id, token, description, created_at, chat_id FROM user`
	rows, err := udb.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("can't get all users: %w", err)
	}
	defer rows.Close()

	var users []entity.User
	for rows.Next() {
		var u entity.User
		if err := rows.Scan(&u.Token, &u.Token, &u.Description, &u.CreationDate, &u.ChatId); err != nil {
			return nil, fmt.Errorf("can't scan user: %w", err)
		}
		users = append(users, u)
	}
	return &users, nil
}

func (udb *UserDatabase) GetUser(ctx context.Context, id string) (*entity.User, error) {
	q := `SELECT id, token, description, created_at, chat_id FROM user WHERE id = ?`
	row := udb.db.QueryRowContext(ctx, q, id)
	var u entity.User
	err := row.Scan(&u.Token, &u.Token, &u.Description, &u.CreationDate, &u.ChatId)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("can't get user: %w", err)
	}
	return &u, nil
}

func (udb *UserDatabase) DeleteUser(ctx context.Context, userId string) error {
	q := `DELETE FROM user WHERE id = ?`
	res, err := udb.db.ExecContext(ctx, q, userId)
	if err != nil {
		return fmt.Errorf("can't delete user: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't get rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("no user found with id %s", userId)
	}
	return nil
}
