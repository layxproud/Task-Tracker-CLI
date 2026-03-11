package handler

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type JsonData struct {
	Counter int    `json:"counter"`
	Tasks   []Task `json:"tasks"`
}

var filename = "tasks.json"

func InitJson() error {
	if _, err := os.Stat(filename); err == nil {
		return nil
	}

	data := &JsonData{
		Counter: 0,
		Tasks:   []Task{},
	}

	return writeJson(data)
}

func AddTask(description string) {
	jsonData, err := readJson()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	task := Task{
		ID:          jsonData.Counter + 1,
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	jsonData.Counter++
	jsonData.Tasks = append(jsonData.Tasks, task)

	if err := writeJson(jsonData); err != nil {
		fmt.Println("Error adding new task:", err)
	}

	fmt.Printf("Task added successfully (ID: %d)\n", jsonData.Counter)
}

func UpdateTask(id int, description string) {
	jsonData, err := readJson()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	found := false
	for i := range jsonData.Tasks {
		if jsonData.Tasks[i].ID == id {
			jsonData.Tasks[i].Description = description
			jsonData.Tasks[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Task with id %d doesn't exist\n", id)
		os.Exit(1)
	}

	if err := writeJson(jsonData); err != nil {
		fmt.Println("Error updating task:", err)
	}

	fmt.Printf("Task updated successfully (ID: %d)\n", id)
}

func DeleteTask(id int) {
	jsonData, err := readJson()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	found := false
	for i := range jsonData.Tasks {
		if jsonData.Tasks[i].ID == id {
			jsonData.Tasks = append(jsonData.Tasks[:i], jsonData.Tasks[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Task with id %d doesn't exist\n", id)
		os.Exit(1)
	}

	if err := writeJson(jsonData); err != nil {
		fmt.Println("Error deleting task:", err)
	}

	fmt.Printf("Task deleted successfully (ID: %d)\n", id)
}

func MarkInProgress(id int) {
	jsonData, err := readJson()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	found := false
	for i := range jsonData.Tasks {
		if jsonData.Tasks[i].ID == id {
			jsonData.Tasks[i].Status = "in-progress"
			jsonData.Tasks[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Task with id %d doesn't exist\n", id)
		os.Exit(1)
	}

	if err := writeJson(jsonData); err != nil {
		fmt.Println("Error updating task's status:", err)
	}

	fmt.Printf("Task (ID: %d) is in progress\n", id)
}

func MarkDone(id int) {
	jsonData, err := readJson()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	found := false
	for i := range jsonData.Tasks {
		if jsonData.Tasks[i].ID == id {
			jsonData.Tasks[i].Status = "done"
			jsonData.Tasks[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Task with id %d doesn't exist\n", id)
		os.Exit(1)
	}

	if err := writeJson(jsonData); err != nil {
		fmt.Println("Error updating task's status:", err)
	}

	fmt.Printf("Task (ID: %d) is done\n", id)
}

func ListTasks(status int) {
	jsonData, err := readJson()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	switch status {
	case 0:
		tasks, err := json.MarshalIndent(jsonData.Tasks, "", "\t")
		if err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}
		fmt.Println(string(tasks))
	default:
		fmt.Println("Unknown status")
	}
}

func readJson() (*JsonData, error) {
	file, err := os.ReadFile("tasks.json")
	if err != nil {
		return nil, err
	}

	var data JsonData

	err = json.Unmarshal(file, &data)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func writeJson(data *JsonData) error {
	bytes, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, bytes, 0644)
}
