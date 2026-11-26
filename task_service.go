package main

import "strings"

type TaskService struct {
	storage TaskStorage 
}

func (serv *TaskService) CreateTask(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrEmptyTitle
	}
	err := serv.storage.Add(Task{ID: idCounter, Title: title})
	if err != nil {
		return err
	}

	idCounter++
	return nil
}

func (serv *TaskService) CompleteTask(id int) error {
	tasks, err := serv.storage.GetAll()
	if err != nil {
		return err
	}
	task, err2 := FindTask(tasks, id)
	if err2 != nil {
		return err2
	}
	(*task).Complete()
	return serv.storage.Update(*task)
}

func (serv *TaskService) ListTasks() ([]Task, error) {
	return serv.storage.GetAll()
}

func NewTaskService(storage TaskStorage) *TaskService {
    return &TaskService{
        storage: storage,
    }
}
