package main

import (
	"bufio"
	"fmt"
	"mid/queue"
	"mid/stack"
	"mid/task"
	unionfind "mid/union-find"
	"os"
	"strings"
)

var Queue = queue.NewQueue()
var Stack = stack.NewStack()
var TaskUF = unionfind.NewUF()

func RunTaskManagement() {

	for {

		fmt.Println("1: Add a task to a queue")
		fmt.Println("2: To do pending task")
		fmt.Println("4: See all done tasks")
		fmt.Println("5: See pending task")
		fmt.Println("6: See last done task")
		fmt.Println("7: Undone last done task")
		fmt.Println("8: Connect two tasks")
		fmt.Println("9: Check if two tasks are connected")

		fmt.Println("0: End operations")

		var n int
		fmt.Scan(&n)
		switch n {
		case 1:
			var id int
			fmt.Print("Enter ID of a task: ")
			fmt.Scan(&id)
			fmt.Scanln()
			var s string
			fmt.Print("Enter a description of a task: ")
			reader := bufio.NewReader(os.Stdin)
			s, _ = reader.ReadString('\n')
			s = strings.TrimSpace(s)
			task := task.Task{
				ID:          id,
				Description: s,
			}
			Queue.Enqueue(task)
			TaskUF.Find(id)
			fmt.Println("added")
		case 2:
			task, err := Queue.Dequeue()
			if err != nil {
				fmt.Println("There is not any task")
				continue
			}
			Stack.Push(task)
			fmt.Println("Last task was done and has been added to stack which are done")
		case 4:
			tasks := Stack.Tasks()
			if len(tasks) == 0 {
				fmt.Println("There is no done tasks")
			} else {
				for _, val := range tasks {
					fmt.Printf("Task ID: %d\nTask Description: %s\n\n", val.ID, val.Description)
				}
			}
		case 5:
			task := Queue.First()
			if task == nil {
				fmt.Println("There is no pending task...")
			} else {
				fmt.Printf("Task ID: %d\nTask Description: %s\n\n", task.ID, task.Description)
			}
		case 6:
			task, err := Stack.Peek()
			if err != nil {
				fmt.Println("There is no done task...")
			} else {
				fmt.Printf("Task ID: %d\nTask Description: %s\n\n", task.ID, task.Description)
			}
		case 7:
			task, err := Stack.Pop()
			if err != nil {
				fmt.Println("There is no done task...")
			} else {
				Queue.Enqueue(task)
				fmt.Println("Last task was undone and added to tasks queue")
			}
		case 8:
			var id1, id2 int
			fmt.Print("Enter first task ID: ")
			fmt.Scan(&id1)
			fmt.Print("Enter second task ID: ")
			fmt.Scan(&id2)

			if !TaskExists(id1) || !TaskExists(id2) {
				fmt.Println("Both tasks must exist before connecting them")
				continue
			}

			TaskUF.Union(id1, id2)
			fmt.Println("Tasks connected")
		case 9:
			var id1, id2 int
			fmt.Print("Enter first task ID: ")
			fmt.Scan(&id1)
			fmt.Print("Enter second task ID: ")
			fmt.Scan(&id2)

			if !TaskExists(id1) || !TaskExists(id2) {
				fmt.Println("Both tasks must exist before checking them")
				continue
			}

			if TaskUF.Connected(id1, id2) {
				fmt.Println("These tasks are connected")
			} else {
				fmt.Println("These tasks are not connected")
			}
		case 0:
			return
		default:
			fmt.Println("invalid operation")
		}
	}

}

func TaskExists(id int) bool {
	for _, val := range Queue.Tasks() {
		if val.ID == id {
			return true
		}
	}

	for _, val := range Stack.Tasks() {
		if val.ID == id {
			return true
		}
	}

	return false
}
