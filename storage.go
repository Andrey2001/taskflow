package main

import "fmt"

type TaskStorage interface {
    Add(task Task) error
    GetAll() ([]Task, error)
    Delete(id int) error
    Update(task Task) error
}


type FakeStorage struct {
    addErr error
}

func (s *FakeStorage) Add(task Task) error {
    return s.addErr
}

func (s *FakeStorage) GetAll() ([]Task, error) {
    panic("unexpected call to GetAll")
}

func (s *FakeStorage) Delete(id int) error {
    panic("unexpected call to Delete")
}

func (s *FakeStorage) Update(task Task) error {
    panic("unexpected call to Update")
}

type JSONStorage struct {
    filename string
}

type MemoryStorage struct {
    tasks []Task
}


func (s *MemoryStorage) Add(task Task) error {
    s.tasks = append(s.tasks, task)
    return nil
}

func (s *MemoryStorage) GetAll() ([]Task, error) {
    return append([]Task(nil), s.tasks...), nil
}

func (s *MemoryStorage) Delete(id int) error {
    for i, task := range s.tasks {
        if task.ID == id {
            s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
            return nil
        }
    }
    return fmt.Errorf("task ID %d: %w", id, ErrTaskNotFound)
}

func (s *MemoryStorage) Update(task Task) error {
    for i, t := range s.tasks {
        if t.ID == task.ID {
            s.tasks[i] = task
            return nil
        }
    }
    return fmt.Errorf("task ID %d: %w", task.ID, ErrTaskNotFound)
}

func PrintAllTasks(storage TaskStorage) error {
    tasks, err := storage.GetAll()
    if err != nil {
        return err
    }
    PrintTasks(tasks)
    return nil
}
