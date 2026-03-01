package commands

import (
	"context"
	"errors"
	"example/gitlab-notifications/config"
	"example/gitlab-notifications/internal/usecase"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/urfave/cli/v3"
)

type SubscribeCommand struct {
	uc  *usecase.SuscribtionUseCase
	cfg *config.Config
}

func NewSubscribeCommand(uc *usecase.SuscribtionUseCase, cfg *config.Config) *SubscribeCommand {
	return &SubscribeCommand{uc: uc, cfg: cfg}
}

func (scmd SubscribeCommand) GetSubscribtionCommands() *cli.Command {
	return &cli.Command{
		Name:    "subscribtion",
		Usage:   "handles subscribtions",
		Aliases: []string{"sub"},
		Commands: []*cli.Command{
			{
				Name:    "add",
				Usage:   "adds new project",
				Aliases: []string{"a"},
				Action:  scmd.addSubcribtion,
			}, {
				Name:    "list",
				Usage:   "Lists all subscribtions for user",
				Aliases: []string{"ls"},
				Action:  scmd.listUserSubscribtions,
			}, {
				Name:    "remove",
				Usage:   "removes registered user",
				Aliases: []string{"delete", "rm", "r"},
				Action:  scmd.removeSubscribtion,
			},
		},
	}
}

func (scmd SubscribeCommand) addSubcribtion(ctx context.Context, cmd *cli.Command) error {
	user := cmd.Args().Get(1)
	if user == "" {
		return errors.New("user token is not provided")
	}
	project := cmd.Args().Get(2)
	if project == "" {
		return errors.New("project token in not provided")
	}
	subType := cmd.Args().Get(3)
	if subType == "" {
		return errors.New("subscribtion type is not provided")
	}
	err := scmd.uc.Subscribe(ctx, user, project, subType)
	return err
}

func (scmd SubscribeCommand) listUserSubscribtions(ctx context.Context, cmd *cli.Command) error {
	user := cmd.Args().Get(1)
	if user == "" {
		return errors.New("user token is not provided")
	}
	subs, err := scmd.uc.GetUserSubscribtions(ctx, user)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 1, 1, 1, ' ', 0)
	fmt.Fprintln(w, "Token\tCreation date\tDescription")
	for _, s := range *subs {
		fmt.Fprintln(w, fmt.Sprintf("%s\t%s\t%s", s.UserId, s.ProjectId))
	}
	return nil
}

func (scmd SubscribeCommand) removeSubscribtion(ctx context.Context, cmd *cli.Command) error {
	subId := cmd.Args().Get(1)
	if subId == "" {
		return errors.New("subscribtion id is not provided")
	}
	scmd.uc.Unsubscribe(ctx, subId)

	return nil
}
