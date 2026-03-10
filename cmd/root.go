package cmd

import (
	"github.com/spf13/cobra"
	"todo-cli/internal/service"
)

func NewRootCmd(svc *service.TodoService) *cobra.Command {
	root := &cobra.Command{
		Use:   "todo",
		Short: "A simple CLI todo manager",
	}

	root.AddCommand(NewAddCmd(svc))
	root.AddCommand(NewListCmd(svc))
	root.AddCommand(NewDoneCmd(svc))
	root.AddCommand(NewDeleteCmd(svc))
	root.AddCommand(NewSearchCmd(svc))

	return root
}
