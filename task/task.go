package task

import (
	"errors"
	"fmt"
)

type Task struct {
	ID          int
	Description string
}

var err1 = errors.New("ID can not be negative or 0")
var err2 = errors.New("Description is empty!")

func NewTask(id int, description string) (Task, error) {
	if id <= 0 {
		return Task{}, err1
	}
	if description == "" {
		return Task{}, err2
	}
	return Task{
		ID:          id,
		Description: description,
	}, nil
}

func GenerateTasks(n int) []Task {
	tasks := make([]Task, 0, n)

	descriptions := []string{
		"Fix bug in login",
		"Write unit tests",
		"Deploy to production",
		"Review pull request",
		"Update documentation",
		"Refactor database layer",
		"Add error handling",
		"Optimize query",
		"Setup CI/CD pipeline",
		"Security audit",
	}

	for i := 1; i <= n; i++ {
		desc := descriptions[i%len(descriptions)]
		t, err := NewTask(i, fmt.Sprintf("[Task #%d] %s", i, desc))
		if err != nil {
			fmt.Printf("Failed to create task %d: %v\n", i, err)
			continue
		}
		tasks = append(tasks, t)
	}

	return tasks
}
