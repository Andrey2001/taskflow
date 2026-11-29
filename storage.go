package main

import (
	"fmt"
	"sync"
)

type TaskStorage interface {
	Add(task Task) error
	GetAll() ([]Task, error)
	Delete(id TaskID) error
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

func (s *FakeStorage) Delete(id TaskID) error {
	panic("unexpected call to Delete")
}

func (s *FakeStorage) Update(task Task) error {
	panic("unexpected call to Update")
}



type MemoryStorage struct {
	mu    sync.RWMutex
	tasks []Task
}

func (s *MemoryStorage) Add(task Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks = append(s.tasks, task)
	return nil
}

func (s *MemoryStorage) GetAll() ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Task(nil), s.tasks...), nil
}

func (s *MemoryStorage) Delete(id TaskID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, task := range s.tasks {
		if task.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task ID %s: %w", id, ErrTaskNotFound)
}

func (s *MemoryStorage) Update(task Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID == task.ID {
			s.tasks[i] = task
			return nil
		}
	}
	return fmt.Errorf("task ID %s: %w", task.ID, ErrTaskNotFound)
}

func PrintAllTasks(storage TaskStorage) error {
	tasks, err := storage.GetAll()
	if err != nil {
		return err
	}
	PrintTasks(tasks)
	return nil
}
