package main

import (
	"errors"
	"testing"
)

func newTestService() *TaskService {
	storage := &MemoryStorage{}
	return NewTaskService(storage)
}

func createTestTask(t *testing.T, service *TaskService, title string) {
	t.Helper()

	err := service.CreateTask(title)
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
}

func getSingleTask(t *testing.T, service *TaskService) Task {
	t.Helper()

	tasks, err := service.ListTasks()
	if err != nil {
		t.Fatalf("ListTasks failed: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}

	return tasks[0]
}

func TestCreateTask(t *testing.T) {
	service := newTestService()

	createTestTask(t, service, "Learn Go")
	task := getSingleTask(t, service)
	if task.ID != 0 {
		t.Errorf("Wrong ID %d", task.ID)
	}
	if task.Title != "Learn Go" {
		t.Errorf("Title = %q, want %q", task.Title, "Learn Go")
	}
	if task.Completed {
		t.Errorf("Task marked as completed, but it not")
	}
}

func TestCompleteTask(t *testing.T) {
	service := newTestService()

	createTestTask(t, service, "Learn Go")
	task := getSingleTask(t, service)
	err := service.CompleteTask(task.ID)
	if err != nil {
		t.Fatalf("CompleteTask failed: %v", err)
	}

	tasks, err := service.ListTasks() // берём ещё раз на случай, если берём копию
	if err != nil {
		t.Fatalf("ListTasks failed: %v", err)
	}

	if !tasks[0].Completed {
		t.Errorf("Task is uncompleted")
	}
}

func TestCompleteTaskWrongID(t *testing.T) {
	service := newTestService()

	err := service.CompleteTask(256)
	if err == nil {
		t.Errorf("expected error for nonexistent task ID, got nil")
	}
}

func TestCreateTaskStorageError(t *testing.T) {
	expectedErr := errors.New("storage unavailable")
	storage := &FakeStorage{
		addErr: expectedErr,
	}

	service := NewTaskService(storage)

	err := service.CreateTask("Learn Go")
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}
}

func TestCreateTaskEmptyTitle (t *testing.T) {
	service := newTestService()

	err := service.CreateTask("")
	if !errors.Is(err, ErrEmptyTitle) {
		t.Errorf("expected error %v, got %v", ErrEmptyTitle, err)
	}
}

func TestCreateTaskDiffTitle (t *testing.T) {
	tests := []struct {
		name      string
		title     string
		wantErr   error
		wantTitle string
	}{
		{"empty title", "", ErrEmptyTitle, ""},
		{"spaces only", "   ", ErrEmptyTitle, ""},
		{"tab only", "\t", ErrEmptyTitle, ""},
		{"valid title", "Learn Go", nil, "Learn Go"},
		{"trimmed title", "  Learn Go  ", nil, "Learn Go"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := newTestService()

			err := service.CreateTask(tt.title)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}

			tasks, err := service.ListTasks()
			if err != nil {
				t.Fatalf("ListTasks failed: %v", err)
			}

			if tt.wantErr != nil {
				if len(tasks) != 0 {
					t.Errorf("expected 0 tasks, got %d", len(tasks))
				}
			} else {
				if len(tasks) != 1 {
					t.Fatalf("expected 1 task, got %d", len(tasks))
				}
				if tasks[0].Title != tt.wantTitle {
					t.Errorf("Expected title %s, got %s", tt.wantTitle, tasks[0].Title)
				}
			}
		})
	}
}
