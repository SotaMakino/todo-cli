package main

import (
	"fmt"
	"os"
)

func addTodo(todos []Todo, title string) {
	todo := Todo{ID: nextID(todos), Title: title, Done: false}
	todos = append(todos, todo)
	if err := saveTodos(todos); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return
	}
	fmt.Printf("Added: #%d %s\n", todo.ID, todo.Title)
}

func listTodos(todos []Todo, showAll bool) {
	if len(todos) == 0 {
		fmt.Println("No todos yet!")
		return
	}
	for _, t := range todos {
		if !showAll && t.Done {
			continue
		}
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Printf("%s #%d %s\n", status, t.ID, t.Title)
	}
}

func doneTodo(todos []Todo, id int) {
	for i, t := range todos {
		if t.ID == id {
			todos[i].Done = true
			if err := saveTodos(todos); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				return
			}
			fmt.Printf("Done: #%d %s\n", id, t.Title)
			return
		}
	}
	fmt.Printf("Todo #%d not found\n", id)
}

func deleteTodo(todos []Todo, id int) {
	for i, t := range todos {
		if t.ID == id {
			if err := saveTodos(append(todos[:i], todos[i+1:]...)); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				return
			}
			fmt.Printf("Deleted: #%d %s\n", id, t.Title)
			return
		}
	}
	fmt.Printf("Todo #%d not found\n", id)
}