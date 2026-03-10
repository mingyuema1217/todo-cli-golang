package cmd

import (
	"fmt"
	"strconv"

	"todo-cli/internal/service"

	"github.com/spf13/cobra"
)

func NewDoneCmd(svc *service.TodoService) *cobra.Command {
	return &cobra.Command{
		Use:   "done [id]",
		Short: "Mark a todo as done",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid id: %s", args[0])
			}
			if err := svc.Done(id); err != nil {
				return err
			}
			fmt.Printf("Marked todo #%d as done\n", id)
			return nil
		},
	}
}
