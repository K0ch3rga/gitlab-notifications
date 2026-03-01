package usecase

import (
	"context"
	"errors"
	"example/gitlab-notifications/internal/entity"
)

type ProjectUseCase struct {
	repo ProjectRepo
	cfg  Config
}

type ProjectRepo interface {
	CreateProject(context.Context, string) error
	GetAllProjects(context.Context) (*[]entity.Project, error)
	GetProjectById(context.Context, int) (*entity.Project, error)
	FindProjectByName(context.Context, string) (*entity.Project, error)
	DeleteProject(context.Context, int) error
}

func NewProject(c Config, r ProjectRepo) *ProjectUseCase {
	return &ProjectUseCase{
		repo: r,
		cfg:  c,
	}
}

func (u *ProjectUseCase) AddProject(ctx context.Context, name string) error {
	projects, err := u.repo.GetAllProjects(ctx)
	if err != nil {
		return err
	}
	for _, p := range *projects {
		if p.Name == name {
			return errors.New("found project with same nane")
		}
	}

	err = u.repo.CreateProject(ctx, name)
	return err
}

func (u *ProjectUseCase) GetAllProjects(ctx context.Context) (*[]entity.Project, error) {
	projects, err := u.repo.GetAllProjects(ctx)
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func (u *ProjectUseCase) RemoveProject(ctx context.Context, name string) (*entity.Project, error) {
	prj, err := u.repo.FindProjectByName(ctx, name)
	if err != nil {
		return nil, err
	}
	err = u.repo.DeleteProject(ctx, prj.Id)
	if err != nil {
		return nil, err
	}
	return prj, nil
}
