package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
)

type task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func main() {
	data, err := os.ReadFile("tasks.json")
	if errors.Is(err, os.ErrNotExist) {
		data = []byte("[]")
		err = os.WriteFile("tasks.json", data, 0644)
	}
	if err != nil {
		log.Fatal(err)
	}

	add := flag.String("add", "", "タスクを追加する")
	list := flag.Bool("list", false, "タスク一覧を表示する")
	done := flag.Int("done", 0, "タスクを完了する")
	flag.Parse()

	if flag.NFlag() != 1 || flag.NArg() != 0 {
		log.Fatal("Invalid arguments")
	}

	var tasks []task
	if err := json.Unmarshal(data, &tasks); err != nil {
		log.Fatalf("Failed to unmarshal tasks: %v", err)
	}

	maxID := 0
	for _, task := range tasks {
		maxID = max(task.ID, maxID)
	}
	id := maxID + 1

	switch {
	case *add != "":
		newTask := task{ID: id, Title: *add, Completed: false}
		tasks = append(tasks, newTask)
		fmt.Printf("Task added: %s (ID: %d)\n", newTask.Title, newTask.ID)

	case *list:
		fmt.Printf("%-4s%-8s%s\n", "ID", "Status", "Task")

		for _, task := range tasks {
			status := "[ ]"
			if task.Completed {
				status = "[x]"
			}
			fmt.Printf("%-4d%-8s%s\n", task.ID, status, task.Title)
		}

	case *done != 0:
		found := false
		for i := range tasks {
			if tasks[i].ID == *done {
				tasks[i].Completed = true
				found = true
				break
			}
		}
		if !found {
			log.Fatalf("Task ID %d not found", *done)

		}
		fmt.Printf("Task ID %d marked as completed.\n", *done)

	default:
		log.Fatal("操作を指定してください")
	}

	data, err = json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile("tasks.json", data, 0644); err != nil {
		log.Fatal(err)
	}
}
