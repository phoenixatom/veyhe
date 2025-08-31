package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// TodoItem represents a single todo item
type TodoItem struct {
	ID          string     `json:"id"`
	Text        string     `json:"text"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// TodoService handles todo operations
type TodoService struct {
	todos    []TodoItem
	dataFile string
}

// NewTodoService creates a new todo service
func NewTodoService() *TodoService {
	service := &TodoService{
		todos:    []TodoItem{},
		dataFile: "todos.json",
	}
	service.loadTodos()
	return service
}

// loadTodos loads todos from JSON file
func (ts *TodoService) loadTodos() error {
	if _, err := os.Stat(ts.dataFile); os.IsNotExist(err) {
		return nil
	}

	data, err := os.ReadFile(ts.dataFile)
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	return json.Unmarshal(data, &ts.todos)
}

// saveTodos saves todos to JSON file
func (ts *TodoService) saveTodos() error {
	data, err := json.MarshalIndent(ts.todos, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(ts.dataFile, data, 0644)
}

// generateID generates a simple ID for todos
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// GetTodos returns all todos
func (ts *TodoService) GetTodos() []TodoItem {
	return ts.todos
}

// AddTodo adds a new todo item
func (ts *TodoService) AddTodo(text string) error {
	if text == "" {
		return fmt.Errorf("todo text cannot be empty")
	}

	todo := TodoItem{
		ID:        generateID(),
		Text:      text,
		Completed: false,
		CreatedAt: time.Now(),
	}

	ts.todos = append(ts.todos, todo)
	return ts.saveTodos()
}

// ToggleTodo toggles the completion status of a todo
func (ts *TodoService) ToggleTodo(id string) error {
	for i := range ts.todos {
		if ts.todos[i].ID == id {
			ts.todos[i].Completed = !ts.todos[i].Completed
			if ts.todos[i].Completed {
				now := time.Now()
				ts.todos[i].CompletedAt = &now
			} else {
				ts.todos[i].CompletedAt = nil
			}
			return ts.saveTodos()
		}
	}
	return fmt.Errorf("todo with id %s not found", id)
}

// DeleteTodo removes a todo item
func (ts *TodoService) DeleteTodo(id string) error {
	for i, todo := range ts.todos {
		if todo.ID == id {
			ts.todos = append(ts.todos[:i], ts.todos[i+1:]...)
			return ts.saveTodos()
		}
	}
	return fmt.Errorf("todo with id %s not found", id)
}

// ClearCompleted removes all completed todos
func (ts *TodoService) ClearCompleted() error {
	newTodos := make([]TodoItem, 0, len(ts.todos))
	for _, todo := range ts.todos {
		if !todo.Completed {
			newTodos = append(newTodos, todo)
		}
	}
	ts.todos = newTodos
	return ts.saveTodos()
}

// GetStats returns todo statistics
func (ts *TodoService) GetStats() map[string]int {
	total := len(ts.todos)
	completed := 0
	for _, todo := range ts.todos {
		if todo.Completed {
			completed++
		}
	}

	return map[string]int{
		"total":     total,
		"completed": completed,
		"pending":   total - completed,
	}
}
