package stack

import (
	"errors"
	"mid/task"
)

type Stack struct {
	tasks []task.Task
}

func NewStack() Stack {
	return Stack{
		tasks: make([]task.Task, 0),
	}
}

func (s *Stack) Push(t task.Task) {
	s.tasks = append(s.tasks, t)
}

func (s *Stack) Pop() (task.Task, error) {
	if len(s.tasks) == 0 {
		return task.Task{}, errors.New("this stack is already empty")
	}

	last := s.tasks[len(s.tasks)-1]
	s.tasks = s.tasks[:len(s.tasks)-1]
	return last, nil
}

func (s *Stack) Peek() (task.Task, error) {
	if len(s.tasks) == 0 {
		return task.Task{}, errors.New("this stack is empty")
	}

	last := s.tasks[len(s.tasks)-1]
	return last, nil
}

func (s *Stack) Tasks() []task.Task {
	return s.tasks
}
