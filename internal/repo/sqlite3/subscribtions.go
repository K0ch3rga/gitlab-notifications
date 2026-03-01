package sqlite3

import (
	"context"
	"database/sql"
	"example/gitlab-notifications/internal/entity"
	"fmt"

	_ "modernc.org/sqlite"
)

type SubscribtionDatabase struct {
	db *sql.DB
}

func CreateSubscribtionDatabase() (*SubscribtionDatabase, error) {
	db, err := sql.Open("sqlite", "./subscribtions.db")

	if err != nil {
		return nil, fmt.Errorf("can't open subscribtion database %w", err)
	}

	// if err = db.Ping(); err != nil {
	// 	return nil, err
	// }

	return &SubscribtionDatabase{
		db: db,
	}, nil
}

func (udb *SubscribtionDatabase) Init(ctx context.Context) error {
	q := `CREATE TABLE IF NOT EXISTS subscriptions ( id INTEGER PRIMARY KEY AUTOINCREMENT, user TEXT NOT NULL, project TEXT NOT NULL )`
	_, err := udb.db.ExecContext(ctx, q)
	return err
}

func (udb *SubscribtionDatabase) AddSubscription(ctx context.Context, user string, project string) error {
	q := `INSERT INTO subscriptions (user, project) VALUES (?, ?)`
	_, err := udb.db.ExecContext(ctx, q, user, project)
	return err
}

func (udb *SubscribtionDatabase) DeleteSubscription(ctx context.Context, id string) error {
	q := `DELETE FROM subscriptions WHERE id = ?`
	_, err := udb.db.ExecContext(ctx, q, id)
	return err
}

func (udb *SubscribtionDatabase) GetAllSubscribtionsByUser(ctx context.Context, userId string) (*[]entity.Subscribtion, error) {
	q := `SELECT id, user, project FROM subscriptions WHERE user = ?`
	rows, err := udb.db.QueryContext(ctx, q, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []entity.Subscribtion
	for rows.Next() {
		var s entity.Subscribtion
		if err := rows.Scan(&s.Id, &s.UserId, &s.ProjectId); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return &subs, nil
}

func (udb *SubscribtionDatabase) GetSubscribtionById(ctx context.Context, id string) (*entity.Subscribtion, error) {
	q := `SELECT id, user, project FROM subscriptions WHERE id = ?`
	row := udb.db.QueryRowContext(ctx, q, id)
	var s entity.Subscribtion
	if err := row.Scan(&s.Id, &s.UserId, &s.ProjectId); err != nil {
		return nil, err
	}
	return &s, nil
}

func (udb *SubscribtionDatabase) GetUserProjectSubscribtion(ctx context.Context, user string, project string) (*[]entity.Subscribtion, error) {
	q := `SELECT id, user, project FROM subscriptions WHERE user = ? AND project = ?`
	rows, err := udb.db.QueryContext(ctx, q, user, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []entity.Subscribtion
	for rows.Next() {
		var s entity.Subscribtion
		if err := rows.Scan(&s.Id, &s.UserId, &s.ProjectId); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return &subs, nil
}
