package main

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aquasecurity/table"
)

type Todo struct {
	Title       string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}

type Todos []Todo

func (todos *Todos) add(title string) error {
	title = strings.TrimSpace(title)

	if title == "" {
		return errors.New("title cannot be empty")
	}

	todo := Todo{
		Title:       title,
		Completed:   false,
		CompletedAt: nil,
		CreatedAt:   time.Now(),
	}

	*todos = append(*todos, todo)

	return nil
}

func (todos *Todos) validateIndex(idx int) error {
	if len(*todos) == 0 {
		return errors.New("no todos here currently")
	}

	if idx < 0 || idx >= len(*todos) {
		return errors.New("invalid id")
	}

	return nil
}

func (todos *Todos) delete(idx int) error {
	t := *todos

	if err := t.validateIndex(idx); err != nil {
		return err
	}

	*todos = append(t[:idx], t[idx+1:]...)

	return nil
}

func (todos *Todos) toggle(idx int) error {
	t := *todos

	if err := t.validateIndex(idx); err != nil {
		return err
	}

	isCompleted := t[idx].Completed

	if !isCompleted {
		completionTime := time.Now()
		t[idx].CompletedAt = &completionTime
	} else {
		t[idx].CompletedAt = nil
	}

	t[idx].Completed = !isCompleted

	return nil
}

func (todos *Todos) edit(idx int, title string) error {
	t := *todos

	if err := t.validateIndex(idx); err != nil {
		return err
	}

	t[idx].Title = strings.TrimSpace(title)

	return nil
}

func (todos *Todos) print() {
	table := table.New(os.Stdout)

	table.SetRowLines(false)
	table.SetHeaders("#", "Title", "Completed", "Created At", "Completed At")

	if len(*todos) == 0 {
		table.AddRow("", "No todos found", "", "", "")
	} else {
		for index, t := range *todos {
			completed := "❌"
			completedAt := ""

			if t.Completed {
				completed = "✅"
				if t.CompletedAt != nil {
					completedAt = t.CompletedAt.Format(time.RFC1123)
				}
			}

			table.AddRow(strconv.Itoa(index+1), t.Title, completed, t.CreatedAt.Format(time.RFC1123), completedAt)
		}
	}

	table.Render()
}
