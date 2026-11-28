package main

import (
	"strings"
	"github.com/google/uuid"
	"fmt"
)

type TaskID string

type Task struct {
	ID        TaskID `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func NewTaskID() TaskID {
	return TaskID(uuid.NewString())
}

func AddTask(tasks []Task, title string) []Task {
	tasks = append(tasks, Task{
		ID:        NewTaskID(),
		Title:     title,
		Completed: false,
	})
	return tasks
}

func PrintTasks(tasks []Task) {
	for _, task := range tasks {
		fmt.Println(task.ID, task.Title, task.Completed)
	}
	fmt.Println()
}

func CompleteTask(tasks []Task, id TaskID) error {
	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Completed = true
			return nil
		}
	}
	return fmt.Errorf("task ID %s: %w", id, ErrTaskNotFound)
}

func DeleteTask(tasks []Task, id TaskID) []Task {
	for i, task := range tasks {
		if task.ID == id {
			return append(tasks[:i], tasks[i+1:]...)
		}
	}
	return tasks
}

func FindTask(tasks []Task, id TaskID) (*Task, error) {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i], nil
		}
	}
	return nil, fmt.Errorf("task ID %s: %w", id, ErrTaskNotFound)
}

func CountCompleted(tasks []Task) int {
	cntr := 0
	for _, task := range tasks {
		if task.Completed {
			cntr++
		}
	}
	return cntr
}

func GetPendingTasks(tasks []Task) []Task {
	var pendTask []Task
	for _, task := range tasks {
		if !task.Completed {
			pendTask = append(pendTask, task)
		}
	}
	return pendTask
}

func (t *Task) Complete() {
	t.Completed = true
}

func (t *Task) Rename(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrEmptyTitle
	}

	t.Title = title
	return nil
}

func (t Task) IsCompleted() bool {
	return t.Completed
}
