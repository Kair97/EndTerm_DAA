package queue

import (
	"errors"
	"mid/task"
)

type Queue struct {
	tasks []task.Task
}

func NewQueue() Queue {
	return Queue{
		tasks: make([]task.Task, 0),
	}
}

func (q *Queue) Enqueue(t task.Task) {
	q.tasks = append(q.tasks, t)
}

func (q *Queue) Dequeue() (task.Task, error) {
	if len(q.tasks) == 0 {
		err := errors.New("Queue is already empty")
		return task.Task{}, err
	}

	t := q.tasks[0]
	q.tasks = q.tasks[1:]
	return t, nil
}

func (q *Queue) IsEmpty() bool {
	return len(q.tasks) == 0
}

func (q *Queue) Tasks() []task.Task {
	return q.tasks
}

func (q *Queue) First() *task.Task {
	if len(q.tasks) == 0 {
		return nil
	}
	return &q.tasks[0]
}
