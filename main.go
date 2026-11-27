package main

import "fmt"

type Task struct {
	ID        int
	Title     string
	Completed bool
}

type TaskList struct {
	Tasks  []Task
	NextID int
}

func main() {
	taskList := TaskList{
		Tasks:  make([]Task, 0),
		NextID: 1,
	}

	fmt.Printf("%+v\n", taskList)

}
