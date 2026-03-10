package main

import (
	"fmt"
	"log/slog"
	"os"

	"todo-cli/cmd"
	"todo-cli/internal/config"
	"todo-cli/internal/service"
	"todo-cli/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load config:", err)
		os.Exit(1)
	}
	slog.Info("starting todo-cli", "data_path", cfg.DataPath)
	s := store.NewFileStore(cfg.DataPath)
	svc := service.NewTodoService(s)
	root := cmd.NewRootCmd(svc)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
