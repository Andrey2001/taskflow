package main

import (
	"strings"
)

type TaskService struct {
	storage TaskStorage
}

func (serv *TaskService) CreateTask(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrEmptyTitle
	}
	err := serv.storage.Add(Task{ID: NewTaskID(), Title: title})
	if err != nil {
		return err
	}

	return nil
}

func (serv *TaskService) CompleteTask(id TaskID) error {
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

func (serv *TaskService) DeleteTask(id TaskID) error {
	return serv.storage.Delete(id)
}

func (serv *TaskService) RenameTask(id TaskID, title string) error {
	return serv.storage.Update(Task{ID: id, Title: title})
}
