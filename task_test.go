	package main

import "testing"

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