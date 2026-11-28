package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type JSONStorage struct {
	filename string
}

func NewJSONStorage(filename string) *JSONStorage {
	return &JSONStorage{
		filename: filename,
	}
}

func (s *JSONStorage) GetAll() ([]Task, error) {
	data, err := os.ReadFile(s.filename)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *JSONStorage) save(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filename, data, 0644)
}

func (s *JSONStorage) Add(task Task) error {
	tasks, err := s.GetAll()
	if err != nil {
		return err
	}
	tasks = append(tasks, task)
	return s.save(tasks)
}

func (s *JSONStorage) Delete(id TaskID) error {
	tasks, err := s.GetAll()
	if err != nil {
		return err
	}
	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return s.save(tasks)
		}
	}
	return fmt.Errorf("task ID %s: %w", id, ErrTaskNotFound)
}

func (s *JSONStorage) Update(task Task) error {
	tasks, err := s.GetAll()
	if err != nil {
		return err
	}
	for i, t := range tasks {
		if t.ID == task.ID {
			tasks[i] = task
			return s.save(tasks)
		}
	}
	return fmt.Errorf("task ID %s: %w", task.ID, ErrTaskNotFound)
}
