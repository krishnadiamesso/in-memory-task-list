package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	ID        int
	Title     string
	Completed bool
}

type TaskList struct {
	Tasks  []Task
	NextID int
}

func (list *TaskList) Add(title string) Task {
	// 1. Create a task using list.NextID and title.
	task := Task{
		ID:    list.NextID,
		Title: title,
	}

	// 2. Append it to list.Tasks.
	list.Tasks = append(list.Tasks, task)
	// 3. Increment list.NextID.
	list.NextID++
	// 4. Return the created task.
	return task
}

func (list *TaskList) Done(id int) bool {
	// Find the task with the matching ID.
	// Set its Completed field to true and return true.
	for index, task := range list.Tasks {
		if task.ID == id {
			list.Tasks[index].Completed = true
			return true
		}
	}

	// If no task matches, return false after the loop.
	return false
}

func (list TaskList) List() {
	// If there are no tasks, print "No tasks yet." and return.
	if len(list.Tasks) == 0 {
		fmt.Println("No tasks yet")
		return
	}

	// Loop through the tasks.
	// Use " " for incomplete tasks and "x" for completed tasks.
	// Print each task's ID, status, and title.
	for _, task := range list.Tasks {
		if task.Completed {
			fmt.Printf("%d. [x] %s\n", task.ID, task.Title)
		} else {
			fmt.Printf("%d. [ ] %s\n", task.ID, task.Title)
		}
	}
}

func main() {
	taskList := TaskList{
		Tasks:  make([]Task, 0),
		NextID: 1,
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Commands: add <title>, list, done <id>, exit")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		fields := strings.Fields(scanner.Text())

		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "add":
			// Require at least one word after "add".
			if len(fields) < 2 {
				fmt.Println("Usage: add <title>")
				continue
			}
			// Build the title with strings.Join(fields[1:], " ").
			title := strings.Join(fields[1:], " ")
			// Add the task and print "Added task <id>".
			task := taskList.Add(title)
			fmt.Printf("Added task %d\n", task.ID)

		case "list":
			taskList.List()

		case "done":
			// Require exactly one argument after "done".
			if len(fields) != 2 {
				fmt.Println("Usage: done <id>")
				continue
			}
			// Convert it to an integer using strconv.Atoi.
			id, err := strconv.Atoi(fields[1])
			// If conversion fails, print "Invalid task ID".
			if err != nil {
				fmt.Println("Invalid task ID")
				continue
			}
			// Call Done and report success or "Task <id> not found".
			result := taskList.Done(id)
			if result {
				fmt.Printf("Task %d marked completed\n", id)
			} else {
				fmt.Printf("Task %d not found\n", id)
			}
		case "exit":
			return

		default:
			fmt.Println("Unknown Command")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
	}
}
