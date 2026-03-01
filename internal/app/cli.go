package app

import (
	"context"
	"example/gitlab-notifications/config"
	"example/gitlab-notifications/internal/commands"
	"example/gitlab-notifications/internal/repo/sqlite3"
	"example/gitlab-notifications/internal/usecase"
	"os"

	"github.com/urfave/cli/v3"
)

func CreateCli(cfg *config.Config) error {

	userDB, err := sqlite3.CreateUserDatabase()
	if err != nil {
		return err
	}
	projectDB, err := sqlite3.CreateProjectDatabase()
	if err != nil {
		return err
	}
	subscribtionDB, err := sqlite3.CreateSubscribtionDatabase()
	if err != nil {
		return err
	}

	userUC := usecase.NewUser(*cfg, userDB)
	projectUC := usecase.NewProject(*cfg, projectDB)
	subscribtionUC := usecase.NewSubscribtion(*cfg, subscribtionDB, userDB)
	serverManager := usecase.NewServer(NewServerManager(cfg))

	cmd := &cli.Command{
		Commands: append([]*cli.Command{
			commands.NewUserCommand(userUC, cfg).GetUserCommands(),
			commands.NewProjectCommand(projectUC, cfg).GetProjectCommands(),
			commands.NewSubscribeCommand(subscribtionUC, cfg).GetSubscribtionCommands(),
		}, commands.NewServerManagerCommand(serverManager, cfg).GetServerCommands()...),
	}

	cmd.Run(context.Background(), os.Args)
	return nil
}
