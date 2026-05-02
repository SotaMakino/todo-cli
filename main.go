package main

import (
	"fmt"
	"os"
	"strconv"
)

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  todo <title>      Add a todo")
	fmt.Println("  todo              List pending todos")
	fmt.Println("  todo -a           List all todos")
	fmt.Println("  todo done <id>    Mark todo as done")
	fmt.Println("  todo del <id>     Delete a todo")
}

func main() {
	todos := loadTodos()

	if len(os.Args) < 2 {
		listTodos(todos, false)
		return
	}

	arg := os.Args[1]

	switch arg {
	case "-a", "--all":
		listTodos(todos, true)
	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo done <id>")
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("ID must be a number")
			os.Exit(1)
		}
		doneTodo(todos, id)
	case "del", "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo del <id>")
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("ID must be a number")
			os.Exit(1)
		}
		deleteTodo(todos, id)
	case "-h", "--help", "help":
		printUsage()
	default:
		addTodo(todos, arg)
	}
}