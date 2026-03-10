package service

import (
	"fmt"
	"log/slog"
	"strings"
	"time"
	"todo-cli/internal/model"
	"todo-cli/internal/store"
)

type TodoService struct {
	store store.Store
}

func NewTodoService(s store.Store) *TodoService {
	return &TodoService{store: s}
}

func (s *TodoService) Add(title string) (*model.Todo, error) {
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("title cannot be empty")
	}
	todos, err := s.store.Load()
	if err != nil {
		return nil, fmt.Errorf("load todos: %w", err)
	}
	maxID := 0
	for _, t := range todos {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	newID := maxID + 1

	newTodo := model.Todo{
		ID:        newID,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	todos = append(todos, newTodo)
	if err := s.store.Save(todos); err != nil {
		return nil, fmt.Errorf("save todos: %w", err)
	}
	slog.Info("todo added", "id", newTodo.ID, "title", newTodo.Title)
	return &newTodo, nil

}

func (s *TodoService) List() ([]model.Todo, error) {
	return s.store.Load()
}

func (s *TodoService) Done(id int) error {
	todos, err := s.store.Load()
	if err != nil {
		return fmt.Errorf("load todos: %w", err)
	}
	for i, t := range todos {
		if t.ID == id {
			if t.Done {
				return fmt.Errorf("todo %d is already done", id)
			}
			todos[i].Done = true
			todos[i].UpdatedAt = time.Now()
			slog.Info("todo marked done", "id", id)
			return s.store.Save(todos)
		}
	}
	return fmt.Errorf("todo %d not found", id)
}

func (s *TodoService) Delete(id int) error {
	todos, err := s.store.Load()
	if err != nil {
		return fmt.Errorf("load todos: %w", err)
	}
	for i, t := range todos {
		if t.ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			return s.store.Save(todos)
		}
	}
	return fmt.Errorf("todo %d not found", id)
}

func (s *TodoService) Search(keyword string) ([]model.Todo, error) {
	if strings.TrimSpace(keyword) == "" {
		return nil, fmt.Errorf("keyword cannot be empty")
	}
	todos, err := s.store.Load()
	if err != nil {
		return nil, fmt.Errorf("load todos: %w", err)
	}
	var result []model.Todo
	for _, t := range todos {
		if strings.Contains(t.Title, keyword) {
			result = append(result, t)
		}
	}
	return result, nil
}
