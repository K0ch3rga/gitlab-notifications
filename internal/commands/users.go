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

type UserCommand struct {
	uc  *usecase.UserUseCase
	cfg *config.Config
}

func NewUserCommand(uc *usecase.UserUseCase, cfg *config.Config) *UserCommand {
	return &UserCommand{uc: uc, cfg: cfg}
}

func (ucmd *UserCommand) GetUserCommands() *cli.Command {
	return &cli.Command{
		Name:  "user",
		Usage: "handles users",
		Commands: []*cli.Command{
			{
				Name:    "add",
				Usage:   "adds new user",
				Aliases: []string{"a"},
				Action:  ucmd.createUser,
			}, {
				Name:    "list",
				Usage:   "Lists all users",
				Aliases: []string{"ls"},
				Action:  ucmd.listUsers,
			}, {
				Name:    "remove",
				Usage:   "removes registered user",
				Aliases: []string{"delete", "rm", "r"},
				Action:  ucmd.removeUser,
			},
		},
	}
}

func (c *UserCommand) createUser(ctx context.Context, cmd *cli.Command) error {
	desc := cmd.Args().Get(1)
	token, err := c.uc.GenerateNewUser(ctx, desc)
	if err != nil {
		return err
	}
	fmt.Println(token)
	return nil
}

func (c *UserCommand) removeUser(ctx context.Context, cmd *cli.Command) error {
	id := cmd.Args().Get(1)
	if id == "" {
		return errors.New("command needs user token")
	}
	c.uc.RemoveUser(ctx, id)
	return nil
}

func (c *UserCommand) listUsers(ctx context.Context, cmd *cli.Command) error {
	users, err := c.uc.GetUsers(ctx)
	if err != nil {
		return nil
	}
	if len(*users) == 0 {
		fmt.Println("No users")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 1, 1, 1, ' ', 0)
	fmt.Fprintln(w, "Token\tCreation date\tDescription")
	for _, u := range *users {
		fmt.Fprintln(w, fmt.Sprintf("%s\t%s\t%s", u.Token, u.CreationDate, u.Description))
	}
	w.Flush()
	return nil
}
