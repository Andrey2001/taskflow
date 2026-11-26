package main

import "fmt"
import "errors"

var idCounter = 0

var ErrTaskNotFound = errors.New("task not found")
var ErrEmptyTitle = errors.New("title cannot be empty")

func AddTask(tasks []Task, title string) []Task {
    tasks = append(tasks, Task{
        ID: idCounter,
        Title: title,
        Completed: false,
    })
    idCounter++
    return tasks
}

func PrintTasks(tasks []Task) {
    for _, task := range tasks {
        fmt.Println(task.ID, task.Title, task.Completed)
    }
    fmt.Println()
}

func CompleteTask(tasks []Task, id int) error {
    for i, task := range tasks {
        if task.ID == id {
            tasks[i].Completed = true
            return nil
        }
    }
    return fmt.Errorf("task ID %d: %w", id, ErrTaskNotFound)
}

func DeleteTask(tasks []Task, id int) []Task {
    for i, task := range tasks {
        if task.ID == id {
            return append(tasks[:i], tasks[i+1:]...)
        }
    }
    return tasks
}

func FindTask(tasks []Task, id int) (*Task, error) {
    for i := range tasks {
        if tasks[i].ID == id {
            return &tasks[i], nil
        }
    }
    return nil, fmt.Errorf("task ID %d: %w", id, ErrTaskNotFound)
}

func CountCompleted(tasks []Task) int {
    cntr := 0
    for _, task := range tasks {
        if task.Completed {
            cntr++
        }
    }
    return cntr
}

func GetPendingTasks(tasks []Task) []Task {
    var pendTask []Task
    for _, task := range tasks {
        if !task.Completed {
            pendTask = append(pendTask, task)
        }
    }
    return pendTask
}

func main() {
    tasks := []Task{
        {ID: 1, Title: "Learn Go", Completed: false},
        {ID: 2, Title: "Learn C++", Completed: true},
    }
    idCounter  = 3
    tasks = AddTask(tasks, "Clean teeth")
    PrintTasks(tasks)
    if err := CompleteTask(tasks, 3); err != nil {
        fmt.Println("Error:", err)
    }
    PrintTasks(tasks)

    if _, err:= FindTask(tasks, 2); err != nil {
        fmt.Println("Error:", err)
    }
    count := CountCompleted(tasks)
    fmt.Println("Completed:", count)
    PrintTasks(GetPendingTasks(tasks))


    var storage TaskStorage = &MemoryStorage{}

    storage.Add(Task{
        ID:    1,
        Title: "Learn interfaces",
    })

    tasks, err := storage.GetAll()
    if err != nil {
        fmt.Println(err)
    }

    fmt.Println(tasks)

    storage = &JSONStorage{"tasks.json"}
    storage.Add(Task{
        ID:    3,
        Title: "Learn JSON",
    })

    tasks, err = storage.GetAll()
    if err != nil {
        fmt.Println(err)
    }

    fmt.Println(tasks)
}
