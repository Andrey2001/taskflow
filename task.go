package main

import "strings"

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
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
