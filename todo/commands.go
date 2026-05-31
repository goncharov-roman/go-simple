package main

import (
	"fmt"
	"strconv"
)

// cmdAdd creates a new task and saves it.
// "title" comes straight from the CLI argument.
func cmdAdd(title string) error {
	todos, err := loadTodos()
	if err != nil {
		return err
	}

	now := timeNow()
	todo := Todo{
		ID:        nextID(todos),
		Title:     title,
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	todos = append(todos, todo) // append is like ArrayList.add()

	if err := saveTodos(todos); err != nil {
		return err
	}

	fmt.Printf("Added task #%d: %s\n", todo.ID, todo.Title)
	return nil
}

// cmdList prints all tasks to the terminal.
// [ ] = not done, [x] = done — simple visual indicator.
func cmdList() error {
	todos, err := loadTodos()
	if err != nil {
		return err
	}

	if len(todos) == 0 {
		fmt.Println("No tasks yet. Add one with: todo add \"task title\"")
		return nil
	}

	fmt.Println("ID  Status  Title")
	fmt.Println("--  ------  -----")
	for _, t := range todos { // range is like Java's enhanced for-each
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Printf("%-3d %s     %s\n", t.ID, status, t.Title)
	}
	return nil
}

// cmdDone marks a task as completed by its ID.
// strconv.Atoi converts a string to int — like Integer.parseInt() in Java.
func cmdDone(idStr string) error {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("invalid id %q: must be a number", idStr)
	}

	todos, err := loadTodos()
	if err != nil {
		return err
	}

	// Find the task by ID and mark it done.
	// We use a pointer (&todos[i]) so the change affects the actual slice element,
	// not a copy — similar to modifying an object in a Java list by index.
	found := false
	for i := range todos {
		if todos[i].ID == id {
			todos[i].Done = true
			todos[i].UpdatedAt = timeNow()
			found = true
			fmt.Printf("Marked task #%d as done: %s\n", id, todos[i].Title)
			break
		}
	}

	if !found {
		return fmt.Errorf("task #%d not found", id)
	}

	return saveTodos(todos)
}

// cmdDelete removes a task permanently by its ID.
// We rebuild the slice excluding the matching ID —
// Go slices have no built-in "remove by index" method, so this is the standard pattern.
func cmdDelete(idStr string) error {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("invalid id %q: must be a number", idStr)
	}

	todos, err := loadTodos()
	if err != nil {
		return err
	}

	// Build a new slice with every task except the one we want to delete.
	// This is the idiomatic Go "filter" pattern — no streams, just a loop.
	updated := []Todo{}
	found := false
	for _, t := range todos {
		if t.ID == id {
			found = true
			fmt.Printf("Deleted task #%d: %s\n", id, t.Title)
		} else {
			updated = append(updated, t)
		}
	}

	if !found {
		return fmt.Errorf("task #%d not found", id)
	}

	return saveTodos(updated)
}
