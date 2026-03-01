package commands

import (
	"context"
	"errors"
	"example/gitlab-notifications/config"
	"example/gitlab-notifications/internal/usecase"
	"fmt"

	"github.com/urfave/cli/v3"
)

type ProjectCommand struct {
	uc  *usecase.ProjectUseCase
	cfg *config.Config
}

func NewProjectCommand(uc *usecase.ProjectUseCase, cfg *config.Config) *ProjectCommand {
	return &ProjectCommand{uc: uc, cfg: cfg}
}

func (pcmd *ProjectCommand) GetProjectCommands() *cli.Command {
	return &cli.Command{
		Name:  "project",
		Usage: "handles projects",
		Commands: []*cli.Command{
			{
				Name:    "add",
				Usage:   "adds new project",
				Aliases: []string{"a"},
				Action:  pcmd.addProject,
			}, {
				Name:    "list",
				Usage:   "Lists all users",
				Aliases: []string{"ls"},
				Action:  pcmd.listProjects,
			}, {
				Name:    "remove",
				Usage:   "removes registered user",
				Aliases: []string{"delete", "rm", "r"},
				Action:  pcmd.removeProject,
			},
		},
	}
}

func (pcmd *ProjectCommand) addProject(ctx context.Context, cmd *cli.Command) error {
	projectName := cmd.Args().Get(1)
	if projectName == "" {
		return errors.New("command needs project name")
	}
	return pcmd.uc.AddProject(ctx, projectName)
}

func (pcmd *ProjectCommand) listProjects(ctx context.Context, cmd *cli.Command) error {
	_, err := pcmd.uc.GetAllProjects(ctx)
	if err != nil {
		return err
	}
	fmt.Println("TODO add projects list as table") // TODO
	return nil
}

func (pcmd *ProjectCommand) removeProject(ctx context.Context, cmd *cli.Command) error {
	name := cmd.Args().Get(1) // TODO change name to id
	prj, err := pcmd.uc.RemoveProject(ctx, name)
	if err != nil {
		return nil
	}
	fmt.Println(fmt.Sprintf("TODO return project %s", prj.Name))
	return nil
}
