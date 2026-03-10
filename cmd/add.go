package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"todo-cli/internal/service"
)

func NewAddCmd(svc *service.TodoService) *cobra.Command {
	return &cobra.Command{
		Use:   "add [title]",
		Short: "Add a new todo",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			todo, err := svc.Add(args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Created todo #%d: %s\n", todo.ID, todo.Title)
			return nil
		},
	}
}
