package main

import "fmt"

type TaskStorage interface {
    Add(task Task) error
    GetAll() ([]Task, error)
    Delete(id int) error
    Update(task Task) error
}

type MemoryStorage struct {
    tasks []Task
}

func (s *MemoryStorage) Add(task Task) error {
    s.tasks = append(s.tasks, task)
    return nil
}

func (s *MemoryStorage) GetAll() ([]Task, error) {
    if len(s.tasks) == 0 {
        return nil, fmt.Errorf("no tasks")
    }
    return append([]Task(nil), s.tasks...), nil
}

func (s *MemoryStorage) Delete(id int) error {
    for i, task := range s.tasks {
        if task.ID == id {
            s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
            return nil
        }
    }
    return fmt.Errorf("task %d not found", id)
}

func (s *MemoryStorage) Update(task Task) error {
    for i, t := range s.tasks {
        if t.ID == task.ID {
            s.tasks[i] = task
            return nil
        }
    }
    return fmt.Errorf("task %d not found", task.ID)
}

func PrintAllTasks(storage TaskStorage) error {
    tasks, err := storage.GetAll()
    if err != nil {
        return err
    }
    PrintTasks(tasks)
    return nil
}
