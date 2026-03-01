package sqlite3

import (
	"context"
	"database/sql"
	"example/gitlab-notifications/internal/entity"
	"fmt"

	_ "modernc.org/sqlite"
)

type ProjectDatabase struct {
	db *sql.DB
}

func CreateProjectDatabase() (*ProjectDatabase, error) {
	db, err := sql.Open("sqlite", "./projects.db")

	if err != nil {
		return nil, fmt.Errorf("can't open project database %w", err)
	}

	// if err = db.Ping(); err != nil {
	// 	return nil, err
	// }

	return &ProjectDatabase{
		db: db,
	}, nil
}

func (pdb *ProjectDatabase) Init(ctx context.Context) error {
	q := `CREATE TABLE IF NOT EXISTS projects ( id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE	)`
	_, err := pdb.db.ExecContext(ctx, q)
	return err
}

func (pdb *ProjectDatabase) CreateProject(ctx context.Context, name string) error {
	q := `INSERT INTO projects (name) VALUES (?)`
	_, err := pdb.db.ExecContext(ctx, q, name)
	return err
}

func (pdb *ProjectDatabase) DeleteProject(ctx context.Context, id int) error {
	q := `DELETE FROM projects WHERE id = ?`
	_, err := pdb.db.ExecContext(ctx, q, id)
	return err
}

func (pdb *ProjectDatabase) FindProjectByName(ctx context.Context, name string) (*entity.Project, error) {
	q := `SELECT id, name FROM projects WHERE name = ?`
	row := pdb.db.QueryRowContext(ctx, q, name)
	var p entity.Project
	if err := row.Scan(&p.Id, &p.Name); err != nil {
		return nil, err
	}
	return &p, nil
}

func (pdb *ProjectDatabase) GetAllProjects(ctx context.Context) (*[]entity.Project, error) {
	q := `SELECT id, name FROM projects`
	rows, err := pdb.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []entity.Project
	for rows.Next() {
		var p entity.Project
		if err := rows.Scan(&p.Id, &p.Name); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return &projects, nil
}

func (pdb *ProjectDatabase) GetProjectById(ctx context.Context, id int) (*entity.Project, error) {
	q := `SELECT id, name FROM projects WHERE id = ?`
	row := pdb.db.QueryRowContext(ctx, q, id)
	var p entity.Project
	if err := row.Scan(&p.Id, &p.Name); err != nil {
		return nil, err
	}
	return &p, nil
}
