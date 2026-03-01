package commands

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v3"

	"example/gitlab-notifications/config"
	"example/gitlab-notifications/internal/usecase"
)

type ServerCommand struct {
	uc  *usecase.ServerUseCase
	cfg *config.Config
}

func NewServerManagerCommand(uc *usecase.ServerUseCase, cfg *config.Config) *ServerCommand {
	return &ServerCommand{uc: uc, cfg: cfg}
}

func (scmd *ServerCommand) GetServerCommands() []*cli.Command {
	return []*cli.Command{
		{
			Name:   "start",
			Usage:  "Start the web server",
			Action: scmd.startServer,
		}, {
			Name:   "stop",
			Usage:  "Stop the web server",
			Action: scmd.stopServer,
		},
	}
}

func (scmd ServerCommand) startServer(ctx context.Context, cmd *cli.Command) error {
	logrus.Info("Command start server")
	if err := scmd.uc.StartServer(context.Background()); err != nil {
		return fmt.Errorf("error starting server: %w", err)
	}
	fmt.Println("Server started successfully")
	return nil
}

func (scmd ServerCommand) stopServer(ctx context.Context, cmd *cli.Command) error {
	if err := scmd.uc.StopServer(context.Background()); err != nil {
		return fmt.Errorf("error stopping server: %w", err)
	}
	fmt.Println("Server stopped successfully")
	return nil
}
