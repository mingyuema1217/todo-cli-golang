package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"todo-cli/internal/service"
)

func NewSearchCmd(svc *service.TodoService) *cobra.Command {
	return &cobra.Command{
		Use:   "search [keyword]",
		Short: "Search todos by keyword",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			todos, err := svc.Search(args[0])
			if err != nil {
				return err
			}
			if len(todos) == 0 {
				fmt.Printf("No todos matching \"%s\"\n", args[0])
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
