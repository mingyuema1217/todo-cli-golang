package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"todo-cli/internal/service"
)

func NewDeleteCmd(svc *service.TodoService) *cobra.Command {
	return &cobra.Command{
		Use:   "delete [id]",
		Short: "Delete a todo by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid id: %s", args[0])
			}
			if err := svc.Delete(id); err != nil {
				return err
			}
			fmt.Printf("Deleted todo #%d\n", id)
			return nil
		},
	}
}
