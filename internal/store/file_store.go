package store

import (
	"encoding/json"
	"os"
	"todo-cli/internal/model"
)

type Store interface {
	Load() ([]model.Todo, error)
	Save(todos []model.Todo) error
}

type FileStore struct {
	filePath string
}

func NewFileStore(path string) *FileStore {
	return &FileStore{filePath: path}
}

func (f *FileStore) Load() ([]model.Todo, error) {
	jsonData, err := os.ReadFile(f.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Todo{}, nil
		}
		return nil, err
	}
	var todos []model.Todo
	err = json.Unmarshal(jsonData, &todos)
	return todos, err
}

func (f *FileStore) Save(todos []model.Todo) error {
	jsonData, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f.filePath, jsonData, 0644)
}
