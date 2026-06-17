package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
)

type CmdFlags struct {
	Add    string
	Del    int
	Edit   string
	Toggle int
	List   bool
}

func newCmdFlags() *CmdFlags {
	cf := CmdFlags{}

	flag.StringVar(&cf.Add, "add", "", "Add a todo task")
	flag.StringVar(&cf.Edit, "edit", "", "Edit a todo by id and new title (id:new_title)")
	flag.IntVar(&cf.Del, "del", -1, "Delete a todo by id")
	flag.IntVar(&cf.Toggle, "toggle", -1, "Toggle a todo by id")
	flag.BoolVar(&cf.List, "list", false, "List all todos")

	flag.Parse()

	return &cf
}

func (cf *CmdFlags) Execute(todos *Todos) {
	switch {
	case cf.List:
		todos.print()

	case cf.Add != "":
		trimmed := strings.TrimSpace(cf.Add)
		if err := todos.add(trimmed); err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("✓ Todo added: #%d %s\n", len(*todos), trimmed)

	case cf.Edit != "":
		parts := strings.SplitN(cf.Edit, ":", 2)
		if len(parts) != 2 {
			fmt.Println("Error: invalid edit format. Please use id:new_title")
			return
		}

		newTitle := strings.TrimSpace(parts[1])
		if newTitle == "" {
			fmt.Println("Error: title cannot be empty")
			return
		}

		index, err := strconv.Atoi(parts[0])
		if err != nil {
			fmt.Println("Error: invalid id")
			return
		}
		if err := todos.validateIndex(index - 1); err != nil {
			fmt.Println("Error:", err)
			return
		}

		oldTitle := (*todos)[index-1].Title
		todos.edit(index-1, newTitle)
		fmt.Printf("✓ Todo #%d updated: %s → %s\n", index, oldTitle, newTitle)

	case cf.Toggle != -1:
		if err := todos.validateIndex(cf.Toggle - 1); err != nil {
			fmt.Println("Error:", err)
			return
		}

		wasCompleted := (*todos)[cf.Toggle-1].Completed
		todos.toggle(cf.Toggle - 1)
		if wasCompleted {
			fmt.Printf("✓ Todo #%d marked unchecked\n", cf.Toggle)
		} else {
			fmt.Printf("✓ Todo #%d marked checked\n", cf.Toggle)
		}

	case cf.Del != -1:
		if err := todos.validateIndex(cf.Del - 1); err != nil {
			fmt.Println("Error:", err)
			return
		}
		title := (*todos)[cf.Del-1].Title
		todos.delete(cf.Del - 1)
		fmt.Printf("✓ Todo deleted: #%d %s\n", cf.Del, title)

	default:
		fmt.Println("Invalid Command. Please provide a valid command:")
		flag.Usage()
	}
}
