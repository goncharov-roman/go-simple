package main

import (
	"fmt"
	"os"
	"time"
)

// timeNow is a thin wrapper around time.Now().
// Keeping it as a variable (not a direct call) makes it easy to replace
// in tests later — same idea as injecting a Clock in Java tests.
var timeNow = func() time.Time { return time.Now() }

func main() {
	// os.Args is a slice of strings: [program, command, arg1, arg2, ...]
	// os.Args[0] is the program name itself (like argv[0] in C).
	// We need at least os.Args[1] (the command), so length must be >= 2.
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1] // e.g. "add", "list", "done", "delete"

	// A switch on a string — same as Java switch, but no "break" needed.
	// Go switch cases don't fall through by default.
	var err error
	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo add \"task title\"")
			os.Exit(1)
		}
		err = cmdAdd(os.Args[2])

	case "list":
		err = cmdList()

	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo done <id>")
			os.Exit(1)
		}
		err = cmdDone(os.Args[2])

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo delete <id>")
			os.Exit(1)
		}
		err = cmdDelete(os.Args[2])

	default:
		fmt.Printf("Unknown command: %q\n\n", command)
		printUsage()
		os.Exit(1)
	}

	// Central error handling: every command returns an error (or nil).
	// This is the Go convention — check error, print it, exit with non-zero code.
	// Equivalent to catching a top-level exception in a Java main() method.
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("todo — a simple CLI task manager")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  todo add \"task title\"   Add a new task")
	fmt.Println("  todo list               List all tasks")
	fmt.Println("  todo done <id>          Mark a task as done")
	fmt.Println("  todo delete <id>        Delete a task")
}
