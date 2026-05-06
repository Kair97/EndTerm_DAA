# Connectivity and Task Processing System

This is my midterm project for Design and Analysis of Algorithms.

The project is a simple console program written in Go. It shows how three basic data structures can be used in a small system:

- Queue
- Stack
- Union-Find

The project has two main parts:

- Task Management System
- City Map Connectivity System

The main idea is simple: tasks or cities can be added, processed, connected, and checked.

## How To Run

Run the task management system:

```bash
go run . 1
```

Run the city map system:

```bash
go run . 2
```

If no argument is given, the program asks the user to enter `1`.

## Project Structure

```text
main.go              Starts the program
taskM.go            Task management menu
mapM.go             City map menu
task/               Task structure
queue/              Queue implementation
stack/              Stack implementation
union-find/         Union-Find implementation
mymap/              City and city map implementation
```

## Task Management System

This part works like a small task manager.

A user can:

- add a task
- process the next task
- see the first pending task
- see the last completed task
- undo the last completed task
- connect two tasks
- check if two tasks are connected

### Queue

The queue stores pending tasks.

Tasks are processed in FIFO order. This means the first task added is the first task processed.

Example:

```text
Add task 1
Add task 2
Process task
```

Task `1` will be processed first.

### Stack

The stack stores completed tasks.

It is used for undo. The last completed task is the first one that can be undone.

Example:

```text
Complete task 1
Complete task 2
Undo
```

Task `2` is undone first.

### Union-Find In Tasks

Union-Find is used to connect task IDs.

For example:

```text
Connect task 1 and task 2
Check task 1 and task 2
```

The program will say that these tasks are connected.

This can be understood as task groups or related tasks.

## City Map System

This part is a simple map system.

A user can:

- add cities
- add roads between cities
- edit city information
- see city information
- see the city list
- check if travel is possible between two cities

Each city has:

- ID
- name
- population
- great places

The user works with city names, but Union-Find works with city IDs.

Example:

```text
Add Astana
Add Almaty
Add road between Astana and Almaty
Check Astana to Almaty
```

The answer will be yes, because the two cities are connected.

## Union-Find

Union-Find is used to check connectivity.

It has three main operations:

- `Find(x)` finds the main parent of an item
- `Union(x, y)` connects two items
- `Connected(x, y)` checks if two items are in the same group

In this project, Union-Find is used in two places:

- to connect tasks by task ID
- to connect cities by city ID

## Time Complexity

| Data structure | Operation | Time complexity |
| --- | --- | --- |
| Queue | Enqueue | O(1) |
| Queue | Dequeue | O(1) |
| Queue | IsEmpty | O(1) |
| Stack | Push | O(1) |
| Stack | Pop | O(1) |
| Stack | Peek | O(1) |
| Union-Find | Find | Almost O(1) amortized |
| Union-Find | Union | Almost O(1) amortized |
| Union-Find | Connected | Almost O(1) amortized |

Union-Find is very fast because it uses path compression. This makes future searches shorter.

## Space Complexity

| Module | Space complexity | Reason |
| --- | --- | --- |
| Queue | O(n) | Stores pending tasks |
| Stack | O(n) | Stores completed tasks |
| Union-Find | O(n) | Stores parent and size information |
| City Map | O(n) | Stores city data |

## Scalability

The system can work with many tasks or cities because the main operations are simple. Queue and stack operations are fast because they only add or remove from one side. Union-Find is also fast for checking connections, even when there are many items. If the number of tasks or cities becomes very large, memory usage will grow because all data is stored in maps and slices. Another possible bottleneck is printing all tasks or all cities, because showing many items takes time.

## Short Summary

This project shows how queue, stack, and Union-Find can work together.

Queue is used for waiting tasks.

Stack is used for completed tasks and undo.

Union-Find is used for connections between tasks and between cities.
