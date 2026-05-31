package main

import (
	"os"
	"testing"
	"time"
)

// setupTest creates a temp file for storage and pins time.Now() to a fixed instant.
// Returns a cleanup function that restores both the original values.
// This is the "setup/teardown" pattern in Go — call defer on the returned func.
//
// Why a helper instead of repeating code in every test?
// Same reason you'd extract @BeforeEach logic in JUnit.
func setupTest(t *testing.T) func() {
	t.Helper() // marks this as a helper — errors show caller's line number, not this one

	// Save originals
	origFile := storageFile
	origTime := timeNow

	// Override
	storageFile = t.TempDir() + "/todos.json"

	fixedTime := time.Date(2026, 5, 31, 10, 0, 0, 0, time.UTC)
	timeNow = func() time.Time { return fixedTime }

	// Return cleanup
	return func() {
		storageFile = origFile
		timeNow = origTime
	}
}

// --- nextID tests ---

func TestNextID_Empty(t *testing.T) {
	got := nextID([]Todo{})
	if got != 1 {
		t.Errorf("nextID([]) = %d, want 1", got)
	}
}

func TestNextID_WithExisting(t *testing.T) {
	todos := []Todo{{ID: 1}, {ID: 5}, {ID: 3}}
	got := nextID(todos)
	if got != 6 {
		t.Errorf("nextID(...) = %d, want 6", got)
	}
}

// --- save+load round-trip ---

func TestSaveAndLoad_RoundTrip(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	want := []Todo{
		{ID: 1, Title: "test", Done: false, CreatedAt: timeNow(), UpdatedAt: timeNow()},
	}

	err := saveTodos(want)
	if err != nil {
		t.Fatalf("saveTodos() = %v", err)
	}

	got, err := loadTodos()
	if err != nil {
		t.Fatalf("loadTodos() = %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("got %d todos, want 1", len(got))
	}
	if got[0].ID != 1 || got[0].Title != "test" || got[0].Done {
		t.Errorf("got %+v, want ID=1 Title=test Done=false", got[0])
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	// Don't create the file — load should return empty list, not an error
	todos, err := loadTodos()
	if err != nil {
		t.Fatalf("loadTodos() on missing file = %v, want nil", err)
	}
	if len(todos) != 0 {
		t.Errorf("got %d todos, want 0", len(todos))
	}
}

// --- cmdAdd ---

func TestCmdAdd_CreatesTask(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	err := cmdAdd("Buy groceries")
	if err != nil {
		t.Fatalf("cmdAdd() = %v", err)
	}

	todos, _ := loadTodos()
	if len(todos) != 1 {
		t.Fatalf("got %d tasks, want 1", len(todos))
	}
	if todos[0].Title != "Buy groceries" || todos[0].Done {
		t.Errorf("task = %+v, want Title=Buy groceries Done=false", todos[0])
	}
}

func TestCmdAdd_AssignsIncrementingIDs(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	cmdAdd("first")
	cmdAdd("second")

	todos, _ := loadTodos()
	if len(todos) != 2 {
		t.Fatalf("got %d tasks, want 2", len(todos))
	}
	if todos[0].ID != 1 || todos[1].ID != 2 {
		t.Errorf("IDs = %d and %d, want 1 and 2", todos[0].ID, todos[1].ID)
	}
}

// --- cmdDone ---

func TestCmdDone_MarksTaskDone(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	cmdAdd("Task to complete")

	fixedUpdate := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	// We need to move time forward so UpdatedAt differs from CreatedAt
	timeNow = func() time.Time { return fixedUpdate }

	err := cmdDone("1")
	if err != nil {
		t.Fatalf("cmdDone() = %v", err)
	}

	todos, _ := loadTodos()
	if !todos[0].Done {
		t.Errorf("task should be done")
	}
	if !todos[0].UpdatedAt.Equal(fixedUpdate) {
		t.Errorf("UpdatedAt = %v, want %v", todos[0].UpdatedAt, fixedUpdate)
	}
}

func TestCmdDone_NotFound(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	err := cmdDone("999")
	if err == nil {
		t.Fatal("expected error for non-existent task, got nil")
	}
}

func TestCmdDone_InvalidID(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	err := cmdDone("abc")
	if err == nil {
		t.Fatal("expected error for invalid id, got nil")
	}
}

// --- cmdDelete ---

func TestCmdDelete_RemovesTask(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	cmdAdd("first")
	cmdAdd("second")
	cmdAdd("third")

	err := cmdDelete("2")
	if err != nil {
		t.Fatalf("cmdDelete() = %v", err)
	}

	todos, _ := loadTodos()
	if len(todos) != 2 {
		t.Fatalf("got %d tasks, want 2", len(todos))
	}
	// Verify remaining IDs
	if todos[0].ID != 1 || todos[1].ID != 3 {
		t.Errorf("remaining IDs = %d and %d, want 1 and 3", todos[0].ID, todos[1].ID)
	}
}

func TestCmdDelete_NotFound(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	err := cmdDelete("999")
	if err == nil {
		t.Fatal("expected error for non-existent task, got nil")
	}
}

// --- cmdList (basic smoke test) ---

func TestCmdList_Empty(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	err := cmdList()
	if err != nil {
		t.Errorf("cmdList() on empty = %v, want nil", err)
	}
}

func TestCmdList_WithTasks(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	cmdAdd("one")
	cmdAdd("two")

	err := cmdList()
	if err != nil {
		t.Errorf("cmdList() = %v, want nil", err)
	}
}

// --- error cases with corrupted / unwritable storage ---

func TestLoadTodos_CorruptedFile(t *testing.T) {
	cleanup := setupTest(t)
	defer cleanup()

	// Write garbage into the storage file
	os.WriteFile(storageFile, []byte("{bad json}"), 0644)

	_, err := loadTodos()
	if err == nil {
		t.Fatal("expected error for corrupted JSON, got nil")
	}
}
