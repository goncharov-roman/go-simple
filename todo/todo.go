package main

import (
	"encoding/json"
	"os"
	"time"
)

// Todo represents a single task.
// In Java terms: a POJO / record with four fields.
type Todo struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// storageFile is where tasks are saved on disk.
// It's a var (not const) so tests can override it with a temp file.
var storageFile = "todos.json"

// loadTodos reads all tasks from the JSON file.
// It returns an empty slice (not an error) when the file doesn't exist yet —
// that's the first-run case, so we treat missing file as "no tasks yet".
//
// The function signature "([]Todo, error)" is idiomatic Go:
// always return a value AND an error, caller decides what to do with the error.
func loadTodos() ([]Todo, error) {
	data, err := os.ReadFile(storageFile)
	if os.IsNotExist(err) {
		// File doesn't exist yet — that's fine, return empty list
		return []Todo{}, nil
	}
	if err != nil {
		return nil, err
	}

	// json.Unmarshal is like Jackson's ObjectMapper.readValue()
	var todos []Todo
	err = json.Unmarshal(data, &todos)
	return todos, err
}

// saveTodos writes all tasks back to the JSON file.
// json.MarshalIndent produces human-readable JSON (like Jackson's writerWithDefaultPrettyPrinter).
func saveTodos(todos []Todo) error {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}
	// 0644 = file permissions: owner can read+write, others can read
	return os.WriteFile(storageFile, data, 0644)
}

// nextID returns the next available integer ID.
// Simple strategy: find the highest existing ID and add 1.
func nextID(todos []Todo) int {
	max := 0
	for _, t := range todos {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}
