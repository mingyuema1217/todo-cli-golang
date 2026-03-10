package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"todo-cli/internal/service"
)

func NewListCmd(svc *service.TodoService) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all todos",
		RunE: func(cmd *cobra.Command, args []string) error {
			todos, err := svc.List()
			if err != nil {
				return err
			}
			if len(todos) == 0 {
				fmt.Println("No todos yet.")
				return nil
			}
			for _, t := range todos {
				status := "[ ]"
				if t.Done {
					status = "[x]"
				}
				fmt.Printf("%s #%d: %s\n", status, t.ID, t.Title)
			}
			return nil
		},
	}
}
