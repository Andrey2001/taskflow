package main

import "fmt"

type Task struct {
    ID        int    `json:"id"`
    Title     string `json:"title"`
    Completed bool   `json:"completed"`
}

func (t *Task) Complete() {
    t.Completed = true
}

func (t *Task) Rename(title string) error {
    if title == "" {
        return fmt.Errorf("title cannot be empty")
    }

    t.Title = title
    return nil
}

func (t Task) IsCompleted() bool {
    return t.Completed
}

