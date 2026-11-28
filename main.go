package main

import (
	"errors"
	"fmt"
	"os"
)

var ErrTaskNotFound = errors.New("task not found")
var ErrEmptyTitle = errors.New("title cannot be empty")
var ErrNoTaskName = errors.New("no task name")
var ErrNoTaskID = errors.New("no task ID")


func handleAdd(service *TaskService, args []string) error {
	if len(args) < 1 {
		return ErrNoTaskName
	}
	return service.CreateTask(args[0])
}

func handleList(service *TaskService) error {
    tasks, err := service.ListTasks()
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		fmt.Println("No tasks yet")
    	return nil
	}
	for i := range tasks {
		status := " "
		if tasks[i].Completed {
			status = "x"
		}
		fmt.Printf("\n[%s] %s\n   %s\n", status, tasks[i].Title, tasks[i].ID)
	}
	fmt.Printf("\nTotal tasks: %d\n", len(tasks))
	return nil
}

func handleComplete(service *TaskService, args []string) error {
    if len(args) < 1 {
		return ErrNoTaskID
	}
	return service.CompleteTask(TaskID(args[0]))
}

func handleDelete(service *TaskService, args []string) error {
    if len(args) < 1 {
		return ErrNoTaskID
	}
	return service.DeleteTask(TaskID(args[0]))
}
func handleRename(service *TaskService, args []string) error {
    if len(args) < 2 {
		return ErrNoTaskID
	}
	tasks, err := service.ListTasks()
	if err != nil {
		return  nil
	}
	task, err := FindTask(tasks, TaskID(args[0]))
	if err != nil {
		return nil
	}
	err = task.Rename(args[1])
	if err != nil {
		return  nil
	}
	return service.storage.Update(*task)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "No command provided")
		os.Exit(1)
	}
	storage := NewJSONStorage("tasks.json")
	service := NewTaskService(storage)
	command := os.Args[1]
	var err error
	switch command {
	case "add":
		err = handleAdd(service, os.Args[2:])
	case "list":
		err = handleList(service)
	case "complete":
		err = handleComplete(service, os.Args[2:])
	case "delete":
		err = handleDelete(service, os.Args[2:])
	case "rename":
		err = handleRename(service, os.Args[2:])
	default:
		err = errors.New("Unknown command")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
