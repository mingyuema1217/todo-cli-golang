package service

import (
	"testing"
	"todo-cli/internal/model"
)

// MockStore 是测试专用的假冰箱，数据存在内存里
type MockStore struct {
	data []model.Todo
}

func (m *MockStore) Load() ([]model.Todo, error) {
	return m.data, nil
}

func (m *MockStore) Save(todos []model.Todo) error {
	m.data = todos
	return nil
}

func TestAdd_Success(t *testing.T) {
	store := &MockStore{}
	svc := NewTodoService(store)

	todo, err := svc.Add("learn go")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if todo.ID != 1 {
		t.Errorf("expected ID=1, got %d", todo.ID)
	}
	if todo.Title != "learn go" {
		t.Errorf("expected title='learn go', got '%s'", todo.Title)
	}
	if todo.Done != false {
		t.Errorf("expected Done=false, got true")
	}
}

func TestAdd_EmptyTitle(t *testing.T) {
	store := &MockStore{}
	svc := NewTodoService(store)

	_, err := svc.Add("   ")

	if err == nil {
		t.Fatal("expected error for empty title, got nil")
	}
}

func TestDone_Success(t *testing.T) {
	// TODO(human): 实现这个测试
	// 1. 创建一个 MockStore，预置一条 ID=1 的未完成 Todo
	// 2. 创建 TodoService
	// 3. 调用 svc.Done(1)
	// 4. 验证没有返回 error
	// 5. 验证 store.data[0].Done == true
	store := &MockStore{
		data: []model.Todo{
			{ID: 1, Title: "learn go", Done: false},
		},
	}
	svc := NewTodoService(store)

	err := svc.Done(1)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if store.data[0].Done != true {
		t.Errorf("expected Done=true, got false")
	}
}

func TestDone_NotFound(t *testing.T) {
	store := &MockStore{}
	svc := NewTodoService(store)

	err := svc.Done(999)

	if err == nil {
		t.Fatal("expected error for non-existent ID, got nil")
	}
}

func TestDelete_Success(t *testing.T) {
	store := &MockStore{
		data: []model.Todo{
			{ID: 1, Title: "learn go"},
		},
	}
	svc := NewTodoService(store)

	err := svc.Delete(1)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(store.data) != 0 {
		t.Errorf("expected 0 todos after delete, got %d", len(store.data))
	}
}

func TestSearch_Match(t *testing.T) {
	store := &MockStore{
		data: []model.Todo{
			{ID: 1, Title: "learn go"},
			{ID: 2, Title: "build cli"},
		},
	}
	svc := NewTodoService(store)

	results, err := svc.Search("go")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
	if results[0].ID != 1 {
		t.Errorf("expected result ID=1, got %d", results[0].ID)
	}
}
